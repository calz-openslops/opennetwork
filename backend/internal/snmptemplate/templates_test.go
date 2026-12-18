package snmptemplate

import "testing"

func TestDetectTemplates(t *testing.T) {
	cases := []struct {
		oid   string
		descr string
		want  string
	}{
		{".1.3.6.1.4.1.14988.1", "RouterOS RB5009UG+S+", "mikrotik"},
		{".1.3.6.1.4.1.12356.101.1.601", "FortiGate-60F", "fortigate"},
		{".1.3.6.1.4.1.9.1.1745", "Cisco IOS Software, C2960X", "cisco"},
		{".1.3.6.1.4.1.41112.1.6", "UAP-AC-Pro", "unifi"},
		{".1.3.6.1.4.1.8072.3.2.10", "Linux UniFi U6-Pro 5.4.0", "unifi"},
		{".1.3.6.1.4.1.4881.1.1.10.1.132", "Ruijie 10G Switch RG-S2910", "ruijie"},
		{".1.3.6.1.4.1.11863.5.1.1", "TL-SG3428 JetStream 24-Port", "tplink"},
		{".1.3.6.1.4.1.99999.1", "Custom Linux Appliance", "generic"},
	}

	for _, tc := range cases {
		got := Detect(tc.oid, tc.descr)
		if got != tc.want {
			t.Errorf("Detect(%q, %q) = %q, want %q", tc.oid, tc.descr, got, tc.want)
		}
	}
}

func TestParseLeadingFloat(t *testing.T) {
	v, err := parseLeadingFloat("43.5 C")
	if err != nil || v != 43.5 {
		t.Fatalf("got (%v, %v), want (43.5, nil)", v, err)
	}
	if _, err := parseLeadingFloat("OK"); err == nil {
		t.Fatalf("expected error for non-numeric value")
	}
}
