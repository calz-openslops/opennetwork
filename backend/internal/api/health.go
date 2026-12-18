package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/snmpclient"
	"opennetwork/internal/snmptemplate"

	"github.com/gin-gonic/gin"
)

// ==============================================================================
// TOOL 1 PHASE 2: DEVICE TEMPLATES & SYSTEM HEALTH HANDLERS
// ==============================================================================

// GET /api/templates
func GetDeviceTemplates(c *gin.Context) {
	c.JSON(http.StatusOK, snmptemplate.Catalog)
}

type hostHealthSummary struct {
	HostID           int64    `json:"host_id"`
	HostName         string   `json:"host_name"`
	IP               string   `json:"ip"`
	SNMPVersion      string   `json:"snmp_version"`
	DeviceTemplate   string   `json:"device_template"`
	DetectedTemplate string   `json:"detected_template"`
	Enabled          bool     `json:"enabled"`
	CPUPercent       *float64 `json:"cpu_percent"`
	RAMPercent       *float64 `json:"ram_percent"`
	RAMUsedMB        *float64 `json:"ram_used_mb"`
	RAMTotalMB       *float64 `json:"ram_total_mb"`
	TempCelsius      *float64 `json:"temp_celsius"`
	PortsUp          *int     `json:"ports_up"`
	PortsTotal       *int     `json:"ports_total"`
	UptimeSeconds    *int64   `json:"uptime_seconds"`
	Model            string   `json:"model"`
	Timestamp        string   `json:"timestamp"`
}

// GET /api/hosts/health  (latest health snapshot per enabled host)
func GetHostsHealth(c *gin.Context) {
	rows, err := db.DB.Query(`
		SELECT h.id, h.name, h.ip, h.snmp_version, h.device_template, h.enabled,
		       m.detected_template, m.cpu_percent, m.ram_percent, m.ram_used_mb, m.ram_total_mb,
		       m.temp_celsius, m.ports_up, m.ports_total, m.uptime_seconds, m.model, m.timestamp
		FROM hosts h
		LEFT JOIN host_health_metrics m ON m.id = (
			SELECT id FROM host_health_metrics
			WHERE host_id = h.id
			ORDER BY timestamp DESC, id DESC
			LIMIT 1
		)
		WHERE h.enabled = 1
		ORDER BY h.name COLLATE NOCASE`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch host health"})
		return
	}
	defer rows.Close()

	var list []hostHealthSummary
	for rows.Next() {
		var s hostHealthSummary
		var enabledInt int
		var detected, model sql.NullString
		var cpu, ram, ramUsed, ramTotal, temp sql.NullFloat64
		var portsUp, portsTotal, uptime sql.NullInt64
		var rawTS interface{}

		if err := rows.Scan(
			&s.HostID, &s.HostName, &s.IP, &s.SNMPVersion, &s.DeviceTemplate, &enabledInt,
			&detected, &cpu, &ram, &ramUsed, &ramTotal,
			&temp, &portsUp, &portsTotal, &uptime, &model, &rawTS,
		); err != nil {
			continue
		}
		s.Enabled = enabledInt == 1
		if detected.Valid {
			s.DetectedTemplate = detected.String
		}
		if model.Valid {
			s.Model = model.String
		}
		if cpu.Valid {
			v := cpu.Float64
			s.CPUPercent = &v
		}
		if ram.Valid {
			v := ram.Float64
			s.RAMPercent = &v
		}
		if ramUsed.Valid {
			v := ramUsed.Float64
			s.RAMUsedMB = &v
		}
		if ramTotal.Valid {
			v := ramTotal.Float64
			s.RAMTotalMB = &v
		}
		if temp.Valid {
			v := temp.Float64
			s.TempCelsius = &v
		}
		if portsUp.Valid {
			v := int(portsUp.Int64)
			s.PortsUp = &v
		}
		if portsTotal.Valid {
			v := int(portsTotal.Int64)
			s.PortsTotal = &v
		}
		if uptime.Valid {
			v := uptime.Int64
			s.UptimeSeconds = &v
		}
		if rawTS != nil {
			s.Timestamp = formatRawTimestamp(rawTS)
		}
		list = append(list, s)
	}
	if list == nil {
		list = []hostHealthSummary{}
	}
	c.JSON(http.StatusOK, list)
}

// GET /api/hosts/:id/health?duration=1h|6h|24h|7d
func GetHostHealthHistory(c *gin.Context) {
	hostID := c.Param("id")
	durations := map[string]time.Duration{
		"1h":  time.Hour,
		"6h":  6 * time.Hour,
		"24h": 24 * time.Hour,
		"7d":  7 * 24 * time.Hour,
	}
	d, ok := durations[c.DefaultQuery("duration", "1h")]
	if !ok {
		d = time.Hour
	}

	endTime := time.Now().UTC()
	startTime := endTime.Add(-d)
	startSQL := startTime.Format("2006-01-02 15:04:05")
	endSQL := endTime.Format("2006-01-02 15:04:05")

	var rows *sql.Rows
	var err error
	if d > 24*time.Hour {
		rows, err = db.DB.Query(`
			SELECT AVG(cpu_percent), AVG(ram_percent), AVG(temp_celsius),
			       CAST(ROUND(AVG(ports_up)) AS INTEGER), MAX(ports_total),
			       strftime('%Y-%m-%dT%H:', datetime(timestamp)) || printf('%02d', (CAST(strftime('%M', datetime(timestamp)) AS INTEGER) / 15) * 15) || ':00Z' AS bucket
			FROM host_health_metrics
			WHERE host_id = ?
			  AND datetime(timestamp) >= datetime(?)
			  AND datetime(timestamp) <= datetime(?)
			GROUP BY bucket
			ORDER BY bucket ASC`, hostID, startSQL, endSQL)
	} else {
		rows, err = db.DB.Query(`
			SELECT cpu_percent, ram_percent, temp_celsius, ports_up, ports_total, timestamp
			FROM host_health_metrics
			WHERE host_id = ?
			  AND datetime(timestamp) >= datetime(?)
			  AND datetime(timestamp) <= datetime(?)
			ORDER BY datetime(timestamp) ASC`, hostID, startSQL, endSQL)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch host health history"})
		return
	}
	defer rows.Close()

	c.Header("X-Window-Start", startTime.Format(time.RFC3339))
	c.Header("X-Window-End", endTime.Format(time.RFC3339))

	type healthPoint struct {
		CPUPercent  *float64 `json:"cpu_percent"`
		RAMPercent  *float64 `json:"ram_percent"`
		TempCelsius *float64 `json:"temp_celsius"`
		PortsUp     *int     `json:"ports_up"`
		PortsTotal  *int     `json:"ports_total"`
		Timestamp   string   `json:"timestamp"`
	}

	points := []healthPoint{}
	for rows.Next() {
		var p healthPoint
		var cpu, ram, temp sql.NullFloat64
		var pUp, pTot sql.NullInt64
		var rawTS interface{}
		if err := rows.Scan(&cpu, &ram, &temp, &pUp, &pTot, &rawTS); err != nil {
			continue
		}
		if cpu.Valid {
			v := cpu.Float64
			p.CPUPercent = &v
		}
		if ram.Valid {
			v := ram.Float64
			p.RAMPercent = &v
		}
		if temp.Valid {
			v := temp.Float64
			p.TempCelsius = &v
		}
		if pUp.Valid {
			v := int(pUp.Int64)
			p.PortsUp = &v
		}
		if pTot.Valid {
			v := int(pTot.Int64)
			p.PortsTotal = &v
		}
		p.Timestamp = formatRawTimestamp(rawTS)
		points = append(points, p)
	}

	c.JSON(http.StatusOK, points)
}

// POST /api/hosts/:id/poll-health  (triggers an immediate health poll for a host)
func PollHostHealthNow(c *gin.Context) {
	hostID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host ID"})
		return
	}

	var name, tpl string
	var cfg snmpclient.Config
	err = db.DB.QueryRow(`
		SELECT name, ip, community, snmp_version, snmp_port,
		       snmp_v3_security_level, snmp_v3_username,
		       snmp_v3_auth_protocol, snmp_v3_auth_password,
		       snmp_v3_priv_protocol, snmp_v3_priv_password,
		       device_template
		FROM hosts WHERE id = ?`, hostID).Scan(
		&name, &cfg.IP, &cfg.Community, &cfg.Version, &cfg.Port,
		&cfg.V3SecurityLevel, &cfg.V3Username,
		&cfg.V3AuthProtocol, &cfg.V3AuthPassword,
		&cfg.V3PrivProtocol, &cfg.V3PrivPassword,
		&tpl,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Host not found"})
		return
	}

	snap, err := snmptemplate.Collect(cfg, tpl)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("SNMP health poll failed for %s: %v", name, err)})
		return
	}

	SaveHealthSnapshot(hostID, snap)
	c.JSON(http.StatusOK, snap)
}

// SaveHealthSnapshot persists a HealthSnapshot into host_health_metrics.
func SaveHealthSnapshot(hostID int64, snap *snmptemplate.HealthSnapshot) {
	if snap == nil {
		return
	}
	_, _ = db.DB.Exec(`
		INSERT INTO host_health_metrics (
			host_id, detected_template, cpu_percent, ram_percent,
			ram_used_mb, ram_total_mb, temp_celsius,
			ports_up, ports_total, uptime_seconds, model, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		hostID, snap.DetectedTemplate, snap.CPUPercent, snap.RAMPercent,
		snap.RAMUsedMB, snap.RAMTotalMB, snap.TempCelsius,
		snap.PortsUp, snap.PortsTotal, snap.UptimeSeconds, snap.Model, snap.Timestamp,
	)
}

func formatRawTimestamp(raw interface{}) string {
	switch v := raw.(type) {
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	case string:
		return normalizeTimestampString(v)
	case []byte:
		return normalizeTimestampString(string(v))
	default:
		return ""
	}
}

func normalizeTimestampString(s string) string {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999+00:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return s
}
