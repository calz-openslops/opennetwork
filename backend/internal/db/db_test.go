package db

import (
	"testing"
	"time"
)

func TestRebindPlaceholders(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			"SELECT * FROM hosts WHERE id = ? AND name = ?",
			"SELECT * FROM hosts WHERE id = $1 AND name = $2",
		},
		{
			"SELECT '?' AS q, 'it''s ?' AS q2 FROM t WHERE a = ? AND b = ?",
			"SELECT '?' AS q, 'it''s ?' AS q2 FROM t WHERE a = $1 AND b = $2",
		},
		{
			"SELECT * FROM hosts WHERE id = $1",
			"SELECT * FROM hosts WHERE id = $1",
		},
	}
	for _, tc := range cases {
		if got := Rebind(tc.in); got != tc.want {
			t.Fatalf("Rebind(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPostgresSchemaAndRedisSessionCache(t *testing.T) {
	if err := InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	defer Close()

	// Verify unique constraint violation helper on real PostgreSQL error
	_, err := DB.Exec(`INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`, "admin", "hash", "admin")
	if err != nil {
		t.Fatalf("insert user failed: %v", err)
	}
	_, err = DB.Exec(`INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`, "admin", "hash2", "admin")
	if !IsUniqueViolation(err) {
		t.Fatalf("expected IsUniqueViolation=true for duplicate username, got err=%v", err)
	}

	// Verify Redis session cache round-trip against local dev-redis
	InitRedisFromEnv()
	connected, _, _, _ := RedisStats()
	if !connected {
		t.Fatalf("expected Redis to be connected on %s", RedisAddr)
	}
	tok := "test-session-token-pg-redis"
	CacheSession(tok, CachedSession{UserID: 1, Username: "admin", Role: "admin"}, 10*time.Second)
	got, ok := GetCachedSession(tok)
	if !ok || got.UserID != 1 || got.Username != "admin" || got.Role != "admin" {
		t.Fatalf("unexpected cached session: ok=%v got=%+v", ok, got)
	}
	InvalidateSessionTokens([]string{tok})
	if _, ok := GetCachedSession(tok); ok {
		t.Fatalf("expected session token to be invalidated")
	}
}
