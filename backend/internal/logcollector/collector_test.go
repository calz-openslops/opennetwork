package logcollector

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"opennetwork/internal/db"
)

func TestVendorSyslogParsers(t *testing.T) {
	// 1. MikroTik firewall drop
	mkRaw := `<132>firewall,info forward: in:vlan-students out:ether1-wan, connection-state:new src-mac a4:83:e7:2b:11:9c, proto TCP (SYN), 192.168.88.45:54321->142.250.190.78:443, len 60 [policy-drop]`
	mk := ParseSyslogMessage(mkRaw, "192.168.88.1", ProtoSyslogUDP, nil)
	if mk.Vendor != VendorMikroTik || mk.Category != "firewall" || mk.Action != "drop" {
		t.Fatalf("unexpected MikroTik parse: vendor=%s cat=%s action=%s", mk.Vendor, mk.Category, mk.Action)
	}
	if mk.SrcIP != "192.168.88.45" || mk.SrcPort != 54321 || mk.DstIP != "142.250.190.78" || mk.DstPort != 443 || mk.NetProto != "TCP" || mk.MACAddress != "a4:83:e7:2b:11:9c" {
		t.Fatalf("unexpected MikroTik network fields: %+v", mk)
	}

	// 2. MikroTik DHCP assigned (also test default raw RouterOS format without <PRI> and with identity prefix)
	dhcpRaw := `<134>dhcp,info dhcp1 assigned 192.168.88.99 for AA:BB:CC:DD:EE:FF`
	dh := ParseSyslogMessage(dhcpRaw, "192.168.88.1", ProtoSyslogUDP, nil)
	if dh.Category != "dhcp" || dh.Action != "assigned" || dh.SrcIP != "192.168.88.99" || dh.MACAddress != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("unexpected MikroTik DHCP parse: %+v", dh)
	}

	rawRosV7 := `CoreRouter system,info,account user admin logged in from 192.168.88.10 via ssh`
	ros7 := ParseSyslogMessage(rawRosV7, "192.168.88.1", ProtoSyslogUDP, nil)
	if ros7.Vendor != VendorMikroTik || ros7.Category != "auth" || ros7.Action != "login" || ros7.Username != "admin" || ros7.SrcIP != "192.168.88.10" || ros7.SourceName != "CoreRouter" {
		t.Fatalf("unexpected RouterOS v7 raw format parse: %+v", ros7)
	}

	// 3. FortiGate WebFilter UTM block
	fgRaw := `<188>date=2026-12-21 time=07:30:01 devname="FG-School-Core" devid="FGT60F123" logid="0316013056" type="utm" subtype="webfilter" level="warning" vd="root" srcip=10.20.30.45 srcport=52110 dstip=1.1.1.1 dstport=443 proto=6 action="blocked" policyid=12 service="HTTPS" user="student01" srcmac="aa:bb:cc:dd:ee:ff" hostname="youtube.com" app="YouTube" msg="URL belongs to a denied category"`
	fg := ParseSyslogMessage(fgRaw, "10.20.0.1", ProtoSyslogUDP, nil)
	if fg.Vendor != VendorFortiGate || fg.Category != "utm" || fg.Action != "blocked" || fg.Severity != "warning" {
		t.Fatalf("unexpected FortiGate parse: vendor=%s cat=%s action=%s sev=%s", fg.Vendor, fg.Category, fg.Action, fg.Severity)
	}
	if fg.SrcIP != "10.20.30.45" || fg.DstIP != "1.1.1.1" || fg.DstPort != 443 || fg.NetProto != "TCP" || fg.Username != "student01" || fg.Hostname != "youtube.com" {
		t.Fatalf("unexpected FortiGate fields: %+v", fg)
	}

	// 4. UniFi Gateway iptables block
	ufRaw := `<132>UniFi-UDM kernel: [LAN_IN-2001-D] IN=br20 OUT=eth8 MAC=a4:83:e7:2b:11:9c SRC=192.168.20.88 DST=185.220.101.4 PROTO=TCP SPT=54901 DPT=9001`
	uf := ParseSyslogMessage(ufRaw, "192.168.1.1", ProtoSyslogUDP, nil)
	if uf.Vendor != VendorUniFiOS || uf.Category != "firewall" || uf.Action != "drop" || uf.SrcIP != "192.168.20.88" || uf.DstPort != 9001 {
		t.Fatalf("unexpected UniFi parse: %+v", uf)
	}
}

func TestUniFiOSAndDockerControllersAndDedup(t *testing.T) {
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	defer db.Close()

	mockHandler := func(isOS bool) http.Handler {
		prefix := "/api/s/default"
		loginPath := "/api/login"
		if isOS {
			prefix = "/proxy/network/api/s/default"
			loginPath = "/api/auth/login"
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case loginPath:
				w.Header().Set("X-CSRF-Token", "csrf-123")
				http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: "ok"})
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"meta":{"rc":"ok"}}`))
			case prefix + "/stat/sta":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"meta": map[string]string{"rc": "ok"},
					"data": []map[string]any{
						{"mac": "aa:bb:cc:dd:ee:01", "ip": "192.168.10.55", "hostname": "student-laptop-01"},
					},
				})
			case prefix + "/stat/event":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"meta": map[string]string{"rc": "ok"},
					"data": []map[string]any{
						{
							"_id":       "ev-1001",
							"key":       "EVT_WU_Connected",
							"subsystem": "wlan",
							"user":      "aa:bb:cc:dd:ee:01",
							"ssid":      "Campus-WiFi",
							"msg":       "Client connected to Campus-WiFi",
							"time":      1766300000000.0,
						},
					},
				})
			case prefix + "/stat/alarm":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"meta": map[string]string{"rc": "ok"},
					"data": []map[string]any{
						{
							"_id":       "al-2001",
							"key":       "EVT_IPS_IpsAlert",
							"subsystem": "wan",
							"src_ip":    "192.168.10.55",
							"dst_ip":    "198.51.100.9",
							"msg":       "IPS Threat Detected: P2P Policy Violation",
							"time":      1766300060000.0,
						},
					},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
	}

	// Test UniFi OS (Cloud Key / UniFi App)
	osSrv := httptest.NewTLSServer(mockHandler(true))
	defer osSrv.Close()

	var srcOSID int64
	err := db.DB.QueryRow(`INSERT INTO log_sources (name, vendor, ingest_mode, api_url, api_site, api_username, api_password) VALUES ('CloudKey Gen2', 'unifi_os', 'api', ?, 'default', 'admin', 'secret') RETURNING id`, osSrv.URL).Scan(&srcOSID)
	if err != nil {
		t.Fatal(err)
	}
	osSrc := LogSource{ID: srcOSID, Name: "CloudKey Gen2", Vendor: VendorUniFiOS, APIURL: osSrv.URL, APISite: "default", APIUsername: "admin", APIPassword: "secret", TLSSkipVerify: true}
	resOS := TestUniFiConnection(context.Background(), osSrc)
	if !resOS.OK || resOS.EventsCount != 1 || resOS.AlarmsCount != 1 || resOS.ActiveClients != 1 {
		t.Fatalf("UniFi OS test failed: %+v", resOS)
	}

	entries, err := PollUniFiSource(context.Background(), osSrc)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 UniFi OS entries, got %d (err=%v)", len(entries), err)
	}
	// Verify MAC -> IP enrichment from /stat/sta
	if entries[0].SrcIP != "192.168.10.55" {
		t.Fatalf("expected MAC->IP enrichment 192.168.10.55, got %q", entries[0].SrcIP)
	}

	// Persist twice -> deduplication must keep exactly 2 rows!
	if err := PersistBatch(entries); err != nil {
		t.Fatal(err)
	}
	if err := PersistBatch(entries); err != nil {
		t.Fatal(err)
	}
	var cnt int
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM router_logs WHERE source_id = ?`, srcOSID).Scan(&cnt)
	if cnt != 2 {
		t.Fatalf("expected 2 deduplicated UniFi logs, got %d", cnt)
	}

	// Test Local Docker UniFi Controller
	dkSrv := httptest.NewTLSServer(mockHandler(false))
	defer dkSrv.Close()
	dkSrc := LogSource{ID: 99, Name: "Docker UniFi", Vendor: VendorUniFiDocker, APIURL: dkSrv.URL, APISite: "default", APIUsername: "admin", APIPassword: "secret", TLSSkipVerify: true}
	resDK := TestUniFiConnection(context.Background(), dkSrc)
	if !resDK.OK || resDK.EventsCount != 1 {
		t.Fatalf("UniFi Docker controller test failed: %+v", resDK)
	}
}
