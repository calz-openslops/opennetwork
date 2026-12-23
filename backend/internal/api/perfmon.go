package api

import (
	"database/sql"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/perfmon"

	"github.com/gin-gonic/gin"
)

// ==============================================================================
// TOOL 3: PING PERFORMANCE MONITOR (DNS / URL / SERVER LATENCY ANALYTICS)
// ==============================================================================

type perfTargetResponse struct {
	ID                  int64    `json:"id"`
	Name                string   `json:"name"`
	Target              string   `json:"target"`
	ProbeType           string   `json:"probe_type"` // icmp | http
	Color               string   `json:"color"`
	IntervalSec         int      `json:"interval_sec"`
	PacketCount         int      `json:"packet_count"`
	TimeoutSec          int      `json:"timeout_sec"`
	Notify              bool     `json:"notify"`
	AlertOnDown         bool     `json:"alert_on_down"`
	LatencyThresholdMs  float64  `json:"latency_threshold_ms"`
	LossThresholdPct    float64  `json:"loss_threshold_pct"`
	JitterThresholdMs   float64  `json:"jitter_threshold_ms"`
	ConsecutiveBreaches int      `json:"consecutive_breaches"`
	AlertCap            int      `json:"alert_cap"`
	ActiveAlert         string   `json:"active_alert"` // "" | down | packet_loss | high_latency | high_jitter
	Enabled             bool     `json:"enabled"`
	Status              string   `json:"status"` // up | degraded | down | paused | unknown
	LastMinMs           *float64 `json:"last_min_ms"`
	LastAvgMs           *float64 `json:"last_avg_ms"`
	LastMaxMs           *float64 `json:"last_max_ms"`
	LastJitterMs        *float64 `json:"last_jitter_ms"`
	LastPacketLoss      *float64 `json:"last_packet_loss"`
	LastStatusCode      int      `json:"last_status_code"`
	LastMessage         string   `json:"last_message"`
	LastCheck           string   `json:"last_check"`
	Avg24hMs            *float64 `json:"avg_24h_ms"`
	Avg7dMs             *float64 `json:"avg_7d_ms"`
	Baseline30dMs       *float64 `json:"baseline_30d_ms"`
	Loss24hPct          *float64 `json:"loss_24h_pct"`
	Verdict             string   `json:"verdict"` // fast | normal | slow | degraded | offline | nodata
}

type perfTargetRequest struct {
	ID                  int64   `json:"id"`
	Name                string  `json:"name"`
	Target              string  `json:"target"`
	ProbeType           string  `json:"probe_type"`
	Color               string  `json:"color"`
	IntervalSec         int     `json:"interval_sec"`
	PacketCount         int     `json:"packet_count"`
	TimeoutSec          int     `json:"timeout_sec"`
	Notify              bool    `json:"notify"`
	AlertOnDown         bool    `json:"alert_on_down"`
	LatencyThresholdMs  float64 `json:"latency_threshold_ms"`
	LossThresholdPct    float64 `json:"loss_threshold_pct"`
	JitterThresholdMs   float64 `json:"jitter_threshold_ms"`
	ConsecutiveBreaches int     `json:"consecutive_breaches"`
	AlertCap            *int    `json:"alert_cap"`
	Enabled             bool    `json:"enabled"`
}

type perfEventResponse struct {
	ID         int64    `json:"id"`
	TargetID   int64    `json:"target_id"`
	TargetName string   `json:"target_name,omitempty"`
	TargetHost string   `json:"target_host,omitempty"`
	Severity   string   `json:"severity"`
	AvgMs      *float64 `json:"avg_ms"`
	JitterMs   *float64 `json:"jitter_ms"`
	PacketLoss float64  `json:"packet_loss"`
	Message    string   `json:"message"`
	Timestamp  string   `json:"timestamp"`
}

type perfPoint struct {
	Timestamp  string   `json:"timestamp"`
	MinMs      *float64 `json:"min_ms"`
	AvgMs      *float64 `json:"avg_ms"`
	MaxMs      *float64 `json:"max_ms"`
	JitterMs   *float64 `json:"jitter_ms"`
	PacketLoss float64  `json:"packet_loss"`
}

type perfWindowSummary struct {
	SamplesCount  int      `json:"samples_count"`
	MinMs         *float64 `json:"min_ms"`
	AvgMs         *float64 `json:"avg_ms"`
	MaxMs         *float64 `json:"max_ms"`
	P95Ms         *float64 `json:"p95_ms"`
	AvgJitterMs   *float64 `json:"avg_jitter_ms"`
	AvgLossPct    float64  `json:"avg_loss_pct"`
	BaselineAvgMs *float64 `json:"baseline_avg_ms"`
	DeltaMs       *float64 `json:"delta_ms"`
	Verdict       string   `json:"verdict"`
}

func roundPerf(v float64) float64 {
	return math.Round(v*100) / 100
}

func floatPtrVal(v float64) *float64 {
	r := roundPerf(v)
	return &r
}

func computePerfVerdict(windowAvg, baselineAvg *float64, lossPct float64, sampleCount int) string {
	if sampleCount == 0 {
		return "nodata"
	}
	if windowAvg == nil {
		if lossPct >= 100 {
			return "offline"
		}
		return "nodata"
	}
	if lossPct >= 5.0 {
		return "degraded"
	}
	if baselineAvg != nil && *baselineAvg > 0 {
		delta := *windowAvg - *baselineAvg
		ratio := delta / *baselineAvg
		if (delta >= 10.0 && ratio >= 0.35) || delta >= 40.0 {
			return "slow"
		}
		if delta <= -3.0 && ratio <= -0.15 {
			return "fast"
		}
	}
	if lossPct > 1.0 {
		return "degraded"
	}
	return "normal"
}

func perfAvgSince(targetID int64, d time.Duration) (*float64, *float64, int) {
	var avg sql.NullFloat64
	var loss sql.NullFloat64
	var cnt int
	_ = db.DB.QueryRow(`
		SELECT AVG(avg_ms), AVG(packet_loss), COUNT(*)
		FROM perf_samples
		WHERE target_id = ? AND timestamp >= ?`,
		targetID, sinceUTC(d),
	).Scan(&avg, &loss, &cnt)
	var avgP, lossP *float64
	if avg.Valid {
		avgP = floatPtrVal(avg.Float64)
	}
	if loss.Valid {
		lossP = floatPtrVal(loss.Float64)
	}
	return avgP, lossP, cnt
}

func normalizePerfColor(c string) string {
	c = strings.TrimSpace(c)
	if hexColorPattern.MatchString(c) {
		return strings.ToLower(c)
	}
	return "#38bdf8"
}

func resolvePerfWindow(c *gin.Context) (time.Time, time.Time, bool, error) {
	durationStr := c.DefaultQuery("duration", "24h")
	if durationStr == "custom" {
		startStr := c.Query("start")
		endStr := c.Query("end")

		startTime, errStart := time.Parse(time.RFC3339, startStr)
		if errStart != nil {
			startTime, errStart = time.ParseInLocation("2006-01-02T15:04", startStr, time.UTC)
		}
		endTime, errEnd := time.Parse(time.RFC3339, endStr)
		if errEnd != nil {
			endTime, errEnd = time.ParseInLocation("2006-01-02T15:04", endStr, time.UTC)
		}
		if errStart != nil || errEnd != nil || !endTime.After(startTime) {
			return time.Time{}, time.Time{}, true, sql.ErrNoRows
		}
		return startTime.UTC(), endTime.UTC(), true, nil
	}

	d, ok := parseFlexibleDuration(durationStr)
	if !ok {
		d = 24 * time.Hour
	}
	endTime := time.Now().UTC()
	return endTime.Add(-d), endTime, false, nil
}

func queryPerfSeries(targetID int64, startTime, endTime time.Time) ([]perfPoint, int, error) {
	timeDiff := endTime.Sub(startTime)

	var bucketSec int
	var query string
	switch {
	case timeDiff > 7*24*time.Hour:
		bucketSec = 3600
		query = `
			SELECT to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:00:00"Z"') AS bucket,
			       MIN(min_ms), AVG(avg_ms), MAX(max_ms), AVG(jitter_ms), AVG(packet_loss)
			FROM perf_samples
			WHERE target_id = ? AND timestamp >= ? AND timestamp <= ?
			GROUP BY bucket ORDER BY bucket ASC`
	case timeDiff > 24*time.Hour:
		bucketSec = 900
		query = `
			SELECT to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC') + (floor(extract(minute FROM timestamp AT TIME ZONE 'UTC') / 15) * interval '15 minutes'), 'YYYY-MM-DD"T"HH24:MI:00"Z"') AS bucket,
			       MIN(min_ms), AVG(avg_ms), MAX(max_ms), AVG(jitter_ms), AVG(packet_loss)
			FROM perf_samples
			WHERE target_id = ? AND timestamp >= ? AND timestamp <= ?
			GROUP BY bucket ORDER BY bucket ASC`
	case timeDiff > 6*time.Hour:
		bucketSec = 300
		query = `
			SELECT to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC') + (floor(extract(minute FROM timestamp AT TIME ZONE 'UTC') / 5) * interval '5 minutes'), 'YYYY-MM-DD"T"HH24:MI:00"Z"') AS bucket,
			       MIN(min_ms), AVG(avg_ms), MAX(max_ms), AVG(jitter_ms), AVG(packet_loss)
			FROM perf_samples
			WHERE target_id = ? AND timestamp >= ? AND timestamp <= ?
			GROUP BY bucket ORDER BY bucket ASC`
	default:
		bucketSec = 0
		query = `
			SELECT timestamp, min_ms, avg_ms, max_ms, jitter_ms, packet_loss
			FROM perf_samples
			WHERE target_id = ? AND timestamp >= ? AND timestamp <= ?
			ORDER BY timestamp ASC`
	}

	rows, err := db.DB.Query(query, targetID, startTime, endTime)
	if err != nil {
		return nil, bucketSec, err
	}
	defer rows.Close()

	points := []perfPoint{}
	for rows.Next() {
		var p perfPoint
		var rawTS interface{}
		var minN, avgN, maxN, jitN, lossN sql.NullFloat64
		if err := rows.Scan(&rawTS, &minN, &avgN, &maxN, &jitN, &lossN); err != nil {
			continue
		}
		p.Timestamp = toISO(rawTS)
		if minN.Valid {
			p.MinMs = floatPtrVal(minN.Float64)
		}
		if avgN.Valid {
			p.AvgMs = floatPtrVal(avgN.Float64)
		}
		if maxN.Valid {
			p.MaxMs = floatPtrVal(maxN.Float64)
		}
		if jitN.Valid {
			p.JitterMs = floatPtrVal(jitN.Float64)
		}
		if lossN.Valid {
			p.PacketLoss = roundPerf(lossN.Float64)
		}
		points = append(points, p)
	}
	return points, bucketSec, nil
}

func computeWindowSummary(targetID int64, startTime, endTime time.Time) perfWindowSummary {
	var summary perfWindowSummary
	var minN, avgN, maxN, jitN, lossN sql.NullFloat64
	_ = db.DB.QueryRow(`
		SELECT COUNT(*), MIN(min_ms), AVG(avg_ms), MAX(max_ms), AVG(jitter_ms), AVG(packet_loss)
		FROM perf_samples
		WHERE target_id = ? AND timestamp >= ? AND timestamp <= ?`,
		targetID, startTime, endTime,
	).Scan(&summary.SamplesCount, &minN, &avgN, &maxN, &jitN, &lossN)

	if minN.Valid {
		summary.MinMs = floatPtrVal(minN.Float64)
	}
	if avgN.Valid {
		summary.AvgMs = floatPtrVal(avgN.Float64)
	}
	if maxN.Valid {
		summary.MaxMs = floatPtrVal(maxN.Float64)
	}
	if jitN.Valid {
		summary.AvgJitterMs = floatPtrVal(jitN.Float64)
	}
	if lossN.Valid {
		summary.AvgLossPct = roundPerf(lossN.Float64)
	}

	// Compute P95 latency over valid avg_ms samples in the window
	rows, err := db.DB.Query(`
		SELECT avg_ms FROM perf_samples
		WHERE target_id = ? AND timestamp >= ? AND timestamp <= ? AND avg_ms IS NOT NULL`,
		targetID, startTime, endTime)
	if err == nil {
		var vals []float64
		for rows.Next() {
			var v float64
			if rows.Scan(&v) == nil {
				vals = append(vals, v)
			}
		}
		rows.Close()
		if len(vals) > 0 {
			sort.Float64s(vals)
			idx := int(math.Ceil(0.95*float64(len(vals)))) - 1
			if idx < 0 {
				idx = 0
			}
			if idx >= len(vals) {
				idx = len(vals) - 1
			}
			summary.P95Ms = floatPtrVal(vals[idx])
		}
	}

	baseline, _, _ := perfAvgSince(targetID, 30*24*time.Hour)
	summary.BaselineAvgMs = baseline
	if summary.AvgMs != nil && baseline != nil {
		summary.DeltaMs = floatPtrVal(*summary.AvgMs - *baseline)
	}
	summary.Verdict = computePerfVerdict(summary.AvgMs, baseline, summary.AvgLossPct, summary.SamplesCount)
	return summary
}

// GET /api/perfmon/targets
func GetPerfTargets(c *gin.Context) {
	rows, err := db.DB.Query(`
		SELECT id, name, target, probe_type, COALESCE(color, '#38bdf8'),
		       interval_sec, packet_count, timeout_sec,
		       notify, alert_on_down, latency_threshold_ms, loss_threshold_pct, jitter_threshold_ms, consecutive_breaches, alert_cap,
		       enabled
		FROM perf_targets
		ORDER BY LOWER(name) ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load performance targets"})
		return
	}

	list := []perfTargetResponse{}
	for rows.Next() {
		var t perfTargetResponse
		var notifyInt, alertDownInt, enabledInt int
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Target, &t.ProbeType, &t.Color,
			&t.IntervalSec, &t.PacketCount, &t.TimeoutSec,
			&notifyInt, &alertDownInt, &t.LatencyThresholdMs, &t.LossThresholdPct, &t.JitterThresholdMs, &t.ConsecutiveBreaches, &t.AlertCap,
			&enabledInt,
		); err != nil {
			continue
		}
		t.ProbeType = perfmon.NormalizeProbeType(t.ProbeType)
		t.Color = normalizePerfColor(t.Color)
		t.Notify = notifyInt == 1
		t.AlertOnDown = alertDownInt == 1
		t.Enabled = enabledInt == 1
		list = append(list, t)
	}
	rows.Close()

	for i := range list {
		t := &list[i]
		t.Status = "unknown"
		var minN, avgN, maxN, jitN, lossN sql.NullFloat64
		var statusCode, successInt int
		var msg string
		var rawTS interface{}
		err := db.DB.QueryRow(`
			SELECT min_ms, avg_ms, max_ms, jitter_ms, packet_loss, status_code, success, COALESCE(message, ''), timestamp
			FROM perf_samples WHERE target_id = ?
			ORDER BY timestamp DESC, id DESC LIMIT 1`, t.ID).Scan(
			&minN, &avgN, &maxN, &jitN, &lossN, &statusCode, &successInt, &msg, &rawTS,
		)
		if err == nil {
			if minN.Valid {
				t.LastMinMs = floatPtrVal(minN.Float64)
			}
			if avgN.Valid {
				t.LastAvgMs = floatPtrVal(avgN.Float64)
			}
			if maxN.Valid {
				t.LastMaxMs = floatPtrVal(maxN.Float64)
			}
			if jitN.Valid {
				t.LastJitterMs = floatPtrVal(jitN.Float64)
			}
			if lossN.Valid {
				t.LastPacketLoss = floatPtrVal(lossN.Float64)
			}
			t.LastStatusCode = statusCode
			t.LastMessage = msg
			t.LastCheck = toISO(rawTS)

			if successInt == 0 {
				t.Status = "down"
			} else if lossN.Valid && lossN.Float64 > 0 {
				t.Status = "degraded"
			} else {
				t.Status = "up"
			}
		}
		if !t.Enabled {
			t.Status = "paused"
		}

		// Latest unresolved alert event
		var lastSev string
		if db.DB.QueryRow(`SELECT severity FROM perf_events WHERE target_id = ? ORDER BY timestamp DESC, id DESC LIMIT 1`, t.ID).Scan(&lastSev) == nil {
			if lastSev != "" && lastSev != perfmon.SeverityRecovered {
				t.ActiveAlert = lastSev
			}
		}

		avg24, loss24, cnt24 := perfAvgSince(t.ID, 24*time.Hour)
		avg7d, _, _ := perfAvgSince(t.ID, 7*24*time.Hour)
		base30, _, _ := perfAvgSince(t.ID, 30*24*time.Hour)
		t.Avg24hMs = avg24
		t.Loss24hPct = loss24
		t.Avg7dMs = avg7d
		t.Baseline30dMs = base30

		l24 := 0.0
		if loss24 != nil {
			l24 = *loss24
		}
		t.Verdict = computePerfVerdict(avg24, base30, l24, cnt24)
	}

	c.JSON(http.StatusOK, list)
}

// POST /api/perfmon/targets  (create or update)
func SavePerfTarget(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	var req perfTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Friendly name is required"})
		return
	}
	req.ProbeType = perfmon.NormalizeProbeType(req.ProbeType)
	cleanTarget, err := perfmon.NormalizeTarget(req.ProbeType, req.Target)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Target = cleanTarget
	req.Color = normalizePerfColor(req.Color)

	if req.IntervalSec == 0 {
		req.IntervalSec = 60
	}
	if req.PacketCount == 0 {
		req.PacketCount = 4
	}
	if req.TimeoutSec == 0 {
		if req.ProbeType == perfmon.ProbeTypeHTTP {
			req.TimeoutSec = 5
		} else {
			req.TimeoutSec = 2
		}
	}
	if req.ConsecutiveBreaches == 0 {
		req.ConsecutiveBreaches = 2
	}
	req.IntervalSec = clamp(req.IntervalSec, 15, 86400)
	req.PacketCount = clamp(req.PacketCount, 1, 10)
	req.TimeoutSec = clamp(req.TimeoutSec, 1, 15)
	req.ConsecutiveBreaches = clamp(req.ConsecutiveBreaches, 1, 10)
	if req.LatencyThresholdMs < 0 {
		req.LatencyThresholdMs = 0
	}
	if req.LossThresholdPct < 0 {
		req.LossThresholdPct = 0
	}
	if req.LossThresholdPct > 100 {
		req.LossThresholdPct = 100
	}
	if req.JitterThresholdMs < 0 {
		req.JitterThresholdMs = 0
	}
	alertCap := 1
	if req.AlertCap != nil {
		alertCap = clamp(*req.AlertCap, 0, 100)
	}

	id := req.ID
	if id > 0 {
		res, err := db.DB.Exec(`
			UPDATE perf_targets
			SET name=?, target=?, probe_type=?, color=?, interval_sec=?, packet_count=?, timeout_sec=?,
			    notify=?, alert_on_down=?, latency_threshold_ms=?, loss_threshold_pct=?, jitter_threshold_ms=?, consecutive_breaches=?, alert_cap=?,
			    enabled=?
			WHERE id=?`,
			req.Name, req.Target, req.ProbeType, req.Color,
			req.IntervalSec, req.PacketCount, req.TimeoutSec,
			boolInt(req.Notify), boolInt(req.AlertOnDown), req.LatencyThresholdMs, req.LossThresholdPct, req.JitterThresholdMs, req.ConsecutiveBreaches, alertCap,
			boolInt(req.Enabled), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update target"})
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Target not found"})
			return
		}
	} else {
		err := db.DB.QueryRow(`
			INSERT INTO perf_targets (
				name, target, probe_type, color, interval_sec, packet_count, timeout_sec,
				notify, alert_on_down, latency_threshold_ms, loss_threshold_pct, jitter_threshold_ms, consecutive_breaches, alert_cap,
				enabled
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id`,
			req.Name, req.Target, req.ProbeType, req.Color,
			req.IntervalSec, req.PacketCount, req.TimeoutSec,
			boolInt(req.Notify), boolInt(req.AlertOnDown), req.LatencyThresholdMs, req.LossThresholdPct, req.JitterThresholdMs, req.ConsecutiveBreaches, alertCap,
			boolInt(req.Enabled)).Scan(&id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create target"})
			return
		}
	}

	perfmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Performance target saved", "id": id})
}

// POST /api/perfmon/targets/:id/toggle
func TogglePerfTarget(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target id"})
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	if _, err := db.DB.Exec(`UPDATE perf_targets SET enabled = ? WHERE id = ?`, boolInt(req.Enabled), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update target"})
		return
	}
	perfmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Target updated"})
}

// DELETE /api/perfmon/targets/:id
func DeletePerfTarget(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target id"})
		return
	}
	_, _ = db.DB.Exec(`DELETE FROM perf_samples WHERE target_id = ?`, id)
	_, _ = db.DB.Exec(`DELETE FROM perf_events WHERE target_id = ?`, id)
	if _, err := db.DB.Exec(`DELETE FROM perf_targets WHERE id = ?`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete target"})
		return
	}
	perfmon.Trigger(id)
	c.JSON(http.StatusOK, gin.H{"message": "Target deleted"})
}

// POST /api/perfmon/test  {probe_type, target, packet_count, timeout_sec}
func TestPerfProbe(c *gin.Context) {
	var req struct {
		ProbeType   string `json:"probe_type"`
		Target      string `json:"target"`
		PacketCount int    `json:"packet_count"`
		TimeoutSec  int    `json:"timeout_sec"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "Invalid payload"})
		return
	}
	pType := perfmon.NormalizeProbeType(req.ProbeType)
	cleanTarget, err := perfmon.NormalizeTarget(pType, req.Target)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}
	count := clamp(req.PacketCount, 1, 5)
	if req.PacketCount == 0 {
		count = 3
	}
	timeout := clamp(req.TimeoutSec, 1, 10)
	if req.TimeoutSec == 0 {
		timeout = 2
	}

	res := perfmon.Probe(pType, cleanTarget, count, timeout)
	c.JSON(http.StatusOK, gin.H{
		"ok":          res.Success,
		"target":      cleanTarget,
		"min_ms":      res.MinMs,
		"avg_ms":      res.AvgMs,
		"max_ms":      res.MaxMs,
		"jitter_ms":   res.JitterMs,
		"packet_loss": res.PacketLoss,
		"status_code": res.StatusCode,
		"message":     res.Message,
	})
}

// GET /api/perfmon/targets/:id/metrics?duration=24h|7d|30d|custom&start=...&end=...&live=1
func GetPerfMetrics(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target id"})
		return
	}

	isLive := c.Query("live") == "1"
	startTime, endTime, isCustom, err := resolvePerfWindow(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid custom date-time parameters"})
		return
	}

	if isLive && !isCustom {
		_ = perfmon.ProbeNow(id)
		// Re-anchor windowEnd after live probe so the new point lands inside the window
		d := endTime.Sub(startTime)
		endTime = time.Now().UTC()
		startTime = endTime.Add(-d)
	}

	points, bucketSec, err := queryPerfSeries(id, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load performance metrics"})
		return
	}
	summary := computeWindowSummary(id, startTime, endTime)

	c.Header("X-Window-Start", startTime.Format(time.RFC3339))
	c.Header("X-Window-End", endTime.Format(time.RFC3339))
	c.Header("X-Bucket-Seconds", strconv.Itoa(bucketSec))

	c.JSON(http.StatusOK, gin.H{
		"window_start": startTime.Format(time.RFC3339),
		"window_end":   endTime.Format(time.RFC3339),
		"bucket_sec":   bucketSec,
		"summary":      summary,
		"points":       points,
		"events":       loadPerfEvents(id, 30),
	})
}

func loadPerfEvents(targetID int64, limit int) []perfEventResponse {
	events := []perfEventResponse{}
	var rows *sql.Rows
	var err error
	if targetID > 0 {
		rows, err = db.DB.Query(`
			SELECT e.id, e.target_id, COALESCE(t.name, ''), COALESCE(t.target, ''),
			       e.severity, e.avg_ms, e.jitter_ms, e.packet_loss, COALESCE(e.message, ''), e.timestamp
			FROM perf_events e
			LEFT JOIN perf_targets t ON t.id = e.target_id
			WHERE e.target_id = ?
			ORDER BY e.timestamp DESC, e.id DESC LIMIT ?`, targetID, limit)
	} else {
		rows, err = db.DB.Query(`
			SELECT e.id, e.target_id, COALESCE(t.name, ''), COALESCE(t.target, ''),
			       e.severity, e.avg_ms, e.jitter_ms, e.packet_loss, COALESCE(e.message, ''), e.timestamp
			FROM perf_events e
			LEFT JOIN perf_targets t ON t.id = e.target_id
			ORDER BY e.timestamp DESC, e.id DESC LIMIT ?`, limit)
	}
	if err != nil {
		return events
	}
	defer rows.Close()

	for rows.Next() {
		var e perfEventResponse
		var avgN, jitN sql.NullFloat64
		var rawTS interface{}
		if err := rows.Scan(&e.ID, &e.TargetID, &e.TargetName, &e.TargetHost, &e.Severity, &avgN, &jitN, &e.PacketLoss, &e.Message, &rawTS); err != nil {
			continue
		}
		if avgN.Valid {
			e.AvgMs = floatPtrVal(avgN.Float64)
		}
		if jitN.Valid {
			e.JitterMs = floatPtrVal(jitN.Float64)
		}
		e.Timestamp = toISO(rawTS)
		events = append(events, e)
	}
	return events
}

// GET /api/perfmon/events
func GetPerfEvents(c *gin.Context) {
	c.JSON(http.StatusOK, loadPerfEvents(0, 50))
}

// GET /api/perfmon/compare?duration=7d&ids=1,2,3
func ComparePerfTargets(c *gin.Context) {
	startTime, endTime, _, err := resolvePerfWindow(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid custom date-time parameters"})
		return
	}

	filterIDs := map[int64]bool{}
	if rawIDs := strings.TrimSpace(c.Query("ids")); rawIDs != "" {
		for _, part := range strings.Split(rawIDs, ",") {
			if id, perr := strconv.ParseInt(strings.TrimSpace(part), 10, 64); perr == nil && id > 0 {
				filterIDs[id] = true
			}
		}
	}

	rows, err := db.DB.Query(`
		SELECT id, name, target, probe_type, COALESCE(color, '#38bdf8'), enabled
		FROM perf_targets
		ORDER BY LOWER(name) ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load targets"})
		return
	}

	type compareSeries struct {
		ID        int64             `json:"id"`
		Name      string            `json:"name"`
		Target    string            `json:"target"`
		ProbeType string            `json:"probe_type"`
		Color     string            `json:"color"`
		Enabled   bool              `json:"enabled"`
		Summary   perfWindowSummary `json:"summary"`
		Points    []perfPoint       `json:"points"`
	}

	var list []compareSeries
	for rows.Next() {
		var s compareSeries
		var enabledInt int
		if err := rows.Scan(&s.ID, &s.Name, &s.Target, &s.ProbeType, &s.Color, &enabledInt); err != nil {
			continue
		}
		s.Enabled = enabledInt == 1
		if len(filterIDs) > 0 && !filterIDs[s.ID] {
			continue
		}
		if len(filterIDs) == 0 && !s.Enabled {
			continue
		}
		s.Color = normalizePerfColor(s.Color)
		s.ProbeType = perfmon.NormalizeProbeType(s.ProbeType)
		list = append(list, s)
	}
	rows.Close()

	bucketSec := 0
	for i := range list {
		pts, bSec, err := queryPerfSeries(list[i].ID, startTime, endTime)
		if err == nil {
			list[i].Points = pts
			bucketSec = bSec
		} else {
			list[i].Points = []perfPoint{}
		}
		list[i].Summary = computeWindowSummary(list[i].ID, startTime, endTime)
	}
	if list == nil {
		list = []compareSeries{}
	}

	c.JSON(http.StatusOK, gin.H{
		"window_start": startTime.Format(time.RFC3339),
		"window_end":   endTime.Format(time.RFC3339),
		"bucket_sec":   bucketSec,
		"series":       list,
	})
}
