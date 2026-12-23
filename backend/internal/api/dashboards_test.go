package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"opennetwork/internal/db"

	"github.com/gin-gonic/gin"
)

type testAuthUser struct {
	ID       int
	Username string
	Role     string
}

func setupDashboardsTestRouter(t *testing.T, current *testAuthUser) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	// Seed 3 users: ID 1 = sudo admin, ID 2 = regular admin, ID 3 = guest
	_, err := db.DB.Exec(`INSERT INTO users (username, password_hash, role) VALUES ('admin', 'x', 'admin'), ('alice', 'x', 'admin'), ('bob', 'x', 'guest')`)
	if err != nil {
		t.Fatalf("seed users failed: %v", err)
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", current.ID)
		c.Set("username", current.Username)
		c.Set("role", current.Role)
		c.Next()
	})
	r.GET("/api/dashboard", GetDashboardConfig)
	r.PUT("/api/dashboard", SaveDashboardConfig)
	r.GET("/api/dashboards", GetDashboards)
	r.POST("/api/dashboards", CreateDashboard)
	r.PUT("/api/dashboards/:id", UpdateDashboard)
	r.DELETE("/api/dashboards/:id", DeleteDashboard)
	r.POST("/api/dashboards/:id/primary", SetPrimaryDashboard)
	return r
}

func doDashJSON(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestDashboardsSharedDefaultAndPersonalCustom(t *testing.T) {
	sudo := testAuthUser{ID: 1, Username: "admin", Role: "admin"}
	alice := testAuthUser{ID: 2, Username: "alice", Role: "admin"}
	bob := testAuthUser{ID: 3, Username: "bob", Role: "guest"}
	current := sudo

	r := setupDashboardsTestRouter(t, &current)

	// Seed a legacy Sudo dashboard config to verify seamless migration
	legacyCfg := `{"grid_cols":3,"widgets":[{"id":101,"portId":5,"duration":"live"}]}`
	if _, err := db.DB.Exec(`INSERT INTO user_dashboards (user_id, config_json) VALUES (1, ?)`, legacyCfg); err != nil {
		t.Fatalf("seed legacy dashboard failed: %v", err)
	}

	type listResp struct {
		Dashboards         []DashboardItem `json:"dashboards"`
		DefaultDashboardID int64           `json:"default_dashboard_id"`
		PrimaryDashboardID int64           `json:"primary_dashboard_id"`
		IsSudo             bool            `json:"is_sudo"`
	}

	// 1. Sudo sees migrated Default Dashboard with can_edit=true, can_delete=false
	w := doDashJSON(r, "GET", "/api/dashboards", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("sudo GET /api/dashboards failed: %d %s", w.Code, w.Body.String())
	}
	var lr listResp
	if err := json.Unmarshal(w.Body.Bytes(), &lr); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !lr.IsSudo || len(lr.Dashboards) != 1 {
		t.Fatalf("expected sudo with 1 default dashboard, got %+v", lr)
	}
	def := lr.Dashboards[0]
	if !def.IsDefault || !def.IsPrimary || !def.CanEdit || def.CanDelete || def.Config != legacyCfg {
		t.Fatalf("unexpected migrated default dashboard: %+v", def)
	}

	// 2. Sudo updates the Default Dashboard
	updatedDefaultCfg := `{"grid_cols":2,"widgets":[{"id":202,"portId":9,"duration":"1h"}]}`
	w = doDashJSON(r, "PUT", fmt.Sprintf("/api/dashboards/%d", def.ID), map[string]interface{}{
		"config": updatedDefaultCfg,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("sudo update default failed: %d %s", w.Code, w.Body.String())
	}

	// Sudo cannot delete the Default Dashboard
	w = doDashJSON(r, "DELETE", fmt.Sprintf("/api/dashboards/%d", def.ID), nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 deleting default dashboard, got %d", w.Code)
	}

	// 3. Normal user (alice) and guest (bob) both see Sudo's Default Dashboard as read-only primary
	for _, u := range []testAuthUser{alice, bob} {
		current = u
		w = doDashJSON(r, "GET", "/api/dashboards", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("%s GET /api/dashboards failed: %d", u.Username, w.Code)
		}
		var ulr listResp
		_ = json.Unmarshal(w.Body.Bytes(), &ulr)
		if ulr.IsSudo || len(ulr.Dashboards) != 1 {
			t.Fatalf("expected %s non-sudo with 1 default dashboard, got %+v", u.Username, ulr)
		}
		d := ulr.Dashboards[0]
		if !d.IsDefault || !d.IsPrimary || d.CanEdit || d.CanDelete || d.Config != updatedDefaultCfg {
			t.Fatalf("unexpected default view for %s: %+v", u.Username, d)
		}

		// Cannot edit or delete Sudo's Default Dashboard
		w = doDashJSON(r, "PUT", fmt.Sprintf("/api/dashboards/%d", def.ID), map[string]interface{}{"config": `{"grid_cols":1,"widgets":[]}`})
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for %s editing default dashboard, got %d", u.Username, w.Code)
		}
		w = doDashJSON(r, "PUT", "/api/dashboard", map[string]interface{}{"config": `{"grid_cols":1,"widgets":[]}`})
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for %s legacy PUT /api/dashboard on default, got %d", u.Username, w.Code)
		}
		w = doDashJSON(r, "DELETE", fmt.Sprintf("/api/dashboards/%d", def.ID), nil)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for %s deleting default dashboard, got %d", u.Username, w.Code)
		}
	}

	// 4. Guest (bob) creates a personal named dashboard and sets it as primary
	current = bob
	bobCfg := `{"grid_cols":1,"widgets":[{"id":301,"portId":12,"duration":"24h"}]}`
	w = doDashJSON(r, "POST", "/api/dashboards", map[string]interface{}{
		"name":        "Bob WAN Links",
		"config":      bobCfg,
		"set_primary": true,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("bob create dashboard failed: %d %s", w.Code, w.Body.String())
	}
	var bobDash DashboardItem
	_ = json.Unmarshal(w.Body.Bytes(), &bobDash)
	if bobDash.Name != "Bob WAN Links" || !bobDash.IsPrimary || !bobDash.CanEdit || !bobDash.CanDelete || bobDash.IsDefault {
		t.Fatalf("unexpected bob dashboard: %+v", bobDash)
	}

	// Bob verifies his primary dashboard loads as primary on GET /api/dashboards
	w = doDashJSON(r, "GET", "/api/dashboards", nil)
	var bobList listResp
	_ = json.Unmarshal(w.Body.Bytes(), &bobList)
	if len(bobList.Dashboards) != 2 || bobList.PrimaryDashboardID != bobDash.ID {
		t.Fatalf("expected bob to have 2 dashboards with primary=%d, got %+v", bobDash.ID, bobList)
	}

	// Bob renames and updates his custom dashboard
	bobCfg2 := `{"grid_cols":4,"widgets":[{"id":301,"portId":12,"duration":"7d"}]}`
	w = doDashJSON(r, "PUT", fmt.Sprintf("/api/dashboards/%d", bobDash.ID), map[string]interface{}{
		"name":   "Bob Core WAN",
		"config": bobCfg2,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("bob update own dashboard failed: %d %s", w.Code, w.Body.String())
	}

	// 5. Alice cannot see, edit, delete, or set as primary Bob's custom dashboard
	current = alice
	w = doDashJSON(r, "GET", "/api/dashboards", nil)
	var aliceList listResp
	_ = json.Unmarshal(w.Body.Bytes(), &aliceList)
	if len(aliceList.Dashboards) != 1 || aliceList.Dashboards[0].ID != def.ID {
		t.Fatalf("alice should not see bob's dashboard: %+v", aliceList)
	}
	if w := doDashJSON(r, "PUT", fmt.Sprintf("/api/dashboards/%d", bobDash.ID), map[string]interface{}{"name": "Hacked"}); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for alice editing bob's dashboard, got %d", w.Code)
	}
	if w := doDashJSON(r, "POST", fmt.Sprintf("/api/dashboards/%d/primary", bobDash.ID), nil); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for alice setting bob's dashboard primary, got %d", w.Code)
	}
	if w := doDashJSON(r, "DELETE", fmt.Sprintf("/api/dashboards/%d", bobDash.ID), nil); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for alice deleting bob's dashboard, got %d", w.Code)
	}

	// 6. Bob switches primary back to Default, then back to his custom dashboard, then deletes his custom dashboard -> falls back to Default
	current = bob
	if w := doDashJSON(r, "POST", fmt.Sprintf("/api/dashboards/%d/primary", def.ID), nil); w.Code != http.StatusOK {
		t.Fatalf("bob set default as primary failed: %d", w.Code)
	}
	if w := doDashJSON(r, "POST", fmt.Sprintf("/api/dashboards/%d/primary", bobDash.ID), nil); w.Code != http.StatusOK {
		t.Fatalf("bob set own dashboard as primary failed: %d", w.Code)
	}
	w = doDashJSON(r, "DELETE", fmt.Sprintf("/api/dashboards/%d", bobDash.ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("bob delete own dashboard failed: %d %s", w.Code, w.Body.String())
	}

	w = doDashJSON(r, "GET", "/api/dashboards", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &bobList)
	if len(bobList.Dashboards) != 1 || bobList.PrimaryDashboardID != def.ID {
		t.Fatalf("expected fallback to default dashboard %d after delete, got %+v", def.ID, bobList)
	}
}
