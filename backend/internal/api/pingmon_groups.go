package api

import (
	"database/sql"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"opennetwork/internal/db"
	"opennetwork/internal/pingmon"

	"github.com/gin-gonic/gin"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type pingGroupResponse struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Color        string `json:"color"`
	AlertMode    string `json:"alert_mode"` // individual | outage_only | muted
	AlertCap     int    `json:"alert_cap"`  // 0 = unlimited, >= 1 = max group outage alerts until recovered
	SortOrder    int    `json:"sort_order"`
	TotalCount   int    `json:"total_count"`
	UpCount      int    `json:"up_count"`
	DownCount    int    `json:"down_count"`
	PendingCount int    `json:"pending_count"`
	PausedCount  int    `json:"paused_count"`
	Status       string `json:"status"` // up | down | pending | paused | empty
}

type pingGroupRequest struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Color       string   `json:"color"`
	AlertMode   string   `json:"alert_mode"`
	AlertCap    *int     `json:"alert_cap"`
	SortOrder   int      `json:"sort_order"`
	MonitorIDs  *[]int64 `json:"monitor_ids,omitempty"`
}

func normalizeGroupColor(c string) string {
	c = strings.TrimSpace(c)
	if hexColorPattern.MatchString(c) {
		return strings.ToLower(c)
	}
	return "#10b981"
}

// GET /api/pingmon/groups
func GetPingGroups(c *gin.Context) {
	rows, err := db.DB.Query(`
		SELECT id, name, COALESCE(description, ''), COALESCE(color, '#10b981'),
		       COALESCE(alert_mode, 'individual'), alert_cap, sort_order
		FROM ping_groups
		ORDER BY sort_order ASC, LOWER(name) ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load monitor groups"})
		return
	}

	groups := []pingGroupResponse{}
	idxByID := map[int64]int{}
	for rows.Next() {
		var g pingGroupResponse
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Color, &g.AlertMode, &g.AlertCap, &g.SortOrder); err != nil {
			continue
		}
		g.AlertMode = pingmon.NormalizeGroupAlertMode(g.AlertMode)
		g.Color = normalizeGroupColor(g.Color)
		g.Status = "empty"
		idxByID[g.ID] = len(groups)
		groups = append(groups, g)
	}
	rows.Close()

	// Enrich each group with live status rollups across its monitors
	mRows, err := db.DB.Query(`
		SELECT pm.group_id, pm.enabled,
		       COALESCE((SELECT status FROM ping_heartbeats ph WHERE ph.monitor_id = pm.id ORDER BY ph.timestamp DESC, ph.id DESC LIMIT 1), -1)
		FROM ping_monitors pm
		WHERE pm.group_id IS NOT NULL`)
	if err == nil {
		for mRows.Next() {
			var gid sql.NullInt64
			var enabledInt, lastStatus int
			if err := mRows.Scan(&gid, &enabledInt, &lastStatus); err != nil || !gid.Valid {
				continue
			}
			idx, ok := idxByID[gid.Int64]
			if !ok {
				continue
			}
			g := &groups[idx]
			g.TotalCount++
			if enabledInt == 0 {
				g.PausedCount++
				continue
			}
			switch lastStatus {
			case pingmon.StatusUp:
				g.UpCount++
			case pingmon.StatusDown:
				g.DownCount++
			default:
				g.PendingCount++
			}
		}
		mRows.Close()
	}

	for i := range groups {
		g := &groups[i]
		switch {
		case g.TotalCount == 0:
			g.Status = "empty"
		case g.DownCount > 0:
			g.Status = "down"
		case g.PendingCount > 0:
			g.Status = "pending"
		case g.UpCount > 0:
			g.Status = "up"
		default:
			g.Status = "paused"
		}
	}

	c.JSON(http.StatusOK, groups)
}

// POST /api/pingmon/groups  (create or update group + optional monitor assignment)
func SavePingGroup(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req pingGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Group name is required"})
		return
	}
	if len(req.Name) > 80 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Group name must be 80 characters or fewer"})
		return
	}
	req.Color = normalizeGroupColor(req.Color)
	req.AlertMode = pingmon.NormalizeGroupAlertMode(req.AlertMode)
	alertCap := 1
	if req.AlertCap != nil {
		alertCap = clamp(*req.AlertCap, 0, 100)
	}

	id := req.ID
	if id > 0 {
		res, err := db.DB.Exec(`
			UPDATE ping_groups
			SET name = ?, description = ?, color = ?, alert_mode = ?, alert_cap = ?, sort_order = ?
			WHERE id = ?`,
			req.Name, req.Description, req.Color, req.AlertMode, alertCap, req.SortOrder, id)
		if err != nil {
			if db.IsUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "A group with this name already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update group"})
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
			return
		}
	} else {
		err := db.DB.QueryRow(`
			INSERT INTO ping_groups (name, description, color, alert_mode, alert_cap, sort_order)
			VALUES (?, ?, ?, ?, ?, ?)
			RETURNING id`,
			req.Name, req.Description, req.Color, req.AlertMode, alertCap, req.SortOrder).Scan(&id)
		if err != nil {
			if db.IsUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "A group with this name already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create group"})
			return
		}
	}

	// Optional bulk monitor membership update
	if req.MonitorIDs != nil {
		if _, err := db.DB.Exec(`UPDATE ping_monitors SET group_id = NULL WHERE group_id = ?`, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Group saved, but failed updating members"})
			return
		}
		for _, mid := range *req.MonitorIDs {
			if mid > 0 {
				_, _ = db.DB.Exec(`UPDATE ping_monitors SET group_id = ? WHERE id = ?`, id, mid)
			}
		}
	}

	pingmon.ResetGroupState(id)
	c.JSON(http.StatusOK, gin.H{"message": "Group saved", "id": id})
}

// DELETE /api/pingmon/groups/:id
// Monitors inside the group are preserved and moved back to Ungrouped.
func DeletePingGroup(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group id"})
		return
	}

	_, _ = db.DB.Exec(`UPDATE ping_monitors SET group_id = NULL WHERE group_id = ?`, id)
	res, err := db.DB.Exec(`DELETE FROM ping_groups WHERE id = ?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete group"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}
	pingmon.ResetGroupState(id)
	c.JSON(http.StatusOK, gin.H{"message": "Group deleted; monitors moved to Ungrouped"})
}

// POST /api/pingmon/groups/:id/action  {action: "pause"|"resume"|"mute"|"unmute"|"outage_only"}
func GroupBulkAction(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group id"})
		return
	}
	var req struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	var exists int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM ping_groups WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case "pause", "resume":
		enabled := 0
		if req.Action == "resume" {
			enabled = 1
		}
		rows, err := db.DB.Query(`SELECT id FROM ping_monitors WHERE group_id = ?`, id)
		var mids []int64
		if err == nil {
			for rows.Next() {
				var mid int64
				if rows.Scan(&mid) == nil {
					mids = append(mids, mid)
				}
			}
			rows.Close()
		}
		if _, err := db.DB.Exec(`UPDATE ping_monitors SET enabled = ? WHERE group_id = ?`, enabled, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update group monitors"})
			return
		}
		for _, mid := range mids {
			pingmon.Trigger(mid)
		}
		pingmon.ResetGroupState(id)
		c.JSON(http.StatusOK, gin.H{"message": "Group monitors updated", "affected": len(mids)})

	case "mute":
		if _, err := db.DB.Exec(`UPDATE ping_groups SET alert_mode = ?, in_outage = 0, outage_since = '', alerts_sent = 0 WHERE id = ?`, pingmon.GroupAlertMuted, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mute group"})
			return
		}
		pingmon.ResetGroupState(id)
		c.JSON(http.StatusOK, gin.H{"message": "Group alerts muted"})

	case "unmute":
		if _, err := db.DB.Exec(`UPDATE ping_groups SET alert_mode = ?, in_outage = 0, outage_since = '', alerts_sent = 0 WHERE id = ?`, pingmon.GroupAlertIndividual, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unmute group"})
			return
		}
		pingmon.ResetGroupState(id)
		c.JSON(http.StatusOK, gin.H{"message": "Group alerts enabled"})

	case "outage_only":
		if _, err := db.DB.Exec(`UPDATE ping_groups SET alert_mode = ? WHERE id = ?`, pingmon.GroupAlertOutageOnly, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update group alert mode"})
			return
		}
		pingmon.ResetGroupState(id)
		c.JSON(http.StatusOK, gin.H{"message": "Group set to outage-only alerts"})

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported group action"})
	}
}
