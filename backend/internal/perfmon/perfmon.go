// Package perfmon implements Tool 3 (Ping Performance Monitor):
// scheduled multi-packet ICMP latency/jitter/packet-loss probing and
// HTTP/HTTPS response-time monitoring for DNS resolvers, URLs, and servers.
package perfmon

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/notify"
)

const (
	ProbeTypeICMP = "icmp"
	ProbeTypeHTTP = "http"

	SeverityDown        = "down"
	SeverityPacketLoss  = "packet_loss"
	SeverityHighLatency = "high_latency"
	SeverityHighJitter  = "high_jitter"
	SeverityRecovered   = "recovered"

	TimeLayout = "2006-01-02 15:04:05"
)

var (
	hostPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-:_]*$`)
	replyTimePattern = regexp.MustCompile(`time[=<]\s*([\d.]+)\s*ms`)
	rttSummaryRe     = regexp.MustCompile(`(?:rtt|round-trip)\s+min/avg/max/(?:mdev|stddev)\s*=\s*([\d.]+)/([\d.]+)/([\d.]+)/([\d.]+)\s*ms`)
	lossPercentRe    = regexp.MustCompile(`(\d+(?:\.\d+)?)%\s*packet loss`)
	txRxPattern      = regexp.MustCompile(`(\d+)\s+packets transmitted,\s+(\d+)\s+(?:packets\s+)?received`)
)

// ProbeResult holds the measured performance telemetry for a single probe run.
type ProbeResult struct {
	MinMs      *float64 `json:"min_ms"`
	AvgMs      *float64 `json:"avg_ms"`
	MaxMs      *float64 `json:"max_ms"`
	JitterMs   *float64 `json:"jitter_ms"`
	PacketLoss float64  `json:"packet_loss"`
	StatusCode int      `json:"status_code"`
	Success    bool     `json:"success"`
	Message    string   `json:"message"`
}

// AlertConfig defines threshold rules for a performance target.
type AlertConfig struct {
	Notify              bool
	AlertOnDown         bool
	LatencyThresholdMs  float64
	LossThresholdPct    float64
	JitterThresholdMs   float64
	ConsecutiveBreaches int
	AlertCap            int // 0 = unlimited, >= 1 = max alerts until recovered
}

type targetConfig struct {
	ID          int64
	Name        string
	Target      string
	ProbeType   string
	IntervalSec int
	PacketCount int
	TimeoutSec  int
	Alert       AlertConfig
}

type targetState struct {
	nextRun         time.Time
	running         bool
	lastProbe       time.Time
	initialized     bool
	pendingSeverity string
	breachCount     int
	cleanCount      int
	activeAlert     string
	alertStartedAt  time.Time
	alertsSent      int
}

var (
	mu     sync.Mutex
	states = map[int64]*targetState{}
)

// NormalizeProbeType returns "icmp" or "http".
func NormalizeProbeType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ProbeTypeHTTP, "https", "url":
		return ProbeTypeHTTP
	default:
		return ProbeTypeICMP
	}
}

// NormalizeTarget cleans and validates the user-supplied target for the given probe type.
// In ICMP mode, pasted URLs (e.g. "https://google.com/search") have their hostname extracted cleanly.
// In HTTP mode, bare hostnames automatically receive "https://".
func NormalizeTarget(probeType, raw string) (string, error) {
	pType := NormalizeProbeType(probeType)
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("target host or URL is required")
	}

	if pType == ProbeTypeHTTP {
		if !strings.Contains(s, "://") {
			s = "https://" + s
		}
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return "", errors.New("enter a valid http:// or https:// URL")
		}
		return u.String(), nil
	}

	// ICMP mode: if user pasted a URL, extract hostname
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = u.Hostname()
		}
	} else if idx := strings.Index(s, "/"); idx > 0 {
		s = s[:idx]
	}

	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 253 || !hostPattern.MatchString(s) {
		return "", errors.New("enter a valid IP address or hostname (e.g. 8.8.8.8 or google.com)")
	}
	return s, nil
}

// ParseICMPOutput extracts min/avg/max/jitter and packet loss from standard ping output.
func ParseICMPOutput(output string, expectedCount int) ProbeResult {
	res := ProbeResult{PacketLoss: 100}

	// 1. Parse individual reply latencies
	var samples []float64
	for _, m := range replyTimePattern.FindAllStringSubmatch(output, -1) {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			samples = append(samples, v)
		}
	}

	// 2. Parse packet loss percentage
	lossParsed := false
	if m := lossPercentRe.FindStringSubmatch(output); m != nil {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			res.PacketLoss = clampFloat(v, 0, 100)
			lossParsed = true
		}
	}
	txCount := expectedCount
	rxCount := len(samples)
	if m := txRxPattern.FindStringSubmatch(output); m != nil {
		if tx, err := strconv.Atoi(m[1]); err == nil && tx > 0 {
			txCount = tx
		}
		if rx, err := strconv.Atoi(m[2]); err == nil {
			rxCount = rx
		}
		if !lossParsed && txCount > 0 {
			res.PacketLoss = clampFloat(float64(txCount-rxCount)/float64(txCount)*100.0, 0, 100)
			lossParsed = true
		}
	}
	if !lossParsed && expectedCount > 0 {
		res.PacketLoss = clampFloat(float64(expectedCount-len(samples))/float64(expectedCount)*100.0, 0, 100)
	}

	// 3. Parse summary line (preferred because iputils reports 3 decimal places)
	if m := rttSummaryRe.FindStringSubmatch(output); m != nil {
		minV, err1 := strconv.ParseFloat(m[1], 64)
		avgV, err2 := strconv.ParseFloat(m[2], 64)
		maxV, err3 := strconv.ParseFloat(m[3], 64)
		jitV, err4 := strconv.ParseFloat(m[4], 64)
		if err1 == nil && err2 == nil && err3 == nil && err4 == nil {
			res.MinMs = floatPtr(round2(minV))
			res.AvgMs = floatPtr(round2(avgV))
			res.MaxMs = floatPtr(round2(maxV))
			res.JitterMs = floatPtr(round2(jitV))
			res.Success = true
			res.Message = fmt.Sprintf("%d/%d replies · avg %.2f ms (jitter %.2f ms)", rxCount, txCount, avgV, jitV)
			return res
		}
	}

	// 4. Fallback: compute stats from individual reply lines
	if len(samples) > 0 {
		minV, maxV, sum := samples[0], samples[0], 0.0
		for _, v := range samples {
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
			sum += v
		}
		avgV := sum / float64(len(samples))
		variance := 0.0
		for _, v := range samples {
			d := v - avgV
			variance += d * d
		}
		jitV := math.Sqrt(variance / float64(len(samples)))

		res.MinMs = floatPtr(round2(minV))
		res.AvgMs = floatPtr(round2(avgV))
		res.MaxMs = floatPtr(round2(maxV))
		res.JitterMs = floatPtr(round2(jitV))
		res.Success = true
		res.Message = fmt.Sprintf("%d/%d replies · avg %.2f ms (jitter %.2f ms)", rxCount, txCount, avgV, jitV)
		return res
	}

	res.Success = false
	res.PacketLoss = 100
	if strings.Contains(strings.ToLower(output), "bad address") ||
		strings.Contains(strings.ToLower(output), "name or service not known") ||
		strings.Contains(strings.ToLower(output), "temporary failure in name resolution") {
		res.Message = "DNS resolution failed"
	} else {
		res.Message = "100% packet loss (no reply)"
	}
	return res
}

// ProbeICMP sends count ICMP echo packets to host and returns min/avg/max/jitter/packet-loss.
func ProbeICMP(host string, count, timeoutSec int) ProbeResult {
	cleanHost, err := NormalizeTarget(ProbeTypeICMP, host)
	if err != nil {
		return ProbeResult{PacketLoss: 100, Success: false, Message: err.Error()}
	}
	if count < 1 {
		count = 1
	}
	if count > 10 {
		count = 10
	}
	if timeoutSec < 1 {
		timeoutSec = 2
	}
	if timeoutSec > 15 {
		timeoutSec = 15
	}

	totalTimeout := time.Duration(count*timeoutSec+4) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), totalTimeout)
	defer cancel()

	args := []string{"-c", strconv.Itoa(count), "-W", strconv.Itoa(timeoutSec)}
	if count > 1 {
		args = append(args, "-i", "0.2")
	}
	args = append(args, cleanHost)

	out, runErr := exec.CommandContext(ctx, "ping", args...).CombinedOutput()
	res := ParseICMPOutput(string(out), count)
	if !res.Success && ctx.Err() != nil {
		res.Message = "Ping timed out"
	} else if !res.Success && runErr != nil && res.Message == "" {
		res.Message = runErr.Error()
	}
	return res
}

// ProbeHTTP measures HTTP/HTTPS response latency for a URL target.
func ProbeHTTP(rawURL string, timeoutSec int) ProbeResult {
	cleanURL, err := NormalizeTarget(ProbeTypeHTTP, rawURL)
	if err != nil {
		return ProbeResult{PacketLoss: 100, Success: false, Message: err.Error()}
	}
	if timeoutSec < 1 {
		timeoutSec = 5
	}
	if timeoutSec > 30 {
		timeoutSec = 30
	}

	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: false},
		},
	}

	req, err := http.NewRequest(http.MethodGet, cleanURL, nil)
	if err != nil {
		return ProbeResult{PacketLoss: 100, Success: false, Message: err.Error()}
	}
	req.Header.Set("User-Agent", "opennetwork-perfmon/0.1.1")

	start := time.Now()
	resp, err := client.Do(req)
	elapsedMs := round2(float64(time.Since(start).Microseconds()) / 1000.0)
	if err != nil {
		return ProbeResult{
			PacketLoss: 100,
			Success:    false,
			Message:    fmt.Sprintf("Request failed: %v", err),
		}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	ok := resp.StatusCode >= 200 && resp.StatusCode < 400
	loss := 0.0
	if !ok {
		loss = 100.0
	}
	return ProbeResult{
		MinMs:      floatPtr(elapsedMs),
		AvgMs:      floatPtr(elapsedMs),
		MaxMs:      floatPtr(elapsedMs),
		JitterMs:   floatPtr(0),
		PacketLoss: loss,
		StatusCode: resp.StatusCode,
		Success:    ok,
		Message:    fmt.Sprintf("HTTP %d in %.2f ms", resp.StatusCode, elapsedMs),
	}
}

// Probe executes either an ICMP or HTTP probe depending on probeType.
func Probe(probeType, target string, count, timeoutSec int) ProbeResult {
	if NormalizeProbeType(probeType) == ProbeTypeHTTP {
		return ProbeHTTP(target, timeoutSec)
	}
	return ProbeICMP(target, count, timeoutSec)
}

// Start launches the Tool 3 background performance scheduler.
func Start() {
	log.Println("Initializing Ping Performance Monitor (Tool 3) engine...")
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			tick()
		}
	}()
}

// Trigger resets in-memory scheduling state so a target is probed on the next tick.
func Trigger(id int64) {
	mu.Lock()
	defer mu.Unlock()
	delete(states, id)
}

// ProbeNow executes an immediate rate-limited probe for a single target (used by LIVE mode).
func ProbeNow(id int64) error {
	var t targetConfig
	var enabledInt, notifyInt, alertDownInt int
	err := db.DB.QueryRow(`
		SELECT id, name, target, probe_type, interval_sec, packet_count, timeout_sec, enabled,
		       notify, alert_on_down, latency_threshold_ms, loss_threshold_pct, jitter_threshold_ms, consecutive_breaches, alert_cap
		FROM perf_targets WHERE id = ?`, id).Scan(
		&t.ID, &t.Name, &t.Target, &t.ProbeType, &t.IntervalSec, &t.PacketCount, &t.TimeoutSec, &enabledInt,
		&notifyInt, &alertDownInt, &t.Alert.LatencyThresholdMs, &t.Alert.LossThresholdPct, &t.Alert.JitterThresholdMs, &t.Alert.ConsecutiveBreaches, &t.Alert.AlertCap,
	)
	if err != nil {
		return err
	}
	if enabledInt == 0 {
		return nil
	}
	t.Alert.Notify = notifyInt == 1
	t.Alert.AlertOnDown = alertDownInt == 1
	if t.Alert.ConsecutiveBreaches < 1 {
		t.Alert.ConsecutiveBreaches = 2
	}

	now := time.Now()
	mu.Lock()
	st, ok := states[id]
	if !ok {
		st = &targetState{}
		states[id] = st
	}
	// Rate limit live probes to at most once every 4 seconds per target
	if st.running || (!st.lastProbe.IsZero() && now.Sub(st.lastProbe) < 4*time.Second) {
		mu.Unlock()
		return nil
	}
	st.running = true
	mu.Unlock()

	runProbeAndStore(t, st)
	return nil
}

func loadTargets() ([]targetConfig, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, target, probe_type, interval_sec, packet_count, timeout_sec,
		       notify, alert_on_down, latency_threshold_ms, loss_threshold_pct, jitter_threshold_ms, consecutive_breaches, alert_cap
		FROM perf_targets WHERE enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []targetConfig
	for rows.Next() {
		var t targetConfig
		var notifyInt, alertDownInt int
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Target, &t.ProbeType, &t.IntervalSec, &t.PacketCount, &t.TimeoutSec,
			&notifyInt, &alertDownInt, &t.Alert.LatencyThresholdMs, &t.Alert.LossThresholdPct, &t.Alert.JitterThresholdMs, &t.Alert.ConsecutiveBreaches, &t.Alert.AlertCap,
		); err != nil {
			continue
		}
		t.ProbeType = NormalizeProbeType(t.ProbeType)
		t.Alert.Notify = notifyInt == 1
		t.Alert.AlertOnDown = alertDownInt == 1
		if t.Alert.ConsecutiveBreaches < 1 {
			t.Alert.ConsecutiveBreaches = 2
		}
		if t.IntervalSec < 15 {
			t.IntervalSec = 15
		}
		if t.PacketCount < 1 {
			t.PacketCount = 4
		}
		if t.TimeoutSec < 1 {
			t.TimeoutSec = 2
		}
		list = append(list, t)
	}
	return list, nil
}

func tick() {
	targets, err := loadTargets()
	if err != nil {
		log.Printf("[perfmon] failed to load targets: %v", err)
		return
	}

	now := time.Now()
	active := map[int64]bool{}

	mu.Lock()
	for _, t := range targets {
		active[t.ID] = true
		st, ok := states[t.ID]
		if !ok {
			st = &targetState{}
			states[t.ID] = st
		}
		if st.running || now.Before(st.nextRun) {
			continue
		}
		st.running = true
		st.nextRun = now.Add(time.Duration(t.IntervalSec) * time.Second)
		go runProbeAndStore(t, st)
	}
	for id, st := range states {
		if !active[id] && !st.running {
			delete(states, id)
		}
	}
	mu.Unlock()
}

func runProbeAndStore(t targetConfig, st *targetState) {
	defer func() {
		mu.Lock()
		st.running = false
		st.lastProbe = time.Now()
		mu.Unlock()
	}()

	if !st.initialized {
		restoreAlertState(t.ID, st)
	}

	res := Probe(t.ProbeType, t.Target, t.PacketCount, t.TimeoutSec)
	now := time.Now().UTC()

	successInt := 0
	if res.Success {
		successInt = 1
	}

	if _, err := db.DB.Exec(`
		INSERT INTO perf_samples (target_id, min_ms, avg_ms, max_ms, jitter_ms, packet_loss, status_code, success, message, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, nullableFloat(res.MinMs), nullableFloat(res.AvgMs), nullableFloat(res.MaxMs), nullableFloat(res.JitterMs),
		res.PacketLoss, res.StatusCode, successInt, res.Message, now,
	); err != nil {
		log.Printf("[perfmon] failed saving sample for %s: %v", t.Name, err)
	}

	evaluateAndAlert(t, st, res, now)
}

func restoreAlertState(targetID int64, st *targetState) {
	var severity string
	var ts time.Time
	err := db.DB.QueryRow(`
		SELECT severity, timestamp FROM perf_events
		WHERE target_id = ? ORDER BY timestamp DESC, id DESC LIMIT 1`, targetID).Scan(&severity, &ts)
	if err == nil && severity != "" && severity != SeverityRecovered {
		st.activeAlert = severity
		st.alertStartedAt = ts.UTC()
		st.alertsSent = 1
	} else if err != nil && err != sql.ErrNoRows {
		log.Printf("[perfmon] failed restoring alert state for target %d: %v", targetID, err)
	}
	st.initialized = true
}

func severityRank(sev string) int {
	switch sev {
	case SeverityDown:
		return 4
	case SeverityPacketLoss:
		return 3
	case SeverityHighLatency:
		return 2
	case SeverityHighJitter:
		return 1
	default:
		return 0
	}
}

// EvaluateAlert checks whether a probe result breaches any configured threshold for a target.
// Returns the highest-priority severity and a concise human-readable reason (or empty strings if healthy).
func EvaluateAlert(cfg AlertConfig, res ProbeResult) (string, string) {
	if cfg.AlertOnDown && !res.Success {
		reason := res.Message
		if reason == "" {
			reason = "Target unreachable (100% packet loss)"
		}
		return SeverityDown, reason
	}
	if cfg.LossThresholdPct > 0 && res.PacketLoss >= cfg.LossThresholdPct {
		return SeverityPacketLoss, fmt.Sprintf("Packet loss %.1f%% exceeded %.0f%% threshold", res.PacketLoss, cfg.LossThresholdPct)
	}
	if cfg.LatencyThresholdMs > 0 && res.AvgMs != nil && *res.AvgMs >= cfg.LatencyThresholdMs {
		return SeverityHighLatency, fmt.Sprintf("Avg latency %.1f ms exceeded %.0f ms threshold", *res.AvgMs, cfg.LatencyThresholdMs)
	}
	if cfg.JitterThresholdMs > 0 && res.JitterMs != nil && *res.JitterMs >= cfg.JitterThresholdMs {
		return SeverityHighJitter, fmt.Sprintf("Jitter %.1f ms exceeded %.0f ms threshold", *res.JitterMs, cfg.JitterThresholdMs)
	}
	return "", ""
}

func severityTitle(sev string) string {
	switch sev {
	case SeverityDown:
		return "Down / Unreachable"
	case SeverityPacketLoss:
		return "Packet Loss"
	case SeverityHighLatency:
		return "High Latency"
	case SeverityHighJitter:
		return "High Jitter"
	default:
		return "Issue"
	}
}

func evaluateAndAlert(t targetConfig, st *targetState, res ProbeResult, now time.Time) {
	severity, reason := EvaluateAlert(t.Alert, res)
	reqBreaches := t.Alert.ConsecutiveBreaches
	if reqBreaches < 1 {
		reqBreaches = 1
	}

	canNotify := func() bool {
		return t.Alert.Notify && (t.Alert.AlertCap == 0 || st.alertsSent < t.Alert.AlertCap)
	}

	if severity != "" {
		st.cleanCount = 0

		// Special case: target was DOWN and is now replying again, but still degraded
		// (e.g., high latency / partial loss). Notify immediately unless alert cap is reached.
		if st.activeAlert == SeverityDown && severity != SeverityDown {
			st.activeAlert = severity
			st.pendingSeverity = severity
			st.breachCount = 0
			degradedMsg := fmt.Sprintf("Back online, but %s", reason)

			_, _ = db.DB.Exec(`
				INSERT INTO perf_events (target_id, severity, avg_ms, jitter_ms, packet_loss, message, timestamp)
				VALUES (?, ?, ?, ?, ?, ?, ?)`,
				t.ID, severity, nullableFloat(res.AvgMs), nullableFloat(res.JitterMs), res.PacketLoss, degradedMsg, now.UTC())

			if canNotify() {
				st.alertsSent++
				notify.Dispatch(formatPerfDegradedOnlineAlert(t, severity, reason, res, now) + notify.FormatCapSuffix(st.alertsSent, t.Alert.AlertCap))
				log.Printf("[perfmon] de-escalation alert dispatched for %s (%s): down -> %s (alert #%d, cap=%d)", t.Name, t.Target, severity, st.alertsSent, t.Alert.AlertCap)
			}
			return
		}

		// Track consecutive breaches per severity so a prior lower-severity breach
		// does not immediately trigger a higher-severity escalation on a single blip.
		if st.pendingSeverity == severity {
			st.breachCount++
		} else {
			st.pendingSeverity = severity
			st.breachCount = 1
		}
		if st.breachCount < reqBreaches {
			return
		}
		// Reset cycle counter so any repeat alerts wait a full consecutive_breaches window
		st.breachCount = 0

		// Ongoing same-or-lower severity while already alerting: send capped reminder if allowed
		if st.activeAlert != "" && severityRank(severity) <= severityRank(st.activeAlert) {
			if canNotify() {
				st.alertsSent++
				notify.Dispatch(formatPerfAlert(t, severity, "", reason, res, now, 0) + notify.FormatCapSuffix(st.alertsSent, t.Alert.AlertCap))
				log.Printf("[perfmon] repeat alert dispatched for %s (%s): %s (alert #%d, cap=%d)", t.Name, t.Target, severity, st.alertsSent, t.Alert.AlertCap)
			}
			return
		}

		// Fire on new alert or escalation (e.g., high_latency -> down)
		if st.activeAlert == "" {
			st.alertStartedAt = now
			st.alertsSent = 0
		}
		st.activeAlert = severity

		_, _ = db.DB.Exec(`
			INSERT INTO perf_events (target_id, severity, avg_ms, jitter_ms, packet_loss, message, timestamp)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			t.ID, severity, nullableFloat(res.AvgMs), nullableFloat(res.JitterMs), res.PacketLoss, reason, now.UTC())

		if canNotify() {
			st.alertsSent++
			notify.Dispatch(formatPerfAlert(t, severity, "", reason, res, now, 0) + notify.FormatCapSuffix(st.alertsSent, t.Alert.AlertCap))
			log.Printf("[perfmon] alert dispatched for %s (%s): %s - %s (alert #%d, cap=%d)", t.Name, t.Target, severity, reason, st.alertsSent, t.Alert.AlertCap)
		}
		return
	}

	// Clean probe
	st.breachCount = 0
	st.pendingSeverity = ""
	if st.activeAlert == "" {
		return
	}

	prevAlert := st.activeAlert
	st.cleanCount++

	// If target was completely DOWN and now replies cleanly, recover immediately on the 1st clean probe.
	// For latency/loss/jitter alerts, require min(2, reqBreaches) clean probes to avoid flapping.
	recReq := 2
	if prevAlert == SeverityDown || reqBreaches <= 1 {
		recReq = 1
	}
	if st.cleanCount < recReq {
		return
	}

	var dur time.Duration
	if !st.alertStartedAt.IsZero() {
		dur = now.Sub(st.alertStartedAt)
	}
	recMsg := fmt.Sprintf("%s resolved", severityTitle(prevAlert))
	if prevAlert == SeverityDown {
		if res.AvgMs != nil {
			recMsg = fmt.Sprintf("Back online (avg %.1f ms, loss %.1f%%)", *res.AvgMs, res.PacketLoss)
		} else {
			recMsg = "Back online"
		}
	} else if res.AvgMs != nil {
		recMsg = fmt.Sprintf("%s resolved (avg %.1f ms, loss %.1f%%)", severityTitle(prevAlert), *res.AvgMs, res.PacketLoss)
	}

	_, _ = db.DB.Exec(`
		INSERT INTO perf_events (target_id, severity, avg_ms, jitter_ms, packet_loss, message, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ID, SeverityRecovered, nullableFloat(res.AvgMs), nullableFloat(res.JitterMs), res.PacketLoss, recMsg, now.UTC())

	if t.Alert.Notify {
		notify.Dispatch(formatPerfAlert(t, SeverityRecovered, prevAlert, recMsg, res, now, dur))
		log.Printf("[perfmon] recovery alert dispatched for %s (%s) [from %s]", t.Name, t.Target, prevAlert)
	}

	st.activeAlert = ""
	st.cleanCount = 0
	st.alertStartedAt = time.Time{}
	st.alertsSent = 0
}

func formatPerfDegradedOnlineAlert(t targetConfig, severity, reason string, res ProbeResult, now time.Time) string {
	avgStr := "—"
	if res.AvgMs != nil {
		avgStr = fmt.Sprintf("%.1f ms", *res.AvgMs)
	}
	jitStr := "—"
	if res.JitterMs != nil {
		jitStr = fmt.Sprintf("%.1f ms", *res.JitterMs)
	}
	return fmt.Sprintf("🟡 *opennetwork Ping Performance — BACK ONLINE (DEGRADED)*\n⚡ *%s* (`%s`) is back *ONLINE*, but still experiencing *%s*\nDetail: %s\nAvg: %s · Jitter: %s · Loss: %.1f%%\nTime: %s UTC",
		t.Name, t.Target, severityTitle(severity), reason, avgStr, jitStr, res.PacketLoss, now.Format(TimeLayout))
}

func formatPerfAlert(t targetConfig, severity, prevSeverity, reason string, res ProbeResult, now time.Time, dur time.Duration) string {
	avgStr := "—"
	if res.AvgMs != nil {
		avgStr = fmt.Sprintf("%.1f ms", *res.AvgMs)
	}
	jitStr := "—"
	if res.JitterMs != nil {
		jitStr = fmt.Sprintf("%.1f ms", *res.JitterMs)
	}

	switch severity {
	case SeverityDown:
		return fmt.Sprintf("🔴 *opennetwork Ping Performance — DOWN*\n⚡ *%s* (`%s`) is *UNREACHABLE*\nReason: %s\nTime: %s UTC",
			t.Name, t.Target, reason, now.Format(TimeLayout))
	case SeverityPacketLoss:
		return fmt.Sprintf("🟠 *opennetwork Ping Performance — PACKET LOSS*\n⚡ *%s* (`%s`): %s\nAvg Latency: %s · Jitter: %s\nTime: %s UTC",
			t.Name, t.Target, reason, avgStr, jitStr, now.Format(TimeLayout))
	case SeverityHighLatency:
		return fmt.Sprintf("🟠 *opennetwork Ping Performance — HIGH LATENCY*\n⚡ *%s* (`%s`): %s\nAvg: %s · Jitter: %s · Loss: %.1f%%\nTime: %s UTC",
			t.Name, t.Target, reason, avgStr, jitStr, res.PacketLoss, now.Format(TimeLayout))
	case SeverityHighJitter:
		return fmt.Sprintf("🟡 *opennetwork Ping Performance — HIGH JITTER*\n⚡ *%s* (`%s`): %s\nAvg Latency: %s · Loss: %.1f%%\nTime: %s UTC",
			t.Name, t.Target, reason, avgStr, res.PacketLoss, now.Format(TimeLayout))
	default:
		durLine := ""
		if dur > 0 {
			label := "Incident Duration"
			if prevSeverity == SeverityDown {
				label = "Downtime"
			}
			durLine = fmt.Sprintf("\n%s: %s", label, humanDuration(dur))
		}
		if prevSeverity == SeverityDown {
			return fmt.Sprintf("🟢 *opennetwork Ping Performance — BACK ONLINE*\n⚡ *%s* (`%s`) is back *ONLINE*\nAvg Latency: %s · Jitter: %s · Loss: %.1f%%%s\nTime: %s UTC",
				t.Name, t.Target, avgStr, jitStr, res.PacketLoss, durLine, now.Format(TimeLayout))
		}
		fromLine := ""
		if prevSeverity != "" {
			fromLine = fmt.Sprintf("\nRecovered from: *%s*", severityTitle(prevSeverity))
		}
		return fmt.Sprintf("🟢 *opennetwork Ping Performance — RECOVERED*\n⚡ *%s* (`%s`) is back to *NORMAL*%s\nAvg Latency: %s · Jitter: %s · Loss: %.1f%%%s\nTime: %s UTC",
			t.Name, t.Target, fromLine, avgStr, jitStr, res.PacketLoss, durLine, now.Format(TimeLayout))
	}
}

func humanDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	switch {
	case h > 0:
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	case m > 0:
		return fmt.Sprintf("%dm %ds", m, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

func nullableFloat(p *float64) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

func floatPtr(v float64) *float64 {
	return &v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
