package api

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/logcollector"

	"github.com/gin-gonic/gin"
)

// ==============================================================================
// TOOL 5: ROUTER LOG RECORD (SYSLOG + UNIFI CONTROLLER API + REDIS LIVE TAIL)
// ==============================================================================

type logSourceRequest struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Vendor          string `json:"vendor"`
	IngestMode      string `json:"ingest_mode"`
	SourceIP        string `json:"source_ip"`
	APIURL          string `json:"api_url"`
	APISite         string `json:"api_site"`
	APIUsername     string `json:"api_username"`
	APIPassword     string `json:"api_password"`
	APIKey          string `json:"api_key"`
	TLSSkipVerify   bool   `json:"tls_skip_verify"`
	PollIntervalSec int    `json:"poll_interval_sec"`
	Enabled         bool   `json:"enabled"`
}

// GET /api/logs/status
func GetLogsStatus(c *gin.Context) {
	st := logcollector.GetStatus()

	var totalLogs, last24h, blocked24h int64
	var activeSources int
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM router_logs`).Scan(&totalLogs)
	since24h := time.Now().UTC().Add(-24 * time.Hour)
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM router_logs WHERE timestamp >= ?`, since24h).Scan(&last24h)
	_ = db.DB.QueryRow(`
		SELECT COUNT(*) FROM router_logs
		WHERE timestamp >= ? AND (action IN ('deny','drop','reject','blocked') OR severity IN ('emerg','alert','crit','error'))`,
		since24h,
	).Scan(&blocked24h)
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM log_sources WHERE enabled = 1`).Scan(&activeSources)

	retentionDays := getSettingInt("log_retention_days", 30, 1, 3650)
	redisConnected, redisAddr, _, _ := db.RedisStats()

	c.JSON(http.StatusOK, gin.H{
		"syslog_port":         st.Port,
		"recording_enabled":   st.RecordingEnabled,
		"udp_listening":       st.UDPListening,
		"tcp_listening":       st.TCPListening,
		"accept_unregistered": st.AcceptUnregistered,
		"queue_depth":         st.QueueDepth,
		"ingested_since_boot": st.TotalIngestedSinceBoot,
		"last_error":          st.LastError,
		"total_logs":          totalLogs,
		"logs_24h":            last24h,
		"blocked_errors_24h":  blocked24h,
		"active_sources":      activeSources,
		"retention_days":      retentionDays,
		"redis_connected":     redisConnected,
		"redis_addr":          redisAddr,
	})
}

// GET /api/logs/config
func GetLogsConfig(c *gin.Context) {
	retentionDays := getSettingInt("log_retention_days", 30, 1, 3650)
	acceptUnreg := strings.ToLower(getSettingStr("log_accept_unregistered", "true")) != "false"
	recordingEnabled := strings.ToLower(getSettingStr("log_recording_enabled", "true")) != "false"
	st := logcollector.GetStatus()

	c.JSON(http.StatusOK, gin.H{
		"recording_enabled":   recordingEnabled,
		"retention_days":      retentionDays,
		"accept_unregistered": acceptUnreg,
		"syslog_port":         st.Port,
		"udp_listening":       st.UDPListening,
		"tcp_listening":       st.TCPListening,
	})
}

// POST /api/logs/config
func SaveLogsConfig(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req struct {
		RecordingEnabled   *bool `json:"recording_enabled"`
		RetentionDays      int   `json:"retention_days"`
		AcceptUnregistered *bool `json:"accept_unregistered"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	if req.RetentionDays > 0 {
		days := clamp(req.RetentionDays, 1, 3650)
		upsertSetting("log_retention_days", strconv.Itoa(days))
	}
	if req.AcceptUnregistered != nil {
		if *req.AcceptUnregistered {
			upsertSetting("log_accept_unregistered", "true")
		} else {
			upsertSetting("log_accept_unregistered", "false")
		}
	}
	if req.RecordingEnabled != nil {
		if *req.RecordingEnabled {
			upsertSetting("log_recording_enabled", "true")
		} else {
			upsertSetting("log_recording_enabled", "false")
		}
	}
	logcollector.ReloadSources()

	days := getSettingInt("log_retention_days", 30, 1, 3650)
	unreg := strings.ToLower(getSettingStr("log_accept_unregistered", "true")) != "false"
	rec := strings.ToLower(getSettingStr("log_recording_enabled", "true")) != "false"
	c.JSON(http.StatusOK, gin.H{
		"message":             "Log collector settings saved",
		"recording_enabled":   rec,
		"retention_days":      days,
		"accept_unregistered": unreg,
	})
}

// GET /api/logs/sources
func GetLogSources(c *gin.Context) {
	rows, err := db.DB.Query(`
		SELECT id, name, vendor, ingest_mode, source_ip, api_url, api_site,
		       api_username, api_password, api_key, tls_skip_verify, poll_interval_sec,
		       enabled, last_log_at, last_poll_status, last_poll_error, logs_ingested, created_at
		FROM log_sources
		ORDER BY LOWER(name) ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load log sources"})
		return
	}
	defer rows.Close()

	list := []logcollector.LogSource{}
	for rows.Next() {
		var s logcollector.LogSource
		var pass, key string
		var tlsInt, enInt int
		var lastLog sql.NullTime
		var createdAt time.Time
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Vendor, &s.IngestMode, &s.SourceIP, &s.APIURL, &s.APISite,
			&s.APIUsername, &pass, &key, &tlsInt, &s.PollIntervalSec,
			&enInt, &lastLog, &s.LastPollStatus, &s.LastPollError, &s.LogsIngested, &createdAt,
		); err != nil {
			continue
		}
		s.Vendor = logcollector.NormalizeVendor(s.Vendor)
		s.IngestMode = logcollector.NormalizeIngestMode(s.Vendor, s.IngestMode)
		s.TLSSkipVerify = tlsInt == 1
		s.Enabled = enInt == 1
		s.HasAPIPassword = pass != ""
		s.HasAPIKey = key != ""
		s.LastLogAt = logcollector.NullableTime(lastLog)
		s.CreatedAt = createdAt.UTC()
		list = append(list, s)
	}
	c.JSON(http.StatusOK, list)
}

// POST /api/logs/sources
func SaveLogSource(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req logSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.SourceIP = strings.TrimSpace(req.SourceIP)
	req.APIURL = strings.TrimSpace(req.APIURL)
	req.APISite = strings.TrimSpace(req.APISite)
	req.APIUsername = strings.TrimSpace(req.APIUsername)
	req.APIKey = strings.TrimSpace(req.APIKey)

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Device / Controller name is required"})
		return
	}

	vendor := logcollector.NormalizeVendor(req.Vendor)
	if vendor == logcollector.VendorGeneric {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported vendor (choose MikroTik, FortiGate, UniFi OS, or UniFi Docker)"})
		return
	}
	mode := logcollector.NormalizeIngestMode(vendor, req.IngestMode)
	if req.APISite == "" {
		req.APISite = "default"
	}
	pollSec := req.PollIntervalSec
	if pollSec == 0 {
		pollSec = 60
	}
	pollSec = clamp(pollSec, 15, 3600)

	if !logcollector.IsUniFiVendor(vendor) && req.SourceIP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Router IP address is required to match incoming syslog messages"})
		return
	}
	if logcollector.IsUniFiVendor(vendor) && (mode == logcollector.IngestAPI || mode == logcollector.IngestBoth) && req.APIURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UniFi Controller URL is required for API collection"})
		return
	}
	if logcollector.IsUniFiVendor(vendor) && mode == logcollector.IngestSyslog && req.SourceIP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UniFi Gateway / Controller IP is required for Syslog matching"})
		return
	}

	id := req.ID
	if id > 0 {
		// Preserve existing secrets if left blank during edit
		var oldPass, oldKey string
		if err := db.DB.QueryRow(`SELECT api_password, api_key FROM log_sources WHERE id = ?`, id).Scan(&oldPass, &oldKey); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Log source not found"})
			return
		}
		passToSave := req.APIPassword
		if passToSave == "" {
			passToSave = oldPass
		}
		keyToSave := req.APIKey
		if keyToSave == "" {
			keyToSave = oldKey
		}

		_, err := db.DB.Exec(`
			UPDATE log_sources
			SET name = ?, vendor = ?, ingest_mode = ?, source_ip = ?, api_url = ?, api_site = ?,
			    api_username = ?, api_password = ?, api_key = ?, tls_skip_verify = ?, poll_interval_sec = ?, enabled = ?
			WHERE id = ?`,
			req.Name, vendor, mode, req.SourceIP, req.APIURL, req.APISite,
			req.APIUsername, passToSave, keyToSave, boolInt(req.TLSSkipVerify), pollSec, boolInt(req.Enabled), id,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update log source"})
			return
		}
	} else {
		err := db.DB.QueryRow(`
			INSERT INTO log_sources (
				name, vendor, ingest_mode, source_ip, api_url, api_site,
				api_username, api_password, api_key, tls_skip_verify, poll_interval_sec, enabled
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id`,
			req.Name, vendor, mode, req.SourceIP, req.APIURL, req.APISite,
			req.APIUsername, req.APIPassword, req.APIKey, boolInt(req.TLSSkipVerify), pollSec, boolInt(req.Enabled),
		).Scan(&id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create log source"})
			return
		}
	}

	logcollector.ReloadSources()
	c.JSON(http.StatusOK, gin.H{"message": "Log source saved", "id": id})
}

// POST /api/logs/sources/:id/toggle
func ToggleLogSource(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid source ID"})
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	if _, err := db.DB.Exec(`UPDATE log_sources SET enabled = ? WHERE id = ?`, boolInt(req.Enabled), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update log source"})
		return
	}
	logcollector.ReloadSources()
	c.JSON(http.StatusOK, gin.H{"message": "Log source updated"})
}

// DELETE /api/logs/sources/:id
func DeleteLogSource(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid source ID"})
		return
	}
	if c.Query("purge_logs") == "1" {
		_, _ = db.DB.Exec(`DELETE FROM router_logs WHERE source_id = ?`, id)
	}
	if _, err := db.DB.Exec(`DELETE FROM log_sources WHERE id = ?`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete log source"})
		return
	}
	logcollector.ReloadSources()
	c.JSON(http.StatusOK, gin.H{"message": "Log source deleted"})
}

// POST /api/logs/sources/:id/poll
func PollLogSourceNow(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid source ID"})
		return
	}
	n, err := logcollector.PollSourceNow(id)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Polled %d events/alarms from UniFi controller", n), "fetched": n})
}

// POST /api/logs/sources/test-unifi
func TestUniFiLogSource(c *gin.Context) {
	var req logSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "message": "Invalid payload"})
		return
	}

	// If editing an existing source and secret fields were left blank, load stored credentials
	if req.ID > 0 && (req.APIPassword == "" || req.APIKey == "") {
		var oldPass, oldKey string
		if db.DB.QueryRow(`SELECT api_password, api_key FROM log_sources WHERE id = ?`, req.ID).Scan(&oldPass, &oldKey) == nil {
			if req.APIPassword == "" {
				req.APIPassword = oldPass
			}
			if req.APIKey == "" {
				req.APIKey = oldKey
			}
		}
	}

	src := logcollector.LogSource{
		ID:            req.ID,
		Name:          req.Name,
		Vendor:        logcollector.NormalizeVendor(req.Vendor),
		APIURL:        req.APIURL,
		APISite:       req.APISite,
		APIUsername:   req.APIUsername,
		APIPassword:   req.APIPassword,
		APIKey:        req.APIKey,
		TLSSkipVerify: req.TLSSkipVerify,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	res := logcollector.TestUniFiConnection(ctx, src)
	c.JSON(http.StatusOK, res)
}

// POST /api/logs/ingest/test  {vendor: "mikrotik"|"fortigate"|"unifi_os"|"unifi_docker"}
func IngestTestRouterLog(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req struct {
		Vendor string `json:"vendor"`
	}
	_ = c.ShouldBindJSON(&req)
	entry, err := logcollector.IngestTestSample(req.Vendor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed ingesting sample log: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Sample log ingested into PostgreSQL & Redis stream", "log": entry})
}

// POST /api/logs/purge
func PurgeRouterLogs(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req struct {
		RetentionDays int `json:"retention_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	var res sql.Result
	var err error
	if req.RetentionDays <= 0 {
		res, err = db.DB.Exec(`DELETE FROM router_logs`)
	} else {
		cutoff := time.Now().UTC().AddDate(0, 0, -req.RetentionDays)
		res, err = db.DB.Exec(`DELETE FROM router_logs WHERE timestamp < ?`, cutoff)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to purge router logs"})
		return
	}
	deleted, _ := res.RowsAffected()
	_, _ = db.DB.Exec(`VACUUM ANALYZE router_logs`)
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Purged %d router log(s) successfully", deleted),
		"deleted": deleted,
	})
}

func buildLogFilterQuery(c *gin.Context) (whereSQL string, args []interface{}, startTime, endTime time.Time, hasWindow bool, err error) {
	conds := []string{"1=1"}

	durationStr := strings.ToLower(strings.TrimSpace(c.DefaultQuery("duration", "24h")))
	if durationStr == "custom" {
		startStr := c.Query("start")
		endStr := c.Query("end")
		sT, errS := time.Parse(time.RFC3339, startStr)
		if errS != nil {
			sT, errS = time.ParseInLocation("2006-01-02T15:04", startStr, time.UTC)
		}
		eT, errE := time.Parse(time.RFC3339, endStr)
		if errE != nil {
			eT, errE = time.ParseInLocation("2006-01-02T15:04", endStr, time.UTC)
		}
		if errS != nil || errE != nil || !eT.After(sT) {
			return "", nil, time.Time{}, time.Time{}, false, fmt.Errorf("invalid custom time range")
		}
		startTime, endTime, hasWindow = sT.UTC(), eT.UTC(), true
		conds = append(conds, "timestamp >= ? AND timestamp <= ?")
		args = append(args, startTime, endTime)
	} else if durationStr != "all" {
		d, ok := parseFlexibleDuration(durationStr)
		if !ok {
			d = 24 * time.Hour
		}
		endTime = time.Now().UTC()
		startTime = endTime.Add(-d)
		hasWindow = true
		conds = append(conds, "timestamp >= ? AND timestamp <= ?")
		args = append(args, startTime, endTime)
	}

	if sidStr := strings.TrimSpace(c.Query("source_id")); sidStr != "" {
		if sid, perr := strconv.ParseInt(sidStr, 10, 64); perr == nil && sid > 0 {
			conds = append(conds, "source_id = ?")
			args = append(args, sid)
		}
	}

	if vendor := strings.TrimSpace(c.Query("vendor")); vendor != "" && vendor != "all" {
		conds = append(conds, "vendor = ?")
		args = append(args, logcollector.NormalizeVendor(vendor))
	}

	if sev := strings.ToLower(strings.TrimSpace(c.Query("severity"))); sev != "" && sev != "all" {
		switch sev {
		case "high", "errors":
			conds = append(conds, "severity IN ('emerg','alert','crit','error')")
		case "warn_plus":
			conds = append(conds, "severity IN ('emerg','alert','crit','error','warning')")
		default:
			conds = append(conds, "severity = ?")
			args = append(args, sev)
		}
	}

	if cat := strings.ToLower(strings.TrimSpace(c.Query("category"))); cat != "" && cat != "all" {
		conds = append(conds, "category = ?")
		args = append(args, cat)
	}

	if act := strings.ToLower(strings.TrimSpace(c.Query("action"))); act != "" && act != "all" {
		if act == "blocked_any" {
			conds = append(conds, "action IN ('deny','drop','reject','blocked')")
		} else {
			conds = append(conds, "action = ?")
			args = append(args, act)
		}
	}

	// Policy Violation IP Audit filter: matches EITHER src_ip OR dst_ip OR source_ip (exact or prefix)
	if ip := strings.TrimSpace(c.Query("ip")); ip != "" {
		clean := strings.TrimSuffix(ip, "*")
		if strings.HasSuffix(ip, "*") || strings.HasSuffix(ip, ".") {
			like := clean + "%"
			conds = append(conds, "(src_ip LIKE ? OR dst_ip LIKE ? OR source_ip LIKE ?)")
			args = append(args, like, like, like)
		} else {
			conds = append(conds, "(src_ip = ? OR dst_ip = ? OR source_ip = ?)")
			args = append(args, clean, clean, clean)
		}
	}

	if mac := strings.ToLower(strings.TrimSpace(c.Query("mac"))); mac != "" {
		conds = append(conds, "LOWER(mac_address) LIKE ?")
		args = append(args, "%"+mac+"%")
	}

	if user := strings.TrimSpace(c.Query("user")); user != "" {
		conds = append(conds, "LOWER(username) LIKE ?")
		args = append(args, "%"+strings.ToLower(user)+"%")
	}

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		conds = append(conds, `(
			to_tsvector('simple',
				coalesce(message, '') || ' ' ||
				coalesce(hostname, '') || ' ' ||
				coalesce(username, '') || ' ' ||
				coalesce(app_name, '') || ' ' ||
				coalesce(src_ip, '') || ' ' ||
				coalesce(dst_ip, '') || ' ' ||
				coalesce(mac_address, '')
			) @@ plainto_tsquery('simple', ?)
			OR message ILIKE ?
			OR hostname ILIKE ?
			OR username ILIKE ?
			OR src_ip ILIKE ?
			OR dst_ip ILIKE ?
			OR source_name ILIKE ?
		)`)
		args = append(args, q, like, like, like, like, like, like)
	}

	return strings.Join(conds, " AND "), args, startTime, endTime, hasWindow, nil
}

// GET /api/logs/search
func SearchRouterLogs(c *gin.Context) {
	whereSQL, args, startTime, endTime, hasWindow, err := buildLogFilterQuery(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limit := 100
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 500 {
		limit = l
	}
	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	offset := (page - 1) * limit

	// 1. Total matching count
	var total int64
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM router_logs WHERE "+whereSQL, args...).Scan(&total); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed querying router logs count"})
		return
	}

	// 2. Paginated rows
	listArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := db.DB.Query(`
		SELECT id, source_id, source_name, source_ip, vendor, protocol_ingest,
		       timestamp, severity, category, action,
		       src_ip, src_port, dst_ip, dst_port, net_proto,
		       mac_address, username, hostname, app_name,
		       message, raw_message, extra_json::text
		FROM router_logs
		WHERE `+whereSQL+`
		ORDER BY timestamp DESC, id DESC
		LIMIT ? OFFSET ?`, listArgs...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed querying router logs"})
		return
	}
	defer rows.Close()

	logs := []logcollector.LogEntry{}
	for rows.Next() {
		var e logcollector.LogEntry
		var sid sql.NullInt64
		var extraText string
		if err := rows.Scan(
			&e.ID, &sid, &e.SourceName, &e.SourceIP, &e.Vendor, &e.ProtocolIngest,
			&e.Timestamp, &e.Severity, &e.Category, &e.Action,
			&e.SrcIP, &e.SrcPort, &e.DstIP, &e.DstPort, &e.NetProto,
			&e.MACAddress, &e.Username, &e.Hostname, &e.AppName,
			&e.Message, &e.RawMessage, &extraText,
		); err != nil {
			continue
		}
		if sid.Valid {
			v := sid.Int64
			e.SourceID = &v
		}
		e.Timestamp = e.Timestamp.UTC()
		e.Extra = map[string]interface{}{}
		if extraText != "" {
			_ = json.Unmarshal([]byte(extraText), &e.Extra)
		}
		logs = append(logs, e)
	}

	// 3. Graylog-style Histogram (adaptive bucket size)
	type histBucket struct {
		Timestamp string `json:"timestamp"`
		Total     int64  `json:"total"`
		Flagged   int64  `json:"flagged"`
	}
	bucketExpr := `to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:00:00"Z"')`
	if hasWindow {
		diff := endTime.Sub(startTime)
		switch {
		case diff <= 2*time.Hour:
			bucketExpr = `to_char(date_trunc('minute', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:MI:00"Z"')`
		case diff <= 24*time.Hour:
			bucketExpr = `to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC') + (floor(extract(minute FROM timestamp AT TIME ZONE 'UTC') / 15) * interval '15 minutes'), 'YYYY-MM-DD"T"HH24:MI:00"Z"')`
		case diff <= 7*24*time.Hour:
			bucketExpr = `to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:00:00"Z"')`
		default:
			bucketExpr = `to_char(date_trunc('day', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"00:00:00"Z"')`
		}
	}

	histogram := []histBucket{}
	hRows, err := db.DB.Query(`
		SELECT `+bucketExpr+` AS bucket,
		       COUNT(*) AS total,
		       SUM(CASE WHEN action IN ('deny','drop','reject','blocked') OR severity IN ('emerg','alert','crit','error','warning') THEN 1 ELSE 0 END) AS flagged
		FROM router_logs
		WHERE `+whereSQL+`
		GROUP BY bucket
		ORDER BY bucket ASC`, args...)
	if err == nil {
		for hRows.Next() {
			var b histBucket
			if hRows.Scan(&b.Timestamp, &b.Total, &b.Flagged) == nil {
				histogram = append(histogram, b)
			}
		}
		hRows.Close()
	}

	// 4. Quick Audit Facets (Top Source IPs & Actions)
	type facetItem struct {
		Key   string `json:"key"`
		Count int64  `json:"count"`
	}
	topSrcIPs := []facetItem{}
	if fRows, ferr := db.DB.Query(`
		SELECT src_ip, COUNT(*) AS cnt
		FROM router_logs
		WHERE `+whereSQL+` AND src_ip <> ''
		GROUP BY src_ip
		ORDER BY cnt DESC
		LIMIT 8`, args...); ferr == nil {
		for fRows.Next() {
			var f facetItem
			if fRows.Scan(&f.Key, &f.Count) == nil {
				topSrcIPs = append(topSrcIPs, f)
			}
		}
		fRows.Close()
	}

	topActions := []facetItem{}
	if aRows, aerr := db.DB.Query(`
		SELECT action, COUNT(*) AS cnt
		FROM router_logs
		WHERE `+whereSQL+` AND action <> ''
		GROUP BY action
		ORDER BY cnt DESC
		LIMIT 8`, args...); aerr == nil {
		for aRows.Next() {
			var f facetItem
			if aRows.Scan(&f.Key, &f.Count) == nil {
				topActions = append(topActions, f)
			}
		}
		aRows.Close()
	}

	resp := gin.H{
		"logs":      logs,
		"total":     total,
		"page":      page,
		"limit":     limit,
		"histogram": histogram,
		"facets": gin.H{
			"top_src_ips": topSrcIPs,
			"top_actions": topActions,
		},
	}
	if hasWindow {
		resp["window_start"] = startTime.Format(time.RFC3339)
		resp["window_end"] = endTime.Format(time.RFC3339)
	}
	c.JSON(http.StatusOK, resp)
}

// GET /api/logs/export  (downloads filtered audit report as CSV)
func ExportRouterLogsCSV(c *gin.Context) {
	whereSQL, args, _, _, _, err := buildLogFilterQuery(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rows, err := db.DB.Query(`
		SELECT timestamp, severity, vendor, source_name, source_ip, category, action,
		       src_ip, src_port, dst_ip, dst_port, net_proto, mac_address, username, hostname, app_name, message
		FROM router_logs
		WHERE `+whereSQL+`
		ORDER BY timestamp DESC, id DESC
		LIMIT 10000`, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed exporting logs"})
		return
	}
	defer rows.Close()

	filename := fmt.Sprintf("opennetwork-router-logs-%s.csv", time.Now().UTC().Format("20060102-150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))

	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{
		"timestamp_utc", "severity", "vendor", "source_name", "source_ip",
		"category", "action", "src_ip", "src_port", "dst_ip", "dst_port",
		"protocol", "mac_address", "username", "hostname", "app_name", "message",
	})

	for rows.Next() {
		var ts time.Time
		var sev, vendor, sname, sip, cat, act, srcIP, dstIP, proto, mac, user, host, app, msg string
		var srcPort, dstPort int
		if err := rows.Scan(&ts, &sev, &vendor, &sname, &sip, &cat, &act, &srcIP, &srcPort, &dstIP, &dstPort, &proto, &mac, &user, &host, &app, &msg); err != nil {
			continue
		}
		_ = w.Write([]string{
			ts.UTC().Format(time.RFC3339), sev, vendor, sname, sip, cat, act,
			srcIP, strconv.Itoa(srcPort), dstIP, strconv.Itoa(dstPort),
			proto, mac, user, host, app, msg,
		})
	}
	w.Flush()
}

// GET /api/logs/stream?token=...  (Server-Sent Events live tail backed by Redis Pub/Sub)
func StreamRouterLogs(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}
	if !validateSessionToken(token) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized stream"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Streaming unsupported"})
		return
	}

	ctx := c.Request.Context()
	pubsub := db.SubscribeLiveLogs(ctx)
	if pubsub == nil {
		fmt.Fprintf(c.Writer, "event: status\ndata: {\"connected\":false,\"reason\":\"redis_unavailable\"}\n\n")
		flusher.Flush()
		return
	}
	defer pubsub.Close()

	fmt.Fprintf(c.Writer, "event: status\ndata: {\"connected\":true}\n\n")
	flusher.Flush()

	ch := pubsub.Channel()
	pingTicker := time.NewTicker(20 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pingTicker.C:
			fmt.Fprintf(c.Writer, ": keepalive\n\n")
			flusher.Flush()
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(c.Writer, "event: log\ndata: %s\n\n", msg.Payload)
			flusher.Flush()
		}
	}
}

func validateSessionToken(token string) bool {
	if token == "" {
		return false
	}
	if _, ok := db.GetCachedSession(token); ok {
		return true
	}
	var userID int
	var role, username string
	err := db.DB.QueryRow(`
		SELECT s.user_id, u.role, u.username FROM sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.token = ? AND s.expires_at > NOW()`, token).Scan(&userID, &role, &username)
	if err != nil {
		return false
	}
	db.CacheSession(token, db.CachedSession{
		UserID:   userID,
		Username: username,
		Role:     role,
	}, 2*time.Minute)
	return true
}
