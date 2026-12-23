package pingmon

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/notify"
)

func setupAlertTestDB(t *testing.T) *[]string {
	t.Helper()
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	var alerts []string
	notify.SetTestHook(func(msg string) {
		alerts = append(alerts, msg)
	})
	t.Cleanup(func() {
		notify.SetTestHook(nil)
		mu.Lock()
		states = map[int64]*monitorState{}
		groupOutages = map[int64]*groupOutageState{}
		mu.Unlock()
		db.Close()
	})
	return &alerts
}

func TestPingAndDockerOfflineAndRecoveryAlerts(t *testing.T) {
	alerts := setupAlertTestDB(t)

	_, err := db.DB.Exec(`INSERT INTO ping_monitors (id, name, host, monitor_type, retries, notify, enabled) VALUES (1, 'Core Router', '10.0.0.1', 'ping', 1, 1, 1)`)
	if err != nil {
		t.Fatal(err)
	}

	m := monitor{ID: 1, Name: "Core Router", Host: "10.0.0.1", MonitorType: TypePing, Retries: 1, Notify: true, AlertCap: 1}
	st := &monitorState{lastStatus: statusUnknown, lastImportant: statusUnknown, initialized: true}
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	// 1. Initial UP check -> should NOT alert
	processCheckResult(m, st, 2.5, "Reply in 2.50 ms", nil, t0)
	if len(*alerts) != 0 {
		t.Fatalf("expected 0 alerts on initial UP, got %v", *alerts)
	}

	// 2. First failure -> Pending (within retry budget of 1), no alert yet
	processCheckResult(m, st, 0, "host unreachable", errors.New("host unreachable"), t0.Add(time.Minute))
	if len(*alerts) != 0 {
		t.Fatalf("expected 0 alerts while pending, got %v", *alerts)
	}

	// 3. Second failure -> Confirmed DOWN -> OFFLINE alert
	processCheckResult(m, st, 0, "host unreachable", errors.New("host unreachable"), t0.Add(2*time.Minute))
	if len(*alerts) != 1 || !strings.Contains((*alerts)[0], "OFFLINE") {
		t.Fatalf("expected OFFLINE alert, got %v", *alerts)
	}

	// 4. Stays DOWN -> no duplicate alert
	processCheckResult(m, st, 0, "host unreachable", errors.New("host unreachable"), t0.Add(3*time.Minute))
	if len(*alerts) != 1 {
		t.Fatalf("expected no duplicate OFFLINE alert, got %d", len(*alerts))
	}

	// 5. Comes back UP -> BACK ONLINE recovery alert with downtime + UTC time
	processCheckResult(m, st, 3.1, "Reply in 3.10 ms", nil, t0.Add(5*time.Minute))
	if len(*alerts) != 2 || !strings.Contains((*alerts)[1], "BACK ONLINE") || !strings.Contains((*alerts)[1], "Downtime: 3m 0s") || !strings.Contains((*alerts)[1], "UTC") {
		t.Fatalf("expected BACK ONLINE recovery alert with downtime and UTC time, got %v", *alerts)
	}
}

func TestGroupOutagePersistsAcrossRestartAndRecovers(t *testing.T) {
	alerts := setupAlertTestDB(t)

	_, _ = db.DB.Exec(`INSERT INTO ping_groups (id, name, alert_mode) VALUES (1, 'Branch Office', 'outage_only')`)
	_, _ = db.DB.Exec(`INSERT INTO ping_monitors (id, name, host, group_id, retries, notify, enabled) VALUES (1, 'Switch A', '10.1.0.1', 1, 0, 1, 1)`)
	_, _ = db.DB.Exec(`INSERT INTO ping_monitors (id, name, host, group_id, retries, notify, enabled) VALUES (2, 'Switch B', '10.1.0.2', 1, 0, 1, 1)`)

	m1 := monitor{ID: 1, Name: "Switch A", Host: "10.1.0.1", MonitorType: TypePing, GroupID: sql.NullInt64{Int64: 1, Valid: true}, GroupName: "Branch Office", GroupAlertMode: GroupAlertOutageOnly, GroupAlertCap: 1, IntervalSec: 60, Retries: 0, Notify: true, AlertCap: 1}
	m2 := monitor{ID: 2, Name: "Switch B", Host: "10.1.0.2", MonitorType: TypePing, GroupID: sql.NullInt64{Int64: 1, Valid: true}, GroupName: "Branch Office", GroupAlertMode: GroupAlertOutageOnly, GroupAlertCap: 1, IntervalSec: 60, Retries: 0, Notify: true, AlertCap: 1}
	st1 := &monitorState{lastStatus: statusUnknown, lastImportant: statusUnknown, initialized: true}
	st2 := &monitorState{lastStatus: statusUnknown, lastImportant: statusUnknown, initialized: true}
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	// Both initially UP
	processCheckResult(m1, st1, 1.0, "ok", nil, t0)
	processCheckResult(m2, st2, 1.0, "ok", nil, t0)
	if len(*alerts) != 0 {
		t.Fatalf("expected 0 alerts when healthy, got %v", *alerts)
	}

	// Only Switch A goes down -> no group outage yet
	processCheckResult(m1, st1, 0, "timeout", errors.New("timeout"), t0.Add(time.Minute))
	if len(*alerts) != 0 {
		t.Fatalf("expected 0 alerts on partial outage, got %v", *alerts)
	}

	// Switch B also goes down -> ALL 2/2 offline -> Group Outage alert fires!
	processCheckResult(m2, st2, 0, "timeout", errors.New("timeout"), t0.Add(2*time.Minute))
	if len(*alerts) != 1 || !strings.Contains((*alerts)[0], "Group Outage — OFFLINE") {
		t.Fatalf("expected Group Outage alert, got %v", *alerts)
	}

	// Simulate server restart / monitor edit wiping in-memory groupOutages map!
	ResetGroupState(1)

	// Switch A recovers -> MUST restore persisted in_outage from DB and fire Group Recovered!
	processCheckResult(m1, st1, 1.2, "ok", nil, t0.Add(6*time.Minute))
	if len(*alerts) != 2 || !strings.Contains((*alerts)[1], "Group Outage — RECOVERED") || !strings.Contains((*alerts)[1], "Outage Duration: 4m 0s") {
		t.Fatalf("expected Group Recovered alert after restart, got %v", *alerts)
	}
}

func TestAlertCapLimitsNotificationsUntilRecovery(t *testing.T) {
	alerts := setupAlertTestDB(t)

	_, err := db.DB.Exec(`INSERT INTO ping_monitors (id, name, host, monitor_type, retries, notify, alert_cap, enabled) VALUES (1, 'Lab Switch', '10.0.0.50', 'ping', 0, 1, 3, 1)`)
	if err != nil {
		t.Fatal(err)
	}

	m := monitor{ID: 1, Name: "Lab Switch", Host: "10.0.0.50", MonitorType: TypePing, Retries: 0, Notify: true, AlertCap: 3}
	st := &monitorState{lastStatus: statusUnknown, lastImportant: statusUnknown, initialized: true}
	t0 := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	// Initial UP -> 0 alerts
	processCheckResult(m, st, 2.0, "ok", nil, t0)
	// 5 consecutive DOWN checks -> must fire exactly 3 times (Alert 1/3, 2/3, 3/3) and then mute!
	for i := 1; i <= 5; i++ {
		processCheckResult(m, st, 0, "timeout", errors.New("timeout"), t0.Add(time.Duration(i)*time.Minute))
	}
	if len(*alerts) != 3 {
		t.Fatalf("expected exactly 3 alerts for alert_cap=3 across 5 down checks, got %d: %v", len(*alerts), *alerts)
	}
	if !strings.Contains((*alerts)[0], "Alert 1/3") || !strings.Contains((*alerts)[1], "Alert 2/3") || !strings.Contains((*alerts)[2], "Alert 3/3") || !strings.Contains((*alerts)[2], "cap reached") {
		t.Fatalf("unexpected alert cap formatting: %v", *alerts)
	}

	// Comes back online -> Recovery alert fires and resets counter
	processCheckResult(m, st, 1.8, "ok", nil, t0.Add(6*time.Minute))
	if len(*alerts) != 4 || !strings.Contains((*alerts)[3], "BACK ONLINE") {
		t.Fatalf("expected BACK ONLINE recovery alert, got %v", *alerts)
	}

	// Next outage starts fresh at Alert 1/3
	processCheckResult(m, st, 0, "timeout", errors.New("timeout"), t0.Add(7*time.Minute))
	if len(*alerts) != 5 || !strings.Contains((*alerts)[4], "Alert 1/3") {
		t.Fatalf("expected fresh Alert 1/3 on next outage, got %v", *alerts)
	}
}
