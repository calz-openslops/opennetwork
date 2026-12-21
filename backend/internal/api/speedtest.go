package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/speedtest"

	"github.com/gin-gonic/gin"
)

// ==============================================================================
// TOOL 4: SPEED TEST (LOCAL & GLOBAL BANDWIDTH TEST)
// ==============================================================================

func getSettingStr(key, fallback string) string {
	var val string
	if err := db.DB.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val); err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func getSettingInt(key string, fallback, lo, hi int) int {
	raw := getSettingStr(key, "")
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return clamp(v, lo, hi)
}

func upsertSetting(key, val string) {
	_, _ = db.DB.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, val)
}

// GET /api/speedtest/config
func GetSpeedtestConfig(c *gin.Context) {
	code := getSettingStr("speedtest_local_country_code", "KH")
	country := speedtest.FindCountryByCode(code)
	streams := getSettingInt("speedtest_streams", 6, 1, 8)
	durationSec := getSettingInt("speedtest_duration_sec", 8, 4, 20)

	c.JSON(http.StatusOK, gin.H{
		"local_country_code": country.Code,
		"local_country":      country.Name,
		"local_flag":         country.Flag,
		"streams":            streams,
		"duration_sec":       durationSec,
		"countries":          speedtest.WellKnownCountries,
	})
}

// POST /api/speedtest/config
func SaveSpeedtestConfig(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req struct {
		LocalCountryCode string `json:"local_country_code"`
		Streams          int    `json:"streams"`
		DurationSec      int    `json:"duration_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	country := speedtest.FindCountryByCode(strings.TrimSpace(req.LocalCountryCode))
	streams := clamp(req.Streams, 1, 8)
	if req.Streams == 0 {
		streams = 6
	}
	durationSec := clamp(req.DurationSec, 4, 20)
	if req.DurationSec == 0 {
		durationSec = 8
	}

	upsertSetting("speedtest_local_country_code", country.Code)
	upsertSetting("speedtest_local_country", country.Name)
	upsertSetting("speedtest_streams", strconv.Itoa(streams))
	upsertSetting("speedtest_duration_sec", strconv.Itoa(durationSec))

	c.JSON(http.StatusOK, gin.H{
		"message":            "Speed test settings saved",
		"local_country_code": country.Code,
		"local_country":      country.Name,
		"local_flag":         country.Flag,
		"streams":            streams,
		"duration_sec":       durationSec,
	})
}

// GET /api/speedtest/servers?country_code=KH&search=
func GetSpeedtestServers(c *gin.Context) {
	countryCode := strings.TrimSpace(c.Query("country_code"))
	search := strings.TrimSpace(c.Query("search"))

	if strings.EqualFold(countryCode, "GL") || strings.EqualFold(search, "cloudflare") {
		c.JSON(http.StatusOK, []speedtest.Server{speedtest.CloudflareServer()})
		return
	}

	query := search
	if query == "" {
		if countryCode == "" {
			countryCode = getSettingStr("speedtest_local_country_code", "KH")
		}
		country := speedtest.FindCountryByCode(countryCode)
		query = country.SearchQuery
	}

	servers, err := speedtest.FetchServers(query, 20)
	if err != nil {
		// Fallback to Cloudflare Global Edge so user is never completely blocked
		c.JSON(http.StatusOK, []speedtest.Server{speedtest.CloudflareServer()})
		return
	}
	if len(servers) == 0 {
		servers = []speedtest.Server{speedtest.CloudflareServer()}
	}
	c.JSON(http.StatusOK, servers)
}

// POST /api/speedtest/ping-servers  {servers: [...]}
func PingSpeedtestServers(c *gin.Context) {
	var req struct {
		Servers []speedtest.Server `json:"servers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	limit := len(req.Servers)
	if limit > 8 {
		limit = 8
	}

	latencies := map[string]float64{}
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < limit; i++ {
		srv := req.Servers[i]
		wg.Add(1)
		go func(s speedtest.Server) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			pingMs, _, _, err := speedtest.PingServer(ctx, s)
			if err == nil {
				mu.Lock()
				latencies[s.ID] = pingMs
				mu.Unlock()
			}
		}(srv)
	}
	wg.Wait()
	c.JSON(http.StatusOK, gin.H{"latencies": latencies})
}

// POST /api/speedtest/run  {server, country_code, is_local}
func RunSpeedtest(c *gin.Context) {
	var req struct {
		Server      *speedtest.Server `json:"server"`
		CountryCode string            `json:"country_code"`
		IsLocal     bool              `json:"is_local"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	var target speedtest.Server
	if req.Server != nil && (req.Server.URL != "" || req.Server.Provider == speedtest.ProviderCloudflare) {
		target = *req.Server
	} else {
		code := strings.TrimSpace(req.CountryCode)
		if code == "" {
			code = getSettingStr("speedtest_local_country_code", "KH")
		}
		if strings.EqualFold(code, "GL") {
			target = speedtest.CloudflareServer()
		} else {
			country := speedtest.FindCountryByCode(code)
			servers, err := speedtest.FetchServers(country.SearchQuery, 8)
			if err != nil || len(servers) == 0 {
				target = speedtest.CloudflareServer()
			} else {
				// Pick fastest-responding server among top 4 candidates
				target = pickFastestServer(servers)
			}
		}
	}

	streams := getSettingInt("speedtest_streams", 6, 1, 8)
	durationSec := getSettingInt("speedtest_duration_sec", 8, 4, 20)

	localCode := getSettingStr("speedtest_local_country_code", "KH")
	isLocal := req.IsLocal || strings.EqualFold(target.CountryCode, localCode)

	jobID := speedtest.StartJob(target, isLocal, streams, durationSec)
	c.JSON(http.StatusOK, gin.H{"job_id": jobID, "server": target})
}

func pickFastestServer(servers []speedtest.Server) speedtest.Server {
	n := len(servers)
	if n > 4 {
		n = 4
	}
	type candidate struct {
		srv    speedtest.Server
		pingMs float64
	}
	var best *candidate
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(s speedtest.Server) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			p, _, _, err := speedtest.PingServer(ctx, s)
			if err != nil {
				return
			}
			mu.Lock()
			if best == nil || p < best.pingMs {
				best = &candidate{srv: s, pingMs: p}
			}
			mu.Unlock()
		}(servers[i])
	}
	wg.Wait()
	if best != nil {
		return best.srv
	}
	return servers[0]
}

// GET /api/speedtest/status/:jobId
func GetSpeedtestStatus(c *gin.Context) {
	st, ok := speedtest.GetJobStatus(c.Param("jobId"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Speed test job not found"})
		return
	}
	c.JSON(http.StatusOK, st)
}

// POST /api/speedtest/cancel/:jobId
func CancelSpeedtest(c *gin.Context) {
	if !speedtest.CancelJob(c.Param("jobId")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Speed test job not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Speed test cancelled"})
}

// GET /api/speedtest/history?scope=all|local|overseas&limit=50
func GetSpeedtestHistory(c *gin.Context) {
	scope := strings.ToLower(strings.TrimSpace(c.DefaultQuery("scope", "all")))
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 200 {
		limit = l
	}

	query := `
		SELECT id, server_id, server_name, sponsor, city, country, country_code, is_local,
		       ping_ms, jitter_ms, download_mbps, upload_mbps, bytes_downloaded, bytes_uploaded, timestamp
		FROM speedtest_results`
	args := []interface{}{}
	switch scope {
	case "local":
		query += ` WHERE is_local = 1`
	case "overseas":
		query += ` WHERE is_local = 0`
	}
	query += ` ORDER BY timestamp DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load speed test history"})
		return
	}
	defer rows.Close()

	list := []speedtest.Result{}
	for rows.Next() {
		var r speedtest.Result
		var localInt int
		var rawTS interface{}
		if err := rows.Scan(
			&r.ID, &r.ServerID, &r.ServerName, &r.Sponsor, &r.City, &r.Country, &r.CountryCode, &localInt,
			&r.PingMs, &r.JitterMs, &r.DownloadMbps, &r.UploadMbps, &r.BytesDownloaded, &r.BytesUploaded, &rawTS,
		); err != nil {
			continue
		}
		r.IsLocal = localInt == 1
		r.Timestamp = toISO(rawTS)
		list = append(list, r)
	}
	c.JSON(http.StatusOK, list)
}

// DELETE /api/speedtest/history/:id
func DeleteSpeedtestHistoryItem(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid history id"})
		return
	}
	_, _ = db.DB.Exec(`DELETE FROM speedtest_results WHERE id = ?`, id)
	c.JSON(http.StatusOK, gin.H{"message": "History entry deleted"})
}

// DELETE /api/speedtest/history
func ClearSpeedtestHistory(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	_, _ = db.DB.Exec(`DELETE FROM speedtest_results`)
	c.JSON(http.StatusOK, gin.H{"message": "Speed test history cleared"})
}
