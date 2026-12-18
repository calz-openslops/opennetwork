package snmpclient

import (
	"testing"
	"time"

	"github.com/gosnmp/gosnmp"
)

func TestBuildSNMPv2c(t *testing.T) {
	agent, err := Build(Config{
		IP:        "192.168.1.1",
		Version:   "v2c",
		Community: "public",
	}, 2*time.Second, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if agent.Version != gosnmp.Version2c || agent.Community != "public" || agent.Port != 161 {
		t.Fatalf("unexpected v2c agent: version=%v community=%q port=%d", agent.Version, agent.Community, agent.Port)
	}
}

func TestBuildLegacyV3PrefixNormalization(t *testing.T) {
	agent, err := Build(Config{
		IP:        "10.0.0.1",
		Community: "v3:netops",
	}, 2*time.Second, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if agent.Version != gosnmp.Version3 || agent.MsgFlags != gosnmp.NoAuthNoPriv {
		t.Fatalf("expected v3 noAuthNoPriv, got version=%v flags=%v", agent.Version, agent.MsgFlags)
	}
	usm, ok := agent.SecurityParameters.(*gosnmp.UsmSecurityParameters)
	if !ok || usm.UserName != "netops" {
		t.Fatalf("unexpected USM params: %+v", agent.SecurityParameters)
	}
}

func TestBuildSNMPv3Levels(t *testing.T) {
	cases := []struct {
		name      string
		cfg       Config
		wantFlags gosnmp.SnmpV3MsgFlags
		wantAuth  gosnmp.SnmpV3AuthProtocol
		wantPriv  gosnmp.SnmpV3PrivProtocol
		wantErr   bool
	}{
		{
			name: "v3 noAuthNoPriv",
			cfg: Config{
				IP: "10.0.0.2", Port: 1161, Version: "v3",
				V3SecurityLevel: "noAuthNoPriv", V3Username: "rouser",
			},
			wantFlags: gosnmp.NoAuthNoPriv,
		},
		{
			name: "v3 authNoPriv SHA256",
			cfg: Config{
				IP: "10.0.0.2", Version: "v3",
				V3SecurityLevel: "authNoPriv", V3Username: "rouser",
				V3AuthProtocol: "SHA256", V3AuthPassword: "secretpassword",
			},
			wantFlags: gosnmp.AuthNoPriv, wantAuth: gosnmp.SHA256,
		},
		{
			name: "v3 authPriv SHA512 AES256",
			cfg: Config{
				IP: "10.0.0.2", Version: "v3",
				V3SecurityLevel: "authPriv", V3Username: "rouser",
				V3AuthProtocol: "SHA512", V3AuthPassword: "authpassword",
				V3PrivProtocol: "AES256", V3PrivPassword: "privpassword",
			},
			wantFlags: gosnmp.AuthPriv, wantAuth: gosnmp.SHA512, wantPriv: gosnmp.AES256,
		},
		{
			name: "v3 authPriv missing priv password",
			cfg: Config{
				IP: "10.0.0.2", Version: "v3",
				V3SecurityLevel: "authPriv", V3Username: "rouser",
				V3AuthProtocol: "SHA", V3AuthPassword: "authpassword",
			},
			wantErr: true,
		},
		{
			name: "v3 missing username",
			cfg: Config{
				IP: "10.0.0.2", Version: "v3", V3SecurityLevel: "noAuthNoPriv",
			},
			wantErr: true,
		},
		{
			name:    "v2c missing community",
			cfg:     Config{IP: "10.0.0.2", Version: "v2c"},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			agent, err := Build(tc.cfg, 2*time.Second, 1)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if agent.Version != gosnmp.Version3 || agent.MsgFlags != tc.wantFlags {
				t.Fatalf("got version=%v flags=%v, want v3/%v", agent.Version, agent.MsgFlags, tc.wantFlags)
			}
			usm := agent.SecurityParameters.(*gosnmp.UsmSecurityParameters)
			if tc.wantAuth != 0 && usm.AuthenticationProtocol != tc.wantAuth {
				t.Fatalf("got auth=%v, want %v", usm.AuthenticationProtocol, tc.wantAuth)
			}
			if tc.wantPriv != 0 && usm.PrivacyProtocol != tc.wantPriv {
				t.Fatalf("got priv=%v, want %v", usm.PrivacyProtocol, tc.wantPriv)
			}
		})
	}
}
