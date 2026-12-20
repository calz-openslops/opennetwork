package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/perfmon"

	"github.com/gin-gonic/gin"
)

func setupPerfTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db.InitDB(filepath.Join(t.TempDir(), "perf_test.db"))
	t.Cleanup(func() {
		if db.DB != nil {
			_ = db.DB.Close()
		}
	})

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("role", "admin")
		c.Next()
	})
	r.GET("/api/perfmon/targets", GetPerfTargets)
	r.POST("/api/perfmon/targets", SavePerfTarget)
	r.DELETE("/api/perfmon/targets/:id", DeletePerfTarget)
	r.POST("/api/perfmon/targets/:id/toggle", TogglePerfTarget)
	r.GET("/api/perfmon/targets/:id/metrics", GetPerfMetrics)
	r.GET("/api/perfmon/compare", ComparePerfTargets)
	r.GET("/api/perfmon/events", GetPerfEvents)
	return r
}

func TestPerfTargetsAndMetricsAnalytics(t *testing.T) {
	r := setupPerfTestRouter(t)

	// 1. Create a DNS target with alerting thresholds
	w := doJSON(r, "POST", "/api/perfmon/targets", map[string]interface{}{
		"name":                 "Google DNS",
		"target":               "8.8.8.8",
		"probe_type":           "icmp",
		"color":                "#38bdf8",
		"interval_sec":         60,
		"packet_count":         4,
		"timeout_sec":          2,
		"notify":               true,
		"alert_on_down":        true,
		"latency_threshold_ms": 100,
		"loss_threshold_pct":   20,
		"jitter_threshold_ms":  30,
		"consecutive_breaches": 2,
		"enabled":              true,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create target failed: %d %s", w.Code, w.Body.String())
	}

	// Verify alert config persisted on GET /api/perfmon/targets
	wList := doJSON(r, "GET", "/api/perfmon/targets", nil)
	var list []perfTargetResponse
	_ = json.Unmarshal(wList.Body.Bytes(), &list)
	if len(list) != 1 || !list[0].Notify || !list[0].AlertOnDown || list[0].LatencyThresholdMs != 100 || list[0].LossThresholdPct != 20 || list[0].JitterThresholdMs != 30 || list[0].ConsecutiveBreaches != 2 {
		t.Fatalf("alert config not persisted: %+v", list)
	}

	// 2. Seed historical samples over the last 7 days (fast earlier, slower recently)
	now := time.Now().UTC()
	for i := 10; i >= 1; i-- {
		ts := now.Add(-time.Duration(i) * time.Hour).Format(perfmon.TimeLayout)
		avg := 15.0
		if i <= 3 {
			avg = 45.0
		}
		_, _ = db.DB.Exec(`
			INSERT INTO perf_samples (target_id, min_ms, avg_ms, max_ms, jitter_ms, packet_loss, status_code, success, message, timestamp)
			VALUES (1, ?, ?, ?, 1.2, 0, 0, 1, 'ok', ?)`,
			avg-2, avg, avg+4, ts)
	}

	// 3. Query 24h metrics & verify summary + P95 + window headers
	w = doJSON(r, "GET", "/api/perfmon/targets/1/metrics?duration=24h", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get metrics failed: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Window-Start") == "" || w.Header().Get("X-Window-End") == "" {
		t.Fatalf("expected X-Window-Start and X-Window-End headers")
	}

	var resp struct {
		BucketSec int               `json:"bucket_sec"`
		Summary   perfWindowSummary `json:"summary"`
		Points    []perfPoint       `json:"points"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal metrics failed: %v", err)
	}
	if resp.Summary.SamplesCount != 10 {
		t.Fatalf("expected 10 samples, got %d", resp.Summary.SamplesCount)
	}
	if resp.Summary.P95Ms == nil || *resp.Summary.P95Ms != 45.0 {
		t.Fatalf("expected P95=45.0, got %+v", resp.Summary.P95Ms)
	}
	if len(resp.Points) == 0 {
		t.Fatalf("expected non-empty points slice")
	}

	// 4. Compare endpoint returns the target series
	w = doJSON(r, "GET", "/api/perfmon/compare?duration=7d", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("compare failed: %d %s", w.Code, w.Body.String())
	}
	var cmp struct {
		Series []struct {
			Name string `json:"name"`
		} `json:"series"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &cmp)
	if len(cmp.Series) != 1 || cmp.Series[0].Name != "Google DNS" {
		t.Fatalf("unexpected compare series: %+v", cmp.Series)
	}

	// 5. Delete cleans up samples & target
	w = doJSON(r, "DELETE", "/api/perfmon/targets/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("delete failed: %d %s", w.Code, w.Body.String())
	}
	var cnt int
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM perf_samples WHERE target_id = 1`).Scan(&cnt)
	if cnt != 0 {
		t.Fatalf("expected 0 samples after target delete, got %d", cnt)
	}
}
