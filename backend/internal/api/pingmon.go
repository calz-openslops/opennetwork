package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/pingmon"

	"github.com/gin-gonic/gin"
)

// ==============================================================================
// TOOL 2: DEVICE MONITOR (PING) HANDLERS
// ==============================================================================

type pingBeat struct {
	Status    int      `json:"status"`
	LatencyMs *float64 `json:"latency_ms"`
	Message   string   `json:"message"`
	Timestamp string   `json:"timestamp"`
}

type pingMonitorResponse struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Host            string     `json:"host"`
	MonitorType     string     `json:"monitor_type"` // ping | docker
	DockerHost      string     `json:"docker_host"`
	DockerContainer string     `json:"docker_container"`
	GroupID         *int64     `json:"group_id"`
	GroupName       string     `json:"group_name"`
	GroupColor      string     `json:"group_color"`
	GroupAlertMode  string     `json:"group_alert_mode"`
	IntervalSec     int        `json:"interval_sec"`
	Retries         int        `json:"retries"`
	TimeoutSec      int        `json:"timeout_sec"`
	Notify          bool       `json:"notify"`
	AlertCap        int        `json:"alert_cap"`
	Enabled         bool       `json:"enabled"`
	Status          string     `json:"status"` // up | down | pending | paused | unknown
	LastLatencyMs   *float64   `json:"last_latency_ms"`
	LastCheck       string     `json:"last_check"`
	LastMessage     string     `json:"last_message"`
	Uptime24h       *float64   `json:"uptime_24h"`
	Uptime30d       *float64   `json:"uptime_30d,omitempty"`
	AvgLatency24h   *float64   `json:"avg_latency_24h"`
	Beats           []pingBeat `json:"beats"`
}

// toISO converts a database timestamp (time.Time or text) into RFC3339 UTC for the browser.
func toISO(raw interface{}) string {
	return formatRawTimestamp(raw)
}

func sinceUTC(d time.Duration) time.Time {
	return time.Now().UTC().Add(-d)
}

func statusLabel(status int) string {
	switch status {
	case pingmon.StatusUp:
		return "up"
	case pingmon.StatusDown:
		return "down"
	case pingmon.StatusPending:
		return "pending"
	}
	return "unknown"
}

func uptimeSince(id int64, d time.Duration) *float64 {
	var total, down sql.NullInt64
	db.DB.QueryRow(`SELECT COUNT(*), SUM(CASE WHEN status = 0 THEN 1 ELSE 0 END) FROM ping_heartbeats WHERE monitor_id = ? AND timestamp >= ?`,
		id, sinceUTC(d)).Scan(&total, &down)
	if !total.Valid || total.Int64 == 0 {
		return nil
	}
	v := float64(total.Int64-down.Int64) / float64(total.Int64) * 100
	return &v
}

func recentBeats(id int64, limit int) []pingBeat {
	beats := []pingBeat{}
	rows, err := db.DB.Query(`SELECT status, latency_ms, COALESCE(message, ''), timestamp FROM ping_heartbeats WHERE monitor_id = ? ORDER BY timestamp DESC, id DESC LIMIT ?`, id, limit)
	if err != nil {
		return beats
	}
	defer rows.Close()
	for rows.Next() {
		var b pingBeat
		var lat sql.NullFloat64
		var rawTS interface{}
		if err := rows.Scan(&b.Status, &lat, &b.Message, &rawTS); err != nil {
			continue
		}
		if lat.Valid {
			v := lat.Float64
			b.LatencyMs = &v
		}
		b.Timestamp = toISO(rawTS)
		beats = append(beats, b)
	}
	// Oldest first, like a timeline
	for i, j := 0, len(beats)-1; i < j; i, j = i+1, j-1 {
		beats[i], beats[j] = beats[j], beats[i]
	}
	return beats
}

func loadPingMonitors(whereID int64) ([]pingMonitorResponse, error) {
	query := `
		SELECT pm.id, pm.name, pm.host, pm.monitor_type, pm.docker_host, pm.docker_container,
		       pm.group_id, COALESCE(g.name, ''), COALESCE(g.color, ''), COALESCE(g.alert_mode, ''),
		       pm.interval_sec, pm.retries, pm.timeout_sec, pm.notify, pm.alert_cap, pm.enabled
		FROM ping_monitors pm
		LEFT JOIN ping_groups g ON g.id = pm.group_id`
	args := []interface{}{}
	if whereID > 0 {
		query += ` WHERE pm.id = ?`
		args = append(args, whereID)
	}
	query += ` ORDER BY LOWER(pm.name)`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	var list []pingMonitorResponse
	for rows.Next() {
		var m pingMonitorResponse
		var gid sql.NullInt64
		var notifyInt, enabledInt int
		if err := rows.Scan(
			&m.ID, &m.Name, &m.Host, &m.MonitorType, &m.DockerHost, &m.DockerContainer,
			&gid, &m.GroupName, &m.GroupColor, &m.GroupAlertMode,
			&m.IntervalSec, &m.Retries, &m.TimeoutSec, &notifyInt, &m.AlertCap, &enabledInt,
		); err != nil {
			continue
		}
		if gid.Valid && m.GroupName != "" {
			v := gid.Int64
			m.GroupID = &v
			m.GroupAlertMode = pingmon.NormalizeGroupAlertMode(m.GroupAlertMode)
		} else {
			m.GroupName = ""
			m.GroupColor = ""
			m.GroupAlertMode = ""
		}
		m.MonitorType = pingmon.NormalizeMonitorType(m.MonitorType)
		m.Notify = notifyInt == 1
		m.Enabled = enabledInt == 1
		list = append(list, m)
	}
	rows.Close() // release before running per-monitor queries

	for i := range list {
		m := &list[i]
		m.Beats = recentBeats(m.ID, 50)
		m.Status = "unknown"
		if n := len(m.Beats); n > 0 {
			last := m.Beats[n-1]
			m.Status = statusLabel(last.Status)
			m.LastLatencyMs = last.LatencyMs
			m.LastCheck = last.Timestamp
			m.LastMessage = last.Message
		}
		if !m.Enabled {
			m.Status = "paused"
		}
		m.Uptime24h = uptimeSince(m.ID, 24*time.Hour)

		var avg sql.NullFloat64
		db.DB.QueryRow(`SELECT AVG(latency_ms) FROM ping_heartbeats WHERE monitor_id = ? AND latency_ms IS NOT NULL AND timestamp >= ?`,
			m.ID, sinceUTC(24*time.Hour)).Scan(&avg)
		if avg.Valid {
			v := avg.Float64
			m.AvgLatency24h = &v
		}
	}
	if list == nil {
		list = []pingMonitorResponse{}
	}
	return list, nil
}

// GET /api/pingmon/monitors
func GetPingMonitors(c *gin.Context) {
	list, err := loadPingMonitors(0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load monitors"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GET /api/pingmon/monitors/:id  (detail incl. 30d uptime and status-change events)
func GetPingMonitor(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid monitor id"})
		return
	}
	list, err := loadPingMonitors(id)
	if err != nil || len(list) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monitor not found"})
		return
	}
	m := list[0]
	m.Beats = recentBeats(id, 100)
	m.Uptime30d = uptimeSince(id, 30*24*time.Hour)

	type event struct {
		Status    string `json:"status"`
		Message   string `json:"message"`
		Timestamp string `json:"timestamp"`
	}
	events := []event{}
	rows, err := db.DB.Query(`SELECT status, COALESCE(message, ''), timestamp FROM ping_events WHERE monitor_id = ? ORDER BY timestamp DESC, id DESC LIMIT 25`, id)
	if err == nil {
		for rows.Next() {
			var s int
			var e event
			var rawTS interface{}
			if rows.Scan(&s, &e.Message, &rawTS) == nil {
				e.Status = statusLabel(s)
				e.Timestamp = toISO(rawTS)
				events = append(events, e)
			}
		}
		rows.Close()
	}

	c.JSON(http.StatusOK, gin.H{"monitor": m, "events": events})
}

// GET /api/pingmon/monitors/:id/heartbeats?duration=1h|3h|24h|7d  (latency chart data)
func GetPingHeartbeats(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid monitor id"})
		return
	}
	durations := map[string]time.Duration{
		"1h": time.Hour, "3h": 3 * time.Hour, "6h": 6 * time.Hour,
		"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour,
	}
	d, ok := durations[c.DefaultQuery("duration", "3h")]
	if !ok {
		d = 3 * time.Hour
	}

	var rows *sql.Rows
	if d > 24*time.Hour {
		// Bucket into 15-minute averages to keep the chart light
		rows, err = db.DB.Query(`
			SELECT MIN(status), AVG(latency_ms),
			       to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC') + (floor(extract(minute FROM timestamp AT TIME ZONE 'UTC') / 15) * interval '15 minutes'), 'YYYY-MM-DD"T"HH24:MI:00"Z"') AS bucket
			FROM ping_heartbeats WHERE monitor_id = ? AND timestamp >= ?
			GROUP BY bucket ORDER BY bucket ASC`, id, sinceUTC(d))
	} else {
		rows, err = db.DB.Query(`SELECT status, latency_ms, timestamp FROM ping_heartbeats WHERE monitor_id = ? AND timestamp >= ? ORDER BY timestamp ASC`, id, sinceUTC(d))
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load heartbeats"})
		return
	}
	defer rows.Close()

	beats := []pingBeat{}
	for rows.Next() {
		var b pingBeat
		var lat sql.NullFloat64
		var rawTS interface{}
		if err := rows.Scan(&b.Status, &lat, &rawTS); err != nil {
			continue
		}
		if lat.Valid {
			v := lat.Float64
			b.LatencyMs = &v
		}
		b.Timestamp = toISO(rawTS)
		beats = append(beats, b)
	}
	c.JSON(http.StatusOK, beats)
}

type pingMonitorRequest struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Host            string `json:"host"`
	MonitorType     string `json:"monitor_type"` // "ping" | "docker"
	DockerHost      string `json:"docker_host"`
	DockerContainer string `json:"docker_container"`
	GroupID         *int64 `json:"group_id"`
	IntervalSec     int    `json:"interval_sec"`
	Retries         int    `json:"retries"`
	TimeoutSec      int    `json:"timeout_sec"`
	Notify          bool   `json:"notify"`
	AlertCap        *int   `json:"alert_cap"`
	Enabled         bool   `json:"enabled"`
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// POST /api/pingmon/monitors  (create or update)
func SavePingMonitor(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req pingMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Host = strings.TrimSpace(req.Host)
	req.MonitorType = pingmon.NormalizeMonitorType(req.MonitorType)
	req.DockerHost = strings.TrimSpace(req.DockerHost)
	req.DockerContainer = strings.TrimPrefix(strings.TrimSpace(req.DockerContainer), "/")

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Friendly name is required"})
		return
	}

	if req.MonitorType == pingmon.TypeDocker {
		displayHost, _, _, err := pingmon.NormalizeDockerHost(req.DockerHost)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !pingmon.ValidContainerName(req.DockerContainer) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid Docker container name or ID"})
			return
		}
		req.DockerHost = displayHost
		req.Host = req.DockerContainer + " @ " + displayHost
	} else {
		if !pingmon.ValidHost(req.Host) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid hostname or IP address"})
			return
		}
		req.DockerHost = ""
		req.DockerContainer = ""
	}

	if req.IntervalSec == 0 {
		req.IntervalSec = 60
	}
	if req.TimeoutSec == 0 {
		req.TimeoutSec = 2
	}
	req.IntervalSec = clamp(req.IntervalSec, 10, 86400)
	req.Retries = clamp(req.Retries, 0, 10)
	req.TimeoutSec = clamp(req.TimeoutSec, 1, 30)
	alertCap := 1
	if req.AlertCap != nil {
		alertCap = clamp(*req.AlertCap, 0, 100)
	}

	var groupVal interface{} = nil
	if req.GroupID != nil && *req.GroupID > 0 {
		var exists int
		if err := db.DB.QueryRow(`SELECT COUNT(*) FROM ping_groups WHERE id = ?`, *req.GroupID).Scan(&exists); err != nil || exists == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Selected group does not exist"})
			return
		}
		groupVal = *req.GroupID
	}

	id := req.ID
	if id > 0 {
		res, err := db.DB.Exec(`
			UPDATE ping_monitors
			SET name=?, host=?, monitor_type=?, docker_host=?, docker_container=?, group_id=?,
			    interval_sec=?, retries=?, timeout_sec=?, notify=?, alert_cap=?, enabled=?
			WHERE id=?`,
			req.Name, req.Host, req.MonitorType, req.DockerHost, req.DockerContainer, groupVal,
			req.IntervalSec, req.Retries, req.TimeoutSec, boolInt(req.Notify), alertCap, boolInt(req.Enabled), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update monitor"})
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Monitor not found"})
			return
		}
	} else {
		err := db.DB.QueryRow(`
			INSERT INTO ping_monitors (
				name, host, monitor_type, docker_host, docker_container, group_id,
				interval_sec, retries, timeout_sec, notify, alert_cap, enabled
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id`,
			req.Name, req.Host, req.MonitorType, req.DockerHost, req.DockerContainer, groupVal,
			req.IntervalSec, req.Retries, req.TimeoutSec, boolInt(req.Notify), alertCap, boolInt(req.Enabled)).Scan(&id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create monitor"})
			return
		}
	}

	if req.GroupID != nil && *req.GroupID > 0 {
		pingmon.ResetGroupState(*req.GroupID)
	}
	pingmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Monitor saved", "id": id})
}

// POST /api/pingmon/monitors/:id/toggle  (pause / resume)
func TogglePingMonitor(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid monitor id"})
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	if _, err := db.DB.Exec(`UPDATE ping_monitors SET enabled = ? WHERE id = ?`, boolInt(req.Enabled), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update monitor"})
		return
	}
	pingmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Monitor updated"})
}

// DELETE /api/pingmon/monitors/:id
func DeletePingMonitor(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid monitor id"})
		return
	}
	// Explicit cleanup (PRAGMA foreign_keys is per-connection in SQLite)
	db.DB.Exec(`DELETE FROM ping_heartbeats WHERE monitor_id = ?`, id)
	db.DB.Exec(`DELETE FROM ping_events WHERE monitor_id = ?`, id)
	if _, err := db.DB.Exec(`DELETE FROM ping_monitors WHERE id = ?`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete monitor"})
		return
	}
	pingmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Monitor deleted"})
}

// POST /api/pingmon/test  {host, timeout_sec}
func TestPing(c *gin.Context) {
	var req struct {
		Host       string `json:"host"`
		TimeoutSec int    `json:"timeout_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	req.Host = strings.TrimSpace(req.Host)
	if !pingmon.ValidHost(req.Host) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid hostname or IP address"})
		return
	}
	latency, err := pingmon.Ping(req.Host, clamp(req.TimeoutSec, 1, 10))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "latency_ms": latency})
}

// POST /api/pingmon/docker/containers  {docker_host, timeout_sec}
func ListDockerContainersHandler(c *gin.Context) {
	var req struct {
		DockerHost string `json:"docker_host"`
		TimeoutSec int    `json:"timeout_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	containers, err := pingmon.ListDockerContainers(req.DockerHost, clamp(req.TimeoutSec, 2, 15))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, containers)
}

// POST /api/pingmon/docker/test  {docker_host, docker_container, timeout_sec}
func TestDockerContainerHandler(c *gin.Context) {
	var req struct {
		DockerHost      string `json:"docker_host"`
		DockerContainer string `json:"docker_container"`
		TimeoutSec      int    `json:"timeout_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "Invalid payload"})
		return
	}
	latency, message, up, err := pingmon.CheckDockerContainer(req.DockerHost, req.DockerContainer, clamp(req.TimeoutSec, 1, 15))
	if err != nil || !up {
		msg := message
		if msg == "" && err != nil {
			msg = err.Error()
		}
		c.JSON(http.StatusOK, gin.H{"ok": false, "latency_ms": latency, "message": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "latency_ms": latency, "message": message})
}
