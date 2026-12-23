package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"opennetwork/internal/db"

	"github.com/gin-gonic/gin"
)

func setupGroupTestRouter(t *testing.T) *gin.Engine {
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
	r.GET("/api/pingmon/groups", GetPingGroups)
	r.POST("/api/pingmon/groups", SavePingGroup)
	r.DELETE("/api/pingmon/groups/:id", DeletePingGroup)
	r.POST("/api/pingmon/groups/:id/action", GroupBulkAction)
	r.GET("/api/pingmon/monitors", GetPingMonitors)
	r.POST("/api/pingmon/monitors", SavePingMonitor)
	return r
}

func doJSON(r *gin.Engine, method, path string, payload interface{}) *httptest.ResponseRecorder {
	var body []byte
	if payload != nil {
		body, _ = json.Marshal(payload)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPingGroupsLifecycleAndBulkActions(t *testing.T) {
	r := setupGroupTestRouter(t)

	// 1. Create two monitors (ungrouped initially), testing explicit alert_cap=0 (Unlimited) & alert_cap=3
	w := doJSON(r, "POST", "/api/pingmon/monitors", map[string]interface{}{
		"name": "Core Router", "host": "10.0.0.1", "monitor_type": "ping", "enabled": true, "notify": true, "alert_cap": 0,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create monitor 1 failed: %d %s", w.Code, w.Body.String())
	}
	var m1 struct{ ID int64 `json:"id"` }
	_ = json.Unmarshal(w.Body.Bytes(), &m1)

	w = doJSON(r, "POST", "/api/pingmon/monitors", map[string]interface{}{
		"name": "Edge Firewall", "host": "10.0.0.2", "monitor_type": "ping", "enabled": true, "notify": true, "alert_cap": 3,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create monitor 2 failed: %d %s", w.Code, w.Body.String())
	}
	var m2 struct{ ID int64 `json:"id"` }
	_ = json.Unmarshal(w.Body.Bytes(), &m2)

	// Insert heartbeats: m1 UP, m2 DOWN
	_, _ = db.DB.Exec(`INSERT INTO ping_heartbeats (monitor_id, status, latency_ms, message, timestamp) VALUES (?, 1, 1.5, 'ok', '2026-12-20 06:00:00')`, m1.ID)
	_, _ = db.DB.Exec(`INSERT INTO ping_heartbeats (monitor_id, status, latency_ms, message, timestamp) VALUES (?, 0, NULL, 'timeout', '2026-12-20 06:00:00')`, m2.ID)

	// 2. Create group assigning both monitors (with alert_cap=2)
	w = doJSON(r, "POST", "/api/pingmon/groups", map[string]interface{}{
		"name":        "Core Network",
		"description": "Critical core devices",
		"color":       "#3b82f6",
		"alert_mode":  "outage_only",
		"alert_cap":   2,
		"monitor_ids": []int64{m1.ID, m2.ID},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create group failed: %d %s", w.Code, w.Body.String())
	}
	var gRes struct{ ID int64 `json:"id"` }
	_ = json.Unmarshal(w.Body.Bytes(), &gRes)

	// Duplicate group name should return 409
	wDup := doJSON(r, "POST", "/api/pingmon/groups", map[string]interface{}{"name": "Core Network"})
	if wDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate group name, got %d", wDup.Code)
	}

	// 3. Verify rollup counts
	w = doJSON(r, "GET", "/api/pingmon/groups", nil)
	var groups []pingGroupResponse
	if err := json.Unmarshal(w.Body.Bytes(), &groups); err != nil || len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d (%s)", len(groups), w.Body.String())
	}
	g := groups[0]
	if g.TotalCount != 2 || g.UpCount != 1 || g.DownCount != 1 || g.Status != "down" || g.AlertMode != "outage_only" || g.AlertCap != 2 {
		t.Fatalf("unexpected group rollup: %+v", g)
	}

	// 4. Bulk pause & mute
	w = doJSON(r, "POST", "/api/pingmon/groups/1/action", map[string]string{"action": "pause"})
	if w.Code != http.StatusOK {
		t.Fatalf("bulk pause failed: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, "POST", "/api/pingmon/groups/1/action", map[string]string{"action": "mute"})
	if w.Code != http.StatusOK {
		t.Fatalf("bulk mute failed: %d %s", w.Code, w.Body.String())
	}

	w = doJSON(r, "GET", "/api/pingmon/groups", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &groups)
	if groups[0].PausedCount != 2 || groups[0].Status != "paused" || groups[0].AlertMode != "muted" {
		t.Fatalf("expected paused+muted group after bulk actions, got %+v", groups[0])
	}

	// 5. Delete group -> monitors must remain intact and become ungrouped
	w = doJSON(r, "DELETE", "/api/pingmon/groups/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("delete group failed: %d %s", w.Code, w.Body.String())
	}
	w = doJSON(r, "GET", "/api/pingmon/monitors", nil)
	var mons []pingMonitorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &mons)
	if len(mons) != 2 {
		t.Fatalf("expected 2 monitors preserved after group delete, got %d", len(mons))
	}
	for _, m := range mons {
		if m.GroupID != nil || m.GroupName != "" {
			t.Fatalf("expected ungrouped monitor after group delete, got %+v", m)
		}
	}
}
