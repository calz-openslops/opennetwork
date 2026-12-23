package poller

import (
	"strings"
	"testing"
	"time"
)

func TestBandwidthAlertCapAndRecoveryReset(t *testing.T) {
	rule := evalRule{
		alertThresh: 100,
		alertDur:    2,
		alertTpl:    "ALERT [DEVICE] [PORT] [SPEED] Mbps",
		recovThresh: 50,
		recovDur:    2,
		recovTpl:    "RECOVERY [DEVICE] [PORT] [SPEED] Mbps",
		alertCap:    3,
	}
	st := &ruleState{}
	t0 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	// Start breaching at t0 -> no alert yet (needs 2m)
	if msg := evaluateRuleState(rule, st, 150, "Core", "ether1", t0); msg != "" {
		t.Fatalf("expected no alert at t0, got %q", msg)
	}
	// t0+2m -> Alert 1/3
	msg1 := evaluateRuleState(rule, st, 155, "Core", "ether1", t0.Add(2*time.Minute))
	if !strings.Contains(msg1, "ALERT Core ether1") || !strings.Contains(msg1, "Alert 1/3") {
		t.Fatalf("expected Alert 1/3, got %q", msg1)
	}
	// t0+3m -> within repeat window -> silent
	if msg := evaluateRuleState(rule, st, 160, "Core", "ether1", t0.Add(3*time.Minute)); msg != "" {
		t.Fatalf("expected no alert before repeat window, got %q", msg)
	}
	// t0+4m -> Alert 2/3
	msg2 := evaluateRuleState(rule, st, 165, "Core", "ether1", t0.Add(4*time.Minute))
	if !strings.Contains(msg2, "Alert 2/3") {
		t.Fatalf("expected Alert 2/3, got %q", msg2)
	}
	// t0+6m -> Alert 3/3 (cap reached)
	msg3 := evaluateRuleState(rule, st, 170, "Core", "ether1", t0.Add(6*time.Minute))
	if !strings.Contains(msg3, "Alert 3/3") || !strings.Contains(msg3, "cap reached") {
		t.Fatalf("expected Alert 3/3 cap reached, got %q", msg3)
	}
	// t0+8m & t0+10m -> MUST stay silent because cap of 3 is reached!
	if msg := evaluateRuleState(rule, st, 175, "Core", "ether1", t0.Add(8*time.Minute)); msg != "" {
		t.Fatalf("expected silent after cap reached, got %q", msg)
	}
	if msg := evaluateRuleState(rule, st, 180, "Core", "ether1", t0.Add(10*time.Minute)); msg != "" {
		t.Fatalf("expected silent after cap reached, got %q", msg)
	}

	// Drops below recovery threshold for 2m -> Recovery fires & resets alert cap
	if msg := evaluateRuleState(rule, st, 20, "Core", "ether1", t0.Add(12*time.Minute)); msg != "" {
		t.Fatalf("expected recovery wait at t0+12m, got %q", msg)
	}
	rec := evaluateRuleState(rule, st, 18, "Core", "ether1", t0.Add(14*time.Minute))
	if !strings.Contains(rec, "RECOVERY Core ether1") {
		t.Fatalf("expected RECOVERY alert, got %q", rec)
	}
	if st.alertsSent != 0 || st.isAlerting {
		t.Fatalf("expected state reset after recovery, got isAlerting=%v alertsSent=%d", st.isAlerting, st.alertsSent)
	}

	// Next breach starts fresh at Alert 1/3 again
	_ = evaluateRuleState(rule, st, 140, "Core", "ether1", t0.Add(20*time.Minute))
	nextMsg := evaluateRuleState(rule, st, 145, "Core", "ether1", t0.Add(22*time.Minute))
	if !strings.Contains(nextMsg, "Alert 1/3") {
		t.Fatalf("expected fresh Alert 1/3 after recovery, got %q", nextMsg)
	}
}
