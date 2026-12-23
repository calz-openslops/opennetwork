// Package pingmon implements Tool 2 (Device Monitor): an Uptime-Kuma style
// ICMP ping scheduler that records heartbeats, tracks UP/DOWN transitions
// and sends notifications when a device goes offline or comes back online.
package pingmon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/notify"
)

// Heartbeat status codes (same semantics as Uptime Kuma)
const (
	StatusDown    = 0
	StatusUp      = 1
	StatusPending = 2 // failing, but still within the retry budget
	statusUnknown = -1
)

// Group alert modes
const (
	GroupAlertIndividual = "individual"  // Per-monitor alerts tagged with group context
	GroupAlertOutageOnly = "outage_only" // Alert only when all enabled monitors in the group are down
	GroupAlertMuted      = "muted"       // Silence all alerts for monitors in this group
)

// NormalizeGroupAlertMode returns a valid group alert mode, defaulting to "individual".
func NormalizeGroupAlertMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case GroupAlertOutageOnly:
		return GroupAlertOutageOnly
	case GroupAlertMuted:
		return GroupAlertMuted
	default:
		return GroupAlertIndividual
	}
}

// TimeLayout is the UTC text format used for all ping timestamps in SQLite.
const TimeLayout = "2006-01-02 15:04:05"

var (
	hostPattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-:_]*$`)
	latencyPattern = regexp.MustCompile(`time[=<]\s*([\d.]+)\s*ms`)
)

// ValidHost guards against argument injection into the ping binary.
func ValidHost(host string) bool {
	return len(host) > 0 && len(host) <= 253 && hostPattern.MatchString(host)
}

// Ping sends a single ICMP echo using the system ping binary and returns the round-trip latency.
func Ping(host string, timeoutSec int) (float64, error) {
	if !ValidHost(host) {
		return 0, errors.New("invalid host")
	}
	if timeoutSec < 1 {
		timeoutSec = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec+3)*time.Second)
	defer cancel()

	start := time.Now()
	out, err := exec.CommandContext(ctx, "ping", "-c", "1", "-W", strconv.Itoa(timeoutSec), host).CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return 0, errors.New("ping timed out")
		}
		if _, ok := err.(*exec.ExitError); ok {
			return 0, errors.New("host unreachable (no reply)")
		}
		return 0, fmt.Errorf("ping failed: %v", err)
	}
	if m := latencyPattern.FindSubmatch(out); m != nil {
		if v, perr := strconv.ParseFloat(string(m[1]), 64); perr == nil {
			return v, nil
		}
	}
	// Reply received but latency not parsable: fall back to wall clock
	return float64(time.Since(start).Microseconds()) / 1000.0, nil
}

type monitor struct {
	ID              int64
	Name            string
	Host            string
	MonitorType     string // "ping" | "docker"
	DockerHost      string
	DockerContainer string
	GroupID         sql.NullInt64
	GroupName       string
	GroupAlertMode  string
	GroupAlertCap   int
	IntervalSec     int
	Retries         int
	TimeoutSec      int
	Notify          bool
	AlertCap        int
}

type groupOutageState struct {
	initialized bool
	inOutage    bool
	downAt      time.Time
	alertsSent  int
	lastAlertAt time.Time
}

type monitorState struct {
	nextRun       time.Time
	running       bool
	failCount     int
	lastStatus    int // last heartbeat status
	lastImportant int // last confirmed UP/DOWN
	lastChange    time.Time
	alertsSent    int
	initialized   bool
}

var (
	mu           sync.Mutex
	states       = map[int64]*monitorState{}
	groupOutages = map[int64]*groupOutageState{}
)

// Start launches the scheduler loop.
func Start() {
	log.Println("Initializing Device Monitor (ping) engine...")
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			tick()
		}
	}()
}

// Trigger forces a monitor to be checked on the next tick and resets its in-memory state
// (used after a monitor is created, edited or resumed).
func Trigger(id int64) {
	mu.Lock()
	defer mu.Unlock()
	delete(states, id)
}

// ResetGroupState clears cached outage state for a group (used when a group is updated or deleted).
func ResetGroupState(groupID int64) {
	mu.Lock()
	defer mu.Unlock()
	delete(groupOutages, groupID)
}

func loadMonitors() ([]monitor, error) {
	rows, err := db.DB.Query(`
		SELECT pm.id, pm.name, pm.host, pm.monitor_type, pm.docker_host, pm.docker_container,
		       pm.group_id, COALESCE(g.name, ''), COALESCE(g.alert_mode, 'individual'), COALESCE(g.alert_cap, 1),
		       pm.interval_sec, pm.retries, pm.timeout_sec, pm.notify, pm.alert_cap
		FROM ping_monitors pm
		LEFT JOIN ping_groups g ON g.id = pm.group_id
		WHERE pm.enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []monitor
	for rows.Next() {
		var m monitor
		var notifyInt int
		if err := rows.Scan(
			&m.ID, &m.Name, &m.Host, &m.MonitorType, &m.DockerHost, &m.DockerContainer,
			&m.GroupID, &m.GroupName, &m.GroupAlertMode, &m.GroupAlertCap,
			&m.IntervalSec, &m.Retries, &m.TimeoutSec, &notifyInt, &m.AlertCap,
		); err != nil {
			continue
		}
		m.MonitorType = NormalizeMonitorType(m.MonitorType)
		m.GroupAlertMode = NormalizeGroupAlertMode(m.GroupAlertMode)
		m.Notify = notifyInt == 1
		if m.IntervalSec < 10 {
			m.IntervalSec = 10
		}
		list = append(list, m)
	}
	return list, nil
}

func tick() {
	monitors, err := loadMonitors()
	if err != nil {
		log.Printf("[pingmon] failed to load monitors: %v", err)
		return
	}

	now := time.Now()
	active := map[int64]bool{}

	mu.Lock()
	for _, m := range monitors {
		active[m.ID] = true
		st, ok := states[m.ID]
		if !ok {
			st = &monitorState{lastStatus: statusUnknown, lastImportant: statusUnknown}
			states[m.ID] = st
		}
		if st.running || now.Before(st.nextRun) {
			continue
		}
		st.running = true
		st.nextRun = now.Add(time.Duration(m.IntervalSec) * time.Second)
		go check(m, st)
	}
	// Forget monitors that were deleted or paused
	for id, st := range states {
		if !active[id] && !st.running {
			delete(states, id)
		}
	}
	mu.Unlock()
}

// restoreState loads the last known status from the DB so restarts don't re-notify.
func restoreState(m monitor, st *monitorState) {
	var status int
	var ts time.Time
	err := db.DB.QueryRow(`SELECT status, timestamp FROM ping_events WHERE monitor_id = ? ORDER BY timestamp DESC, id DESC LIMIT 1`, m.ID).Scan(&status, &ts)
	if err == nil {
		st.lastImportant = status
		st.lastStatus = status
		st.lastChange = ts.UTC()
		if status == StatusDown {
			st.alertsSent = 1
		}
	} else if err != sql.ErrNoRows {
		log.Printf("[pingmon] restore state failed for %s: %v", m.Name, err)
	}
	st.initialized = true
}

func check(m monitor, st *monitorState) {
	defer func() {
		mu.Lock()
		st.running = false
		mu.Unlock()
	}()

	if !st.initialized {
		restoreState(m, st)
	}

	var latency float64
	var err error
	var message string

	if m.MonitorType == TypeDocker {
		var up bool
		latency, message, up, err = CheckDockerContainer(m.DockerHost, m.DockerContainer, m.TimeoutSec)
		if !(up && err == nil) {
			if message == "" && err != nil {
				message = err.Error()
			}
			if err == nil {
				err = errors.New(message)
			}
		}
	} else {
		latency, err = Ping(m.Host, m.TimeoutSec)
		if err == nil {
			message = fmt.Sprintf("Reply in %.2f ms", latency)
		} else {
			message = err.Error()
		}
	}

	now := time.Now().UTC()
	processCheckResult(m, st, latency, message, err, now)
}

func processCheckResult(m monitor, st *monitorState, latency float64, message string, err error, now time.Time) {
	status := StatusUp
	var latencyVal interface{}

	if err != nil {
		latencyVal = nil
		st.failCount++
		if st.lastImportant == StatusDown || st.failCount > m.Retries {
			status = StatusDown
		} else {
			status = StatusPending
		}
	} else {
		st.failCount = 0
		latencyVal = latency
	}

	if _, dbErr := db.DB.Exec(`INSERT INTO ping_heartbeats (monitor_id, status, latency_ms, message, timestamp) VALUES (?, ?, ?, ?, ?)`,
		m.ID, status, latencyVal, message, now.UTC()); dbErr != nil {
		log.Printf("[pingmon] failed to save heartbeat for %s: %v", m.Name, dbErr)
	}
	st.lastStatus = status

	// Pending retries never alert
	if status == StatusPending {
		return
	}

	// Ongoing DOWN check (already confirmed DOWN): allow capped reminder alerts up to m.AlertCap
	if status == st.lastImportant {
		if status != StatusDown {
			return
		}
		groupLine := ""
		if m.GroupID.Valid && m.GroupName != "" {
			switch m.GroupAlertMode {
			case GroupAlertMuted:
				return
			case GroupAlertOutageOnly:
				handleGroupOutageAlert(m, status, now, true)
				return
			default:
				if up, _, total := groupHealthCounts(m.GroupID.Int64); total > 0 {
					groupLine = fmt.Sprintf("\n📁 Group: *%s* (%d/%d online)", m.GroupName, up, total)
				} else {
					groupLine = fmt.Sprintf("\n📁 Group: *%s*", m.GroupName)
				}
			}
		}
		if !m.Notify || (m.AlertCap > 0 && st.alertsSent >= m.AlertCap) {
			return
		}
		st.alertsSent++
		capSuffix := notify.FormatCapSuffix(st.alertsSent, m.AlertCap)
		var msg string
		if m.MonitorType == TypeDocker {
			target := fmt.Sprintf("`%s` on `%s`", m.DockerContainer, m.DockerHost)
			msg = fmt.Sprintf("🔴 *opennetwork Device Monitor — STILL OFFLINE*\n🐳 *%s* (%s) is still *OFFLINE*%s\nReason: %s\nTime: %s UTC%s",
				m.Name, target, groupLine, message, now.Format(TimeLayout), capSuffix)
		} else {
			msg = fmt.Sprintf("🔴 *opennetwork Device Monitor — STILL OFFLINE*\n*%s* (`%s`) is still *OFFLINE*%s\nReason: %s\nTime: %s UTC%s",
				m.Name, m.Host, groupLine, message, now.Format(TimeLayout), capSuffix)
		}
		notify.Dispatch(msg)
		log.Printf("[pingmon] %s (%s) still down reminder #%d (cap=%d)", m.Name, m.Host, st.alertsSent, m.AlertCap)
		return
	}

	previous := st.lastImportant
	previousChange := st.lastChange
	st.lastImportant = status
	st.lastChange = now

	_, _ = db.DB.Exec(`INSERT INTO ping_events (monitor_id, status, message, timestamp) VALUES (?, ?, ?, ?)`,
		m.ID, status, message, now.UTC())

	// First-ever check: only alert if the device is already down
	if previous == statusUnknown && status == StatusUp {
		return
	}

	if status == StatusUp {
		st.alertsSent = 0
	} else {
		st.alertsSent = 0
	}

	// Group-aware alerting policy
	groupLine := ""
	if m.GroupID.Valid && m.GroupName != "" {
		switch m.GroupAlertMode {
		case GroupAlertMuted:
			log.Printf("[pingmon] %s status changed -> %d (alert muted by group %q)", m.Name, status, m.GroupName)
			return
		case GroupAlertOutageOnly:
			handleGroupOutageAlert(m, status, now, false)
			return
		default:
			if up, _, total := groupHealthCounts(m.GroupID.Int64); total > 0 {
				groupLine = fmt.Sprintf("\n📁 Group: *%s* (%d/%d online)", m.GroupName, up, total)
			} else {
				groupLine = fmt.Sprintf("\n📁 Group: *%s*", m.GroupName)
			}
		}
	}

	if !m.Notify {
		return
	}

	capSuffix := ""
	if status == StatusDown {
		st.alertsSent = 1
		capSuffix = notify.FormatCapSuffix(st.alertsSent, m.AlertCap)
	}

	var msg string
	if m.MonitorType == TypeDocker {
		target := fmt.Sprintf("`%s` on `%s`", m.DockerContainer, m.DockerHost)
		if status == StatusDown {
			msg = fmt.Sprintf("🔴 *opennetwork Device Monitor — OFFLINE*\n🐳 *%s* (%s) is *OFFLINE*%s\nReason: %s\nTime: %s UTC%s",
				m.Name, target, groupLine, message, now.Format(TimeLayout), capSuffix)
		} else {
			downFor := ""
			if !previousChange.IsZero() {
				downFor = fmt.Sprintf("\nDowntime: %s", humanDuration(now.Sub(previousChange)))
			}
			msg = fmt.Sprintf("🟢 *opennetwork Device Monitor — BACK ONLINE*\n🐳 *%s* (%s) is back *ONLINE*%s\nStatus: %s%s\nTime: %s UTC",
				m.Name, target, groupLine, message, downFor, now.Format(TimeLayout))
		}
	} else {
		if status == StatusDown {
			msg = fmt.Sprintf("🔴 *opennetwork Device Monitor — OFFLINE*\n*%s* (`%s`) is *OFFLINE*%s\nReason: %s\nTime: %s UTC%s",
				m.Name, m.Host, groupLine, message, now.Format(TimeLayout), capSuffix)
		} else {
			downFor := ""
			if !previousChange.IsZero() {
				downFor = fmt.Sprintf("\nDowntime: %s", humanDuration(now.Sub(previousChange)))
			}
			msg = fmt.Sprintf("🟢 *opennetwork Device Monitor — BACK ONLINE*\n*%s* (`%s`) is back *ONLINE*%s\nLatency: %.2f ms%s\nTime: %s UTC",
				m.Name, m.Host, groupLine, latency, downFor, now.Format(TimeLayout))
		}
	}
	notify.Dispatch(msg)
	log.Printf("[pingmon] %s (%s) status changed -> %d", m.Name, m.Host, status)
}

func groupHealthCounts(groupID int64) (up, down, total int) {
	rows, err := db.DB.Query(`
		SELECT COALESCE(
			(SELECT status FROM ping_heartbeats ph WHERE ph.monitor_id = pm.id ORDER BY ph.timestamp DESC, ph.id DESC LIMIT 1),
			-1
		)
		FROM ping_monitors pm
		WHERE pm.enabled = 1 AND pm.group_id = ?`, groupID)
	if err != nil {
		return 0, 0, 0
	}
	defer rows.Close()
	for rows.Next() {
		var s int
		if rows.Scan(&s) == nil {
			total++
			switch s {
			case StatusUp:
				up++
			case StatusDown:
				down++
			}
		}
	}
	return up, down, total
}

func handleGroupOutageAlert(m monitor, status int, now time.Time, isRepeat bool) {
	gid := m.GroupID.Int64
	up, down, total := groupHealthCounts(gid)
	if total == 0 {
		return
	}

	mu.Lock()
	gs, ok := groupOutages[gid]
	if !ok {
		gs = &groupOutageState{}
		groupOutages[gid] = gs
	}
	// Restore persisted outage state across restarts or monitor edits so recovery is never missed
	if !gs.initialized {
		var inOutageInt, sentInt int
		var sinceStr string
		if db.DB.QueryRow(`SELECT in_outage, COALESCE(outage_since, ''), COALESCE(alerts_sent, 0) FROM ping_groups WHERE id = ?`, gid).Scan(&inOutageInt, &sinceStr, &sentInt) == nil {
			gs.inOutage = inOutageInt == 1
			gs.alertsSent = sentInt
			if gs.inOutage && gs.alertsSent == 0 {
				gs.alertsSent = 1
			}
			if sinceStr != "" {
				if parsed, perr := time.Parse(TimeLayout, sinceStr); perr == nil {
					gs.downAt = parsed
					gs.lastAlertAt = parsed
				}
			}
		}
		gs.initialized = true
	}

	var msg string
	if status == StatusDown && down == total && !gs.inOutage {
		gs.inOutage = true
		gs.downAt = now
		gs.alertsSent = 1
		gs.lastAlertAt = now
		_, _ = db.DB.Exec(`UPDATE ping_groups SET in_outage = 1, outage_since = ?, alerts_sent = 1 WHERE id = ?`, now.Format(TimeLayout), gid)
		capSuffix := notify.FormatCapSuffix(gs.alertsSent, m.GroupAlertCap)
		msg = fmt.Sprintf("🔴 *opennetwork Group Outage — OFFLINE*\n📁 Group: *%s*\nAll *%d/%d* monitored targets are *OFFLINE*\nLast failed: *%s*\nTime: %s UTC%s",
			m.GroupName, down, total, m.Name, now.Format(TimeLayout), capSuffix)
	} else if isRepeat && status == StatusDown && down == total && gs.inOutage {
		if m.GroupAlertCap == 0 || gs.alertsSent < m.GroupAlertCap {
			cooldown := time.Duration(m.IntervalSec) * time.Second
			if cooldown < 10*time.Second {
				cooldown = 60 * time.Second
			}
			if gs.lastAlertAt.IsZero() || now.Sub(gs.lastAlertAt) >= cooldown {
				gs.alertsSent++
				gs.lastAlertAt = now
				_, _ = db.DB.Exec(`UPDATE ping_groups SET alerts_sent = ? WHERE id = ?`, gs.alertsSent, gid)
				capSuffix := notify.FormatCapSuffix(gs.alertsSent, m.GroupAlertCap)
				msg = fmt.Sprintf("🔴 *opennetwork Group Outage — STILL OFFLINE*\n📁 Group: *%s*\nAll *%d/%d* monitored targets remain *OFFLINE*\nTime: %s UTC%s",
					m.GroupName, down, total, now.Format(TimeLayout), capSuffix)
			}
		}
	} else if status == StatusUp && gs.inOutage {
		downFor := ""
		if !gs.downAt.IsZero() {
			downFor = fmt.Sprintf("\nOutage Duration: %s", humanDuration(now.Sub(gs.downAt)))
		}
		gs.inOutage = false
		gs.downAt = time.Time{}
		gs.alertsSent = 0
		gs.lastAlertAt = time.Time{}
		_, _ = db.DB.Exec(`UPDATE ping_groups SET in_outage = 0, outage_since = '', alerts_sent = 0 WHERE id = ?`, gid)
		msg = fmt.Sprintf("🟢 *opennetwork Group Outage — RECOVERED*\n📁 Group: *%s* is back *ONLINE* (%d/%d online)\nRecovered: *%s*%s\nTime: %s UTC",
			m.GroupName, up, total, m.Name, downFor, now.Format(TimeLayout))
	}
	mu.Unlock()

	if msg != "" {
		notify.Dispatch(msg)
		log.Printf("[pingmon] group %q outage alert dispatched (status=%d, up=%d/%d)", m.GroupName, status, up, total)
	}
}

func humanDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	mnt := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	switch {
	case h > 0:
		return fmt.Sprintf("%dh %dm %ds", h, mnt, s)
	case mnt > 0:
		return fmt.Sprintf("%dm %ds", mnt, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}
