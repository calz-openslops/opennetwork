package perfmon

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/notify"
)

func TestNormalizeTarget(t *testing.T) {
	cases := []struct {
		probeType string
		input     string
		want      string
		wantErr   bool
	}{
		{"icmp", "8.8.8.8", "8.8.8.8", false},
		{"icmp", "https://google.com/search?q=test", "google.com", false},
		{"icmp", "cloudflare.com/cdn-cgi", "cloudflare.com", false},
		{"icmp", "8.8.8.8; rm -rf /", "", true},
		{"http", "google.com", "https://google.com", false},
		{"http", "https://1.1.1.1/dns-query", "https://1.1.1.1/dns-query", false},
		{"http", "ftp://example.com", "", true},
	}

	for _, tc := range cases {
		got, err := NormalizeTarget(tc.probeType, tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("NormalizeTarget(%q, %q) expected error, got %q", tc.probeType, tc.input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizeTarget(%q, %q) unexpected error: %v", tc.probeType, tc.input, err)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeTarget(%q, %q) = %q, want %q", tc.probeType, tc.input, got, tc.want)
		}
	}
}

func TestParseICMPOutput(t *testing.T) {
	okOut := `PING 1.1.1.1 (1.1.1.1) 56(84) bytes of data.
64 bytes from 1.1.1.1: icmp_seq=1 ttl=55 time=14.2 ms
64 bytes from 1.1.1.1: icmp_seq=2 ttl=55 time=15.0 ms
64 bytes from 1.1.1.1: icmp_seq=3 ttl=55 time=16.8 ms

--- 1.1.1.1 ping statistics ---
4 packets transmitted, 3 received, 25% packet loss, time 603ms
rtt min/avg/max/mdev = 14.200/15.333/16.800/1.087 ms
`
	res := ParseICMPOutput(okOut, 4)
	if !res.Success {
		t.Fatalf("expected Success=true, got false (%s)", res.Message)
	}
	if res.PacketLoss != 25 {
		t.Fatalf("expected 25%% packet loss, got %.2f", res.PacketLoss)
	}
	if res.MinMs == nil || *res.MinMs != 14.2 || res.AvgMs == nil || *res.AvgMs != 15.33 || res.MaxMs == nil || *res.MaxMs != 16.8 || res.JitterMs == nil || *res.JitterMs != 1.09 {
		t.Fatalf("unexpected RTT metrics: %+v", res)
	}

	downOut := `PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.

--- 192.0.2.1 ping statistics ---
4 packets transmitted, 0 received, 100% packet loss, time 3040ms
`
	resDown := ParseICMPOutput(downOut, 4)
	if resDown.Success || resDown.PacketLoss != 100 || resDown.AvgMs != nil {
		t.Fatalf("expected failure with 100%% loss, got %+v", resDown)
	}
}

func TestProbeHTTPMockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	okRes := ProbeHTTP(srv.URL, 3)
	if !okRes.Success || okRes.StatusCode != 200 || okRes.AvgMs == nil {
		t.Fatalf("expected HTTP 200 success, got %+v", okRes)
	}

	failRes := ProbeHTTP(srv.URL+"/fail", 3)
	if failRes.Success || failRes.StatusCode != 503 || failRes.PacketLoss != 100 {
		t.Fatalf("expected HTTP 503 failure, got %+v", failRes)
	}
}

func TestEvaluateAlertThresholds(t *testing.T) {
	cfg := AlertConfig{
		Notify:              true,
		AlertOnDown:         true,
		LatencyThresholdMs:  100,
		LossThresholdPct:    20,
		JitterThresholdMs:   30,
		ConsecutiveBreaches: 2,
	}

	// 1. Healthy sample
	sev, _ := EvaluateAlert(cfg, ProbeResult{Success: true, AvgMs: floatPtr(18.5), JitterMs: floatPtr(1.2), PacketLoss: 0})
	if sev != "" {
		t.Fatalf("expected healthy sample to have no alert, got %q", sev)
	}

	// 2. High latency breach
	sev, _ = EvaluateAlert(cfg, ProbeResult{Success: true, AvgMs: floatPtr(145.0), JitterMs: floatPtr(4.0), PacketLoss: 0})
	if sev != SeverityHighLatency {
		t.Fatalf("expected high_latency, got %q", sev)
	}

	// 3. Packet loss overrides high latency (higher priority)
	sev, _ = EvaluateAlert(cfg, ProbeResult{Success: true, AvgMs: floatPtr(150.0), JitterMs: floatPtr(4.0), PacketLoss: 25})
	if sev != SeverityPacketLoss {
		t.Fatalf("expected packet_loss, got %q", sev)
	}

	// 4. High jitter breach
	sev, _ = EvaluateAlert(cfg, ProbeResult{Success: true, AvgMs: floatPtr(40.0), JitterMs: floatPtr(35.0), PacketLoss: 0})
	if sev != SeverityHighJitter {
		t.Fatalf("expected high_jitter, got %q", sev)
	}

	// 5. Down overrides everything
	sev, _ = EvaluateAlert(cfg, ProbeResult{Success: false, PacketLoss: 100, Message: "100% packet loss"})
	if sev != SeverityDown {
		t.Fatalf("expected down, got %q", sev)
	}
}

func TestPerfAlertAndRecoveryLifecycle(t *testing.T) {
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	var alerts []string
	notify.SetTestHook(func(msg string) { alerts = append(alerts, msg) })
	t.Cleanup(func() {
		notify.SetTestHook(nil)
		db.Close()
	})

	_, _ = db.DB.Exec(`INSERT INTO perf_targets (id, name, target) VALUES (1, 'Google DNS', '8.8.8.8')`)

	cfg := targetConfig{
		ID: 1, Name: "Google DNS", Target: "8.8.8.8", ProbeType: ProbeTypeICMP,
		Alert: AlertConfig{
			Notify: true, AlertOnDown: true, LatencyThresholdMs: 100, LossThresholdPct: 20, ConsecutiveBreaches: 2,
		},
	}
	st := &targetState{initialized: true}
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	healthy := ProbeResult{Success: true, AvgMs: floatPtr(15.0), JitterMs: floatPtr(1.0), PacketLoss: 0}
	highRTT := ProbeResult{Success: true, AvgMs: floatPtr(140.0), JitterMs: floatPtr(5.0), PacketLoss: 0}
	downRes := ProbeResult{Success: false, PacketLoss: 100, Message: "100% packet loss"}

	// 1. High latency for 2 consecutive probes -> HIGH LATENCY alert
	evaluateAndAlert(cfg, st, highRTT, t0)
	if len(alerts) != 0 {
		t.Fatalf("expected no alert on 1st breach, got %v", alerts)
	}
	evaluateAndAlert(cfg, st, highRTT, t0.Add(time.Minute))
	if len(alerts) != 1 || !strings.Contains(alerts[0], "HIGH LATENCY") {
		t.Fatalf("expected HIGH LATENCY alert, got %v", alerts)
	}

	// 2. Escalates to DOWN (must require 2 consecutive down probes, not 1!)
	evaluateAndAlert(cfg, st, downRes, t0.Add(2*time.Minute))
	if len(alerts) != 1 {
		t.Fatalf("expected 1st down probe not to immediately escalate before consecutive_breaches, got %v", alerts)
	}
	evaluateAndAlert(cfg, st, downRes, t0.Add(3*time.Minute))
	if len(alerts) != 2 || !strings.Contains(alerts[1], "DOWN") {
		t.Fatalf("expected DOWN escalation alert, got %v", alerts)
	}

	// 3. Comes back online but STILL high latency -> BACK ONLINE (DEGRADED)
	evaluateAndAlert(cfg, st, highRTT, t0.Add(4*time.Minute))
	if len(alerts) != 3 || !strings.Contains(alerts[2], "BACK ONLINE (DEGRADED)") {
		t.Fatalf("expected BACK ONLINE (DEGRADED) alert, got %v", alerts)
	}

	// 4. Latency returns to normal for 2 consecutive probes -> RECOVERED naming High Latency
	evaluateAndAlert(cfg, st, healthy, t0.Add(5*time.Minute))
	if len(alerts) != 3 {
		t.Fatalf("expected recovery after 2nd clean probe, got %v", alerts)
	}
	evaluateAndAlert(cfg, st, healthy, t0.Add(6*time.Minute))
	if len(alerts) != 4 || !strings.Contains(alerts[3], "RECOVERED") || !strings.Contains(alerts[3], "High Latency") || !strings.Contains(alerts[3], "UTC") {
		t.Fatalf("expected RECOVERED alert naming High Latency + UTC, got %v", alerts)
	}

	// 5. Direct DOWN -> immediate BACK ONLINE on 1st clean reply
	evaluateAndAlert(cfg, st, downRes, t0.Add(10*time.Minute))
	evaluateAndAlert(cfg, st, downRes, t0.Add(11*time.Minute))
	if len(alerts) != 5 || !strings.Contains(alerts[4], "DOWN") {
		t.Fatalf("expected DOWN alert, got %v", alerts)
	}
	evaluateAndAlert(cfg, st, healthy, t0.Add(14*time.Minute))
	if len(alerts) != 6 || !strings.Contains(alerts[5], "BACK ONLINE") || !strings.Contains(alerts[5], "Downtime: 3m 0s") {
		t.Fatalf("expected immediate BACK ONLINE alert with Downtime, got %v", alerts)
	}
}

func TestPerfAlertCapLimitsAlertsUntilRecovery(t *testing.T) {
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	var alerts []string
	notify.SetTestHook(func(msg string) { alerts = append(alerts, msg) })
	t.Cleanup(func() {
		notify.SetTestHook(nil)
		db.Close()
	})

	_, _ = db.DB.Exec(`INSERT INTO perf_targets (id, name, target, alert_cap) VALUES (1, 'Cloudflare DNS', '1.1.1.1', 3)`)

	cfg := targetConfig{
		ID: 1, Name: "Cloudflare DNS", Target: "1.1.1.1", ProbeType: ProbeTypeICMP,
		Alert: AlertConfig{
			Notify: true, AlertOnDown: true, LatencyThresholdMs: 100, ConsecutiveBreaches: 2, AlertCap: 3,
		},
	}
	st := &targetState{initialized: true}
	t0 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	healthy := ProbeResult{Success: true, AvgMs: floatPtr(12.0), JitterMs: floatPtr(1.0), PacketLoss: 0}
	highRTT := ProbeResult{Success: true, AvgMs: floatPtr(180.0), JitterMs: floatPtr(5.0), PacketLoss: 0}

	// 10 consecutive high-latency probes (5 breach cycles of 2) -> must cap at 3 alerts!
	for i := 0; i < 10; i++ {
		evaluateAndAlert(cfg, st, highRTT, t0.Add(time.Duration(i)*time.Minute))
	}
	if len(alerts) != 3 {
		t.Fatalf("expected exactly 3 alerts for alert_cap=3, got %d: %v", len(alerts), alerts)
	}
	if !strings.Contains(alerts[0], "Alert 1/3") || !strings.Contains(alerts[2], "Alert 3/3") || !strings.Contains(alerts[2], "cap reached") {
		t.Fatalf("unexpected alert cap labels: %v", alerts)
	}

	// Recover (2 clean probes) -> fires RECOVERED and resets cap
	evaluateAndAlert(cfg, st, healthy, t0.Add(11*time.Minute))
	evaluateAndAlert(cfg, st, healthy, t0.Add(12*time.Minute))
	if len(alerts) != 4 || !strings.Contains(alerts[3], "RECOVERED") {
		t.Fatalf("expected RECOVERED alert, got %v", alerts)
	}

	// Next incident fires fresh Alert 1/3
	evaluateAndAlert(cfg, st, highRTT, t0.Add(13*time.Minute))
	evaluateAndAlert(cfg, st, highRTT, t0.Add(14*time.Minute))
	if len(alerts) != 5 || !strings.Contains(alerts[4], "Alert 1/3") {
		t.Fatalf("expected fresh Alert 1/3 on new incident, got %v", alerts)
	}
}
