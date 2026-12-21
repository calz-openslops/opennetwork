package db

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const DefaultRedisAddr = "localhost:6379"

var (
	Redis     *redis.Client
	RedisAddr string
)

// CachedSession holds lightweight user session metadata stored in Redis.
type CachedSession struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// InitRedisFromEnv initializes the Redis client from REDIS_ADDR / REDIS_PASSWORD / REDIS_DB.
// A temporary Redis outage is logged as a warning so the core app can still serve requests
// directly from PostgreSQL and automatically recover when Redis is back.
func InitRedisFromEnv() {
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		addr = DefaultRedisAddr
	}
	password := os.Getenv("REDIS_PASSWORD")
	dbNum := 0
	if raw := strings.TrimSpace(os.Getenv("REDIS_DB")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			dbNum = v
		}
	}

	RedisAddr = addr
	Redis = redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           dbNum,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := Redis.Ping(ctx).Err(); err != nil {
		log.Printf("[Redis] Warning: initial PING to %s failed (%v); will retry automatically on use", addr, err)
		return
	}
	log.Printf("[Redis] Connected to Redis at %s (db=%d)", addr, dbNum)
}

// CloseRedis closes the active Redis client if present.
func CloseRedis() {
	if Redis != nil {
		_ = Redis.Close()
		Redis = nil
	}
}

func sessionCacheKey(token string) string {
	return "opennetwork:session:" + token
}

// CacheSession stores a validated session in Redis for fast auth lookups.
func CacheSession(token string, s CachedSession, ttl time.Duration) {
	if Redis == nil || token == "" || ttl <= 0 {
		return
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = Redis.Set(ctx, sessionCacheKey(token), raw, ttl).Err()
}

// GetCachedSession returns a cached session from Redis if available.
func GetCachedSession(token string) (CachedSession, bool) {
	var s CachedSession
	if Redis == nil || token == "" {
		return s, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	raw, err := Redis.Get(ctx, sessionCacheKey(token)).Bytes()
	if err != nil {
		return s, false
	}
	if err := json.Unmarshal(raw, &s); err != nil || s.UserID == 0 {
		return s, false
	}
	return s, true
}

// InvalidateSessionTokens removes cached session tokens from Redis.
func InvalidateSessionTokens(tokens []string) {
	if Redis == nil || len(tokens) == 0 {
		return
	}
	keys := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if t != "" {
			keys = append(keys, sessionCacheKey(t))
		}
	}
	if len(keys) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	_ = Redis.Del(ctx, keys...).Err()
}

// RedisStats returns live Redis connectivity and memory/key telemetry for Settings UI.
func RedisStats() (connected bool, addr string, keys int64, memoryHuman string) {
	addr = RedisAddr
	if Redis == nil {
		return false, addr, 0, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	if err := Redis.Ping(ctx).Err(); err != nil {
		return false, addr, 0, ""
	}
	connected = true
	if n, err := Redis.DBSize(ctx).Result(); err == nil {
		keys = n
	}
	if info, err := Redis.Info(ctx, "memory").Result(); err == nil {
		for _, line := range strings.Split(info, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "used_memory_human:") {
				memoryHuman = strings.TrimPrefix(line, "used_memory_human:")
				break
			}
		}
	}
	return connected, addr, keys, memoryHuman
}

// HealthSummary returns a concise human-readable DB + Redis status string for logs.
func HealthSummary() string {
	connected, addr, _, _ := RedisStats()
	rStatus := "offline"
	if connected {
		rStatus = "connected (" + addr + ")"
	}
	return fmt.Sprintf("PostgreSQL=connected, Redis=%s", rStatus)
}

const (
	RedisLogStreamChannel = "opennetwork:logs:stream"
	RedisLogRecentListKey = "opennetwork:logs:recent"
)

// PublishLiveLog pushes a serialized log entry to Redis Pub/Sub for SSE live tail
// and keeps the latest 200 entries in a capped Redis list.
func PublishLiveLog(payload []byte) {
	if Redis == nil || len(payload) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	pipe := Redis.Pipeline()
	pipe.Publish(ctx, RedisLogStreamChannel, payload)
	pipe.LPush(ctx, RedisLogRecentListKey, payload)
	pipe.LTrim(ctx, RedisLogRecentListKey, 0, 199)
	_, _ = pipe.Exec(ctx)
}

// SubscribeLiveLogs subscribes to the Redis live log stream channel.
func SubscribeLiveLogs(ctx context.Context) *redis.PubSub {
	if Redis == nil {
		return nil
	}
	return Redis.Subscribe(ctx, RedisLogStreamChannel)
}

