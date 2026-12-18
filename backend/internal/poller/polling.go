package poller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/snmpclient"
	"opennetwork/internal/snmptemplate"

	"github.com/gosnmp/gosnmp"
)

type cacheKey struct {
	interfaceID int64
	direction   string
}

type cacheSample struct {
	value     uint64
	timestamp time.Time
}

type ruleState struct {
	breachStartTime   time.Time
	recoveryStartTime time.Time
	isAlerting        bool
}

type speedData struct {
	downMbps float64
	upMbps   float64
}

var (
	cacheMu      sync.Mutex
	pollerCache  = make(map[cacheKey]cacheSample)
	lastLivePoll = make(map[int64]time.Time)
	alertTracker = make(map[int]*ruleState)
)

// Live cache that holds current Mbps of every port for alert evaluations
var liveSpeedCache sync.Map

type MonitoredTarget struct {
	HostID        int64
	HostName      string
	SNMP          snmpclient.Config
	InterfaceID   int64
	IndexNum      string
	InterfaceName string
}

type HostGroup struct {
	HostID         int64
	HostName       string
	SNMP           snmpclient.Config
	DeviceTemplate string
	Ports          []MonitoredTarget
}

func Start(interval time.Duration) {
	log.Printf("Initializing Background Polling Engine (Interval: %v)...", interval)
	ticker := time.NewTicker(interval)

	go func() {
		// Run an initial health snapshot shortly after startup so cards populate quickly
		pollAllEnabledHostHealth()
		for range ticker.C {
			executePollCycle()
		}
	}()
}

func executePollCycle() {
	// Poll device system health (CPU, RAM, Temp, Ports, Uptime) for all enabled hosts
	go pollAllEnabledHostHealth()

	query := `
        SELECT h.id, h.name, h.ip, h.community,
               h.snmp_version, h.snmp_port,
               h.snmp_v3_security_level, h.snmp_v3_username,
               h.snmp_v3_auth_protocol, h.snmp_v3_auth_password,
               h.snmp_v3_priv_protocol, h.snmp_v3_priv_password,
               i.id, i.index_num, i.name 
        FROM interfaces i
        JOIN hosts h ON i.host_id = h.id
        WHERE h.enabled = 1 AND i.monitoring = 1;`

	rows, err := db.DB.Query(query)
	if err != nil {
		log.Printf("[Poller Error] Failed to fetch monitored ports: %v", err)
		return
	}
	defer rows.Close()

	var targets []MonitoredTarget
	for rows.Next() {
		var t MonitoredTarget
		if err := rows.Scan(
			&t.HostID, &t.HostName, &t.SNMP.IP, &t.SNMP.Community,
			&t.SNMP.Version, &t.SNMP.Port,
			&t.SNMP.V3SecurityLevel, &t.SNMP.V3Username,
			&t.SNMP.V3AuthProtocol, &t.SNMP.V3AuthPassword,
			&t.SNMP.V3PrivProtocol, &t.SNMP.V3PrivPassword,
			&t.InterfaceID, &t.IndexNum, &t.InterfaceName,
		); err == nil {
			targets = append(targets, t)
		}
	}

	if len(targets) == 0 {
		return
	}

	// 1. Group all monitored interfaces by Host ID
	hostMap := make(map[int64]*HostGroup)
	var hostOrder []int64

	for _, t := range targets {
		if _, exists := hostMap[t.HostID]; !exists {
			hostMap[t.HostID] = &HostGroup{
				HostID:   t.HostID,
				HostName: t.HostName,
				SNMP:     t.SNMP,
				Ports:    []MonitoredTarget{},
			}
			hostOrder = append(hostOrder, t.HostID)
		}
		hostMap[t.HostID].Ports = append(hostMap[t.HostID].Ports, t)
	}

	// 2. Poll each HOST in parallel (1 connection per physical router/host)
	var wg sync.WaitGroup
	for i, hostID := range hostOrder {
		group := hostMap[hostID]
		wg.Add(1)

		// 50ms stagger between different hosts
		time.Sleep(time.Duration(i*50) * time.Millisecond)

		go pollHostGroup(*group, &wg)
	}

	// 3. Once all hosts respond, evaluate alert rules
	go func() {
		wg.Wait()
		evaluateAllAlerts(targets)
	}()
}

func pollAllEnabledHostHealth() {
	rows, err := db.DB.Query(`
		SELECT id, name, ip, community,
		       snmp_version, snmp_port,
		       snmp_v3_security_level, snmp_v3_username,
		       snmp_v3_auth_protocol, snmp_v3_auth_password,
		       snmp_v3_priv_protocol, snmp_v3_priv_password,
		       device_template
		FROM hosts
		WHERE enabled = 1`)
	if err != nil {
		log.Printf("[Health Poller] Failed loading enabled hosts: %v", err)
		return
	}

	var groups []HostGroup
	for rows.Next() {
		var g HostGroup
		if err := rows.Scan(
			&g.HostID, &g.HostName, &g.SNMP.IP, &g.SNMP.Community,
			&g.SNMP.Version, &g.SNMP.Port,
			&g.SNMP.V3SecurityLevel, &g.SNMP.V3Username,
			&g.SNMP.V3AuthProtocol, &g.SNMP.V3AuthPassword,
			&g.SNMP.V3PrivProtocol, &g.SNMP.V3PrivPassword,
			&g.DeviceTemplate,
		); err == nil {
			groups = append(groups, g)
		}
	}
	rows.Close()

	for i, g := range groups {
		time.Sleep(time.Duration(i*50) * time.Millisecond)
		go func(host HostGroup) {
			snap, err := snmptemplate.Collect(host.SNMP, host.DeviceTemplate)
			if err != nil {
				log.Printf("[Health Poller] Failed polling %s (%s): %v", host.HostName, host.SNMP.IP, err)
				return
			}
			_, err = db.DB.Exec(`
				INSERT INTO host_health_metrics (
					host_id, detected_template, cpu_percent, ram_percent,
					ram_used_mb, ram_total_mb, temp_celsius,
					ports_up, ports_total, uptime_seconds, model, timestamp
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				host.HostID, snap.DetectedTemplate, snap.CPUPercent, snap.RAMPercent,
				snap.RAMUsedMB, snap.RAMTotalMB, snap.TempCelsius,
				snap.PortsUp, snap.PortsTotal, snap.UptimeSeconds, snap.Model, snap.Timestamp,
			)
			if err != nil {
				log.Printf("[Health Poller] Failed saving health snapshot for %s: %v", host.HostName, err)
			}
		}(g)
	}
}

func pollHostGroup(group HostGroup, wg *sync.WaitGroup) {
	defer wg.Done()

	if len(group.Ports) == 0 {
		return
	}

	agent, err := snmpclient.Build(group.SNMP, 3*time.Second, 1)
	if err != nil {
		log.Printf("[Poller Error] Invalid SNMP config for %s: %v", group.HostName, err)
		return
	}

	if err := agent.Connect(); err != nil {
		log.Printf("[Poller Error] Connect failed for %s (%s): %v", group.HostName, group.SNMP.IP, err)
		return
	}
	defer agent.Conn.Close()

	// Build a single batch array of all OIDs for all interfaces on this host
	var oids []string
	for _, p := range group.Ports {
		oidIn := ".1.3.6.1.2.1.31.1.1.1.6." + p.IndexNum
		oidOut := ".1.3.6.1.2.1.31.1.1.1.10." + p.IndexNum
		oids = append(oids, oidIn, oidOut)
	}

	// Query ALL interface OIDs in ONE single UDP request
	result, err := agent.Get(oids)
	if err != nil {
		return
	}

	// Map returned values by OID string for fast lookup
	valMap := make(map[string]uint64)
	for _, pdu := range result.Variables {
		val := gosnmp.ToBigInt(pdu.Value).Uint64()
		valMap[pdu.Name] = val
		valMap[strings.TrimPrefix(pdu.Name, ".")] = val
	}

	now := time.Now().UTC()

	// Process each interface using the fetched batch data
	for _, p := range group.Ports {
		oidIn := ".1.3.6.1.2.1.31.1.1.1.6." + p.IndexNum
		oidOut := ".1.3.6.1.2.1.31.1.1.1.10." + p.IndexNum

		currentIn, okIn := getPDUVal(valMap, oidIn)
		currentOut, okOut := getPDUVal(valMap, oidOut)

		if !okIn || !okOut {
			continue
		}

		downloadMbps := calculateMbps(p.InterfaceID, "in", currentIn, now)
		uploadMbps := calculateMbps(p.InterfaceID, "out", currentOut, now)

		if downloadMbps >= 0 && uploadMbps >= 0 {
			// Save to Database
			_, _ = db.DB.Exec(`
                INSERT INTO metrics (interface_id, download_mbps, upload_mbps, timestamp)
                VALUES (?, ?, ?, ?)`,
				p.InterfaceID, downloadMbps, uploadMbps, now,
			)

			// Save to live cache for alert evaluations
			cacheKey := fmt.Sprintf("%d_%s", p.HostID, p.InterfaceName)
			liveSpeedCache.Store(cacheKey, speedData{downMbps: downloadMbps, upMbps: uploadMbps})
		}
	}
}

func getPDUVal(valMap map[string]uint64, oid string) (uint64, bool) {
	if v, ok := valMap[oid]; ok {
		return v, true
	}
	trimmed := strings.TrimPrefix(oid, ".")
	if v, ok := valMap[trimmed]; ok {
		return v, true
	}
	return 0, false
}

func calculateMbps(interfaceID int64, direction string, currentValue uint64, now time.Time) float64 {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	key := cacheKey{interfaceID: interfaceID, direction: direction}
	prevSample, exists := pollerCache[key]

	if !exists {
		pollerCache[key] = cacheSample{value: currentValue, timestamp: now}
		return -1
	}

	timeElapsed := now.Sub(prevSample.timestamp).Seconds()
	if timeElapsed < 1.0 {
		// Too soon since last sample; avoid noisy sub-second spikes
		return -1
	}

	pollerCache[key] = cacheSample{value: currentValue, timestamp: now}

	if currentValue < prevSample.value {
		return 0
	}

	deltaBits := (currentValue - prevSample.value) * 8
	return (float64(deltaBits) / timeElapsed) / 1000000.0
}

// PollInterfaceNow performs a single fast, rate-limited SNMP sample for one
// interface so LIVE mode and sub-minute graph refresh intervals show genuine
// real-time traffic movement without hammering the router.
func PollInterfaceNow(interfaceID int64) error {
	nowCheck := time.Now()
	cacheMu.Lock()
	if last, ok := lastLivePoll[interfaceID]; ok && nowCheck.Sub(last) < 2*time.Second {
		cacheMu.Unlock()
		return nil
	}
	lastLivePoll[interfaceID] = nowCheck
	cacheMu.Unlock()

	var t MonitoredTarget
	err := db.DB.QueryRow(`
		SELECT h.id, h.name, h.ip, h.community,
		       h.snmp_version, h.snmp_port,
		       h.snmp_v3_security_level, h.snmp_v3_username,
		       h.snmp_v3_auth_protocol, h.snmp_v3_auth_password,
		       h.snmp_v3_priv_protocol, h.snmp_v3_priv_password,
		       i.id, i.index_num, i.name
		FROM interfaces i
		JOIN hosts h ON i.host_id = h.id
		WHERE i.id = ? AND h.enabled = 1`, interfaceID).Scan(
		&t.HostID, &t.HostName, &t.SNMP.IP, &t.SNMP.Community,
		&t.SNMP.Version, &t.SNMP.Port,
		&t.SNMP.V3SecurityLevel, &t.SNMP.V3Username,
		&t.SNMP.V3AuthProtocol, &t.SNMP.V3AuthPassword,
		&t.SNMP.V3PrivProtocol, &t.SNMP.V3PrivPassword,
		&t.InterfaceID, &t.IndexNum, &t.InterfaceName,
	)
	if err != nil {
		return err
	}

	agent, err := snmpclient.Build(t.SNMP, 2*time.Second, 1)
	if err != nil {
		return err
	}
	if err := agent.Connect(); err != nil {
		return err
	}
	defer agent.Conn.Close()

	oidIn := ".1.3.6.1.2.1.31.1.1.1.6." + t.IndexNum
	oidOut := ".1.3.6.1.2.1.31.1.1.1.10." + t.IndexNum
	result, err := agent.Get([]string{oidIn, oidOut})
	if err != nil {
		return err
	}

	valMap := make(map[string]uint64)
	for _, pdu := range result.Variables {
		if pdu.Type == gosnmp.NoSuchObject || pdu.Type == gosnmp.NoSuchInstance || pdu.Type == gosnmp.Null {
			continue
		}
		val := gosnmp.ToBigInt(pdu.Value).Uint64()
		valMap[pdu.Name] = val
		valMap[strings.TrimPrefix(pdu.Name, ".")] = val
	}

	currentIn, okIn := getPDUVal(valMap, oidIn)
	currentOut, okOut := getPDUVal(valMap, oidOut)
	if !okIn || !okOut {
		return nil
	}

	now := time.Now().UTC()
	downloadMbps := calculateMbps(t.InterfaceID, "in", currentIn, now)
	uploadMbps := calculateMbps(t.InterfaceID, "out", currentOut, now)

	if downloadMbps >= 0 && uploadMbps >= 0 {
		_, _ = db.DB.Exec(`
			INSERT INTO metrics (interface_id, download_mbps, upload_mbps, timestamp)
			VALUES (?, ?, ?, ?)`,
			t.InterfaceID, downloadMbps, uploadMbps, now,
		)
		liveSpeedCache.Store(fmt.Sprintf("%d_%s", t.HostID, t.InterfaceName), speedData{
			downMbps: downloadMbps,
			upMbps:   uploadMbps,
		})
	}
	return nil
}

// --- SUMMATION EXPERT ENGINE ---
func evaluateAllAlerts(targets []MonitoredTarget) {
	// 1. Fetch Telegram Settings
	var tgToken, tgChatID, tgEnabled string
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'telegram_bot_token'").Scan(&tgToken)
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'telegram_chat_id'").Scan(&tgChatID)
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'telegram_enabled'").Scan(&tgEnabled)

	// 2. Fetch Mattermost Settings
	var mmURL, mmChannel, mmEnabled string
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'mattermost_webhook_url'").Scan(&mmURL)
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'mattermost_channel'").Scan(&mmChannel)
	db.DB.QueryRow("SELECT value FROM settings WHERE key = 'mattermost_enabled'").Scan(&mmEnabled)

	isTgActive := tgEnabled == "true" && tgToken != "" && tgChatID != ""
	isMmActive := mmEnabled == "true" && mmURL != ""

	// Exit early only if BOTH notification providers are disabled or missing config
	if !isTgActive && !isMmActive {
		return
	}

	// Fetch all enabled rules regardless of host
	rows, err := db.DB.Query(`
        SELECT id, host_id, port, direction, alert_threshold_mbps, alert_duration_mins, alert_template, 
               recovery_threshold_mbps, recovery_duration_mins, recovery_template 
        FROM alert_rules 
        WHERE enabled = 1`)

	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var ruleID, hostID int
		var portsJSON, direction, alertTpl, recovTpl string
		var alertThresh, recovThresh float64
		var alertDur, recovDur int

		if err := rows.Scan(&ruleID, &hostID, &portsJSON, &direction, &alertThresh, &alertDur, &alertTpl, &recovThresh, &recovDur, &recovTpl); err != nil {
			continue
		}

		// Convert JSON string back to []string
		var ports []string
		json.Unmarshal([]byte(portsJSON), &ports)

		var totalSpeed float64
		var hostName string

		// Aggregate speeds across configured ports
		for _, p := range ports {
			cacheKey := fmt.Sprintf("%d_%s", hostID, p)
			if val, ok := liveSpeedCache.Load(cacheKey); ok {
				sd := val.(speedData)
				if strings.ToLower(direction) == "upload" {
					totalSpeed += sd.upMbps
				} else {
					totalSpeed += sd.downMbps
				}
			}

			for _, t := range targets {
				if t.HostID == int64(hostID) {
					hostName = t.HostName
					break
				}
			}
		}

		if alertTracker[ruleID] == nil {
			alertTracker[ruleID] = &ruleState{}
		}
		state := alertTracker[ruleID]

		groupedPortNames := strings.Join(ports, " + ")

		// State machine logic for alerts
		if !state.isAlerting {
			if totalSpeed > alertThresh {
				if state.breachStartTime.IsZero() {
					state.breachStartTime = time.Now()
				} else if time.Since(state.breachStartTime).Minutes() >= float64(alertDur) {
					state.isAlerting = true
					state.breachStartTime = time.Time{}
					msg := formatTemplate(alertTpl, hostName, groupedPortNames, totalSpeed)
					dispatchNotifications(msg, isTgActive, tgToken, tgChatID, isMmActive, mmURL, mmChannel)
				}
			} else {
				state.breachStartTime = time.Time{}
			}
		} else {
			if totalSpeed < recovThresh {
				if state.recoveryStartTime.IsZero() {
					state.recoveryStartTime = time.Now()
				} else if time.Since(state.recoveryStartTime).Minutes() >= float64(recovDur) {
					state.isAlerting = false
					state.recoveryStartTime = time.Time{}
					msg := formatTemplate(recovTpl, hostName, groupedPortNames, totalSpeed)
					dispatchNotifications(msg, isTgActive, tgToken, tgChatID, isMmActive, mmURL, mmChannel)
				}
			} else {
				state.recoveryStartTime = time.Time{}
			}
		}
	}
}

func formatTemplate(tpl, device, port string, speed float64) string {
	msg := strings.ReplaceAll(tpl, "[DEVICE]", device)
	msg = strings.ReplaceAll(msg, "[PORT]", port)
	msg = strings.ReplaceAll(msg, "[SPEED]", fmt.Sprintf("%.2f", speed))
	return msg
}

func dispatchNotifications(msg string, isTgActive bool, tgToken, tgChatID string, isMmActive bool, mmURL, mmChannel string) {
	if isTgActive {
		go sendTelegramNotification(tgToken, tgChatID, msg)
	}
	if isMmActive {
		go sendMattermostNotification(mmURL, mmChannel, msg)
	}
}

func sendTelegramNotification(token, chatID, text string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := map[string]string{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}
	body, _ := json.Marshal(payload)
	http.Post(url, "application/json", bytes.NewBuffer(body))
}

func sendMattermostNotification(webhookURL, channel, text string) {
	payload := map[string]string{
		"text": text,
	}
	if channel != "" {
		payload["channel"] = channel
	}
	body, _ := json.Marshal(payload)
	http.Post(webhookURL, "application/json", bytes.NewBuffer(body))
}
