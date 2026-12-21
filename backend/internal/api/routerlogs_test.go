package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"opennetwork/internal/db"

	"github.com/gin-gonic/gin"
)

func setupLogsTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("role", "admin")
		c.Next()
	})
	r.GET("/api/logs/status", GetLogsStatus)
	r.GET("/api/logs/config", GetLogsConfig)
	r.POST("/api/logs/config", SaveLogsConfig)
	r.GET("/api/logs/sources", GetLogSources)
	r.POST("/api/logs/sources", SaveLogSource)
	r.DELETE("/api/logs/sources/:id", DeleteLogSource)
	r.POST("/api/logs/ingest/test", IngestTestRouterLog)
	r.GET("/api/logs/search", SearchRouterLogs)
	r.GET("/api/logs/export", ExportRouterLogsCSV)
	r.POST("/api/logs/purge", PurgeRouterLogs)
	return r
}

func TestRouterLogsSourcesSearchAndExport(t *testing.T) {
	r := setupLogsTestRouter(t)

	// 1. Create a MikroTik syslog source and a UniFi OS API source
	w := doJSON(r, "POST", "/api/logs/sources", map[string]any{
		"name": "School MikroTik", "vendor": "mikrotik", "source_ip": "192.168.88.1", "enabled": true,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create mikrotik source failed: %d %s", w.Code, w.Body.String())
	}

	w = doJSON(r, "POST", "/api/logs/sources", map[string]any{
		"name": "Campus CloudKey", "vendor": "unifi_os", "ingest_mode": "both",
		"source_ip": "192.168.1.1", "api_url": "https://192.168.1.1", "api_site": "default",
		"api_key": "super-secret-key", "tls_skip_verify": true, "enabled": true,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create unifi_os source failed: %d %s", w.Code, w.Body.String())
	}

	// Verify API key is not exposed in GET /api/logs/sources
	wList := doJSON(r, "GET", "/api/logs/sources", nil)
	if strings.Contains(wList.Body.String(), "super-secret-key") {
		t.Fatalf("API key leaked in GET /api/logs/sources")
	}

	// 2. Ingest sample MikroTik, FortiGate & UniFi logs
	for _, v := range []string{"mikrotik", "fortigate", "unifi_os"} {
		wIng := doJSON(r, "POST", "/api/logs/ingest/test", map[string]string{"vendor": v})
		if wIng.Code != http.StatusOK {
			t.Fatalf("ingest test %s failed: %d %s", v, wIng.Code, wIng.Body.String())
		}
	}

	// 3. Policy IP Audit search: find FortiGate student IP 192.168.50.114
	wSearch := doJSON(r, "GET", "/api/logs/search?ip=192.168.50.114&duration=24h", nil)
	if wSearch.Code != http.StatusOK {
		t.Fatalf("search failed: %d %s", wSearch.Code, wSearch.Body.String())
	}
	var sr struct {
		Total int64 `json:"total"`
		Logs  []struct {
			Vendor   string `json:"vendor"`
			Hostname string `json:"hostname"`
			Action   string `json:"action"`
		} `json:"logs"`
	}
	_ = json.Unmarshal(wSearch.Body.Bytes(), &sr)
	if sr.Total != 1 || len(sr.Logs) != 1 || sr.Logs[0].Vendor != "fortigate" || sr.Logs[0].Hostname != "tiktok.com" {
		t.Fatalf("unexpected IP audit result: %+v", sr)
	}

	// 4. Full-text search by keyword "tiktok"
	wQ := doJSON(r, "GET", "/api/logs/search?q=tiktok&duration=24h", nil)
	_ = json.Unmarshal(wQ.Body.Bytes(), &sr)
	if sr.Total != 1 {
		t.Fatalf("expected 1 result for q=tiktok, got %d", sr.Total)
	}

	// 5. CSV export includes header + rows
	wCSV := doJSON(r, "GET", "/api/logs/export?duration=24h", nil)
	if wCSV.Code != http.StatusOK || !strings.Contains(wCSV.Body.String(), "timestamp_utc,severity,vendor") || !strings.Contains(wCSV.Body.String(), "tiktok.com") {
		t.Fatalf("unexpected CSV export: code=%d body=%s", wCSV.Code, wCSV.Body.String())
	}
}
