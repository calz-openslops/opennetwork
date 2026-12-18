// Package snmpclient builds configured gosnmp.GoSNMP agents for SNMP v2c and v3
// and provides connection testing helpers shared by the API and background poller.
package snmpclient

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

// Config holds the connection parameters for an SNMP target.
type Config struct {
	IP              string
	Port            int
	Version         string // "v2c" or "v3"
	Community       string // v2c community string
	V3SecurityLevel string // "noAuthNoPriv" | "authNoPriv" | "authPriv"
	V3Username      string
	V3AuthProtocol  string // "MD5" | "SHA" | "SHA224" | "SHA256" | "SHA384" | "SHA512"
	V3AuthPassword  string
	V3PrivProtocol  string // "DES" | "AES" | "AES192" | "AES256"
	V3PrivPassword  string
}

// Normalize fills sensible defaults and trims whitespace.
func (c *Config) Normalize() {
	c.IP = strings.TrimSpace(c.IP)
	c.Community = strings.TrimSpace(c.Community)
	c.V3Username = strings.TrimSpace(c.V3Username)

	if c.Port <= 0 || c.Port > 65535 {
		c.Port = 161
	}

	v := strings.ToLower(strings.TrimSpace(c.Version))
	switch v {
	case "v3", "3":
		c.Version = "v3"
	default:
		// Backward-compatibility: if someone passes legacy "v3:user" via API
		if strings.HasPrefix(c.Community, "v3:") {
			c.Version = "v3"
			c.V3Username = strings.TrimSpace(strings.TrimPrefix(c.Community, "v3:"))
			c.Community = ""
			if c.V3SecurityLevel == "" {
				c.V3SecurityLevel = "noAuthNoPriv"
			}
		} else {
			c.Version = "v2c"
		}
	}

	switch strings.ToLower(strings.TrimSpace(c.V3SecurityLevel)) {
	case "authnopriv":
		c.V3SecurityLevel = "authNoPriv"
	case "authpriv":
		c.V3SecurityLevel = "authPriv"
	default:
		c.V3SecurityLevel = "noAuthNoPriv"
	}

	c.V3AuthProtocol = strings.ToUpper(strings.TrimSpace(c.V3AuthProtocol))
	if c.V3AuthProtocol == "" {
		c.V3AuthProtocol = "SHA"
	}

	c.V3PrivProtocol = strings.ToUpper(strings.TrimSpace(c.V3PrivProtocol))
	if c.V3PrivProtocol == "" {
		c.V3PrivProtocol = "AES"
	}
}

// Validate checks that required fields for the chosen SNMP version are present.
func (c Config) Validate() error {
	c.Normalize()
	if c.IP == "" {
		return errors.New("IP address or hostname is required")
	}
	if c.Version == "v2c" {
		if c.Community == "" {
			return errors.New("SNMP v2c community string is required")
		}
		return nil
	}

	// SNMP v3 validation
	if c.V3Username == "" {
		return errors.New("SNMP v3 username is required")
	}
	if c.V3SecurityLevel == "authNoPriv" || c.V3SecurityLevel == "authPriv" {
		if _, err := parseAuthProtocol(c.V3AuthProtocol); err != nil {
			return err
		}
		if c.V3AuthPassword == "" {
			return errors.New("SNMP v3 authentication password is required")
		}
	}
	if c.V3SecurityLevel == "authPriv" {
		if _, err := parsePrivProtocol(c.V3PrivProtocol); err != nil {
			return err
		}
		if c.V3PrivPassword == "" {
			return errors.New("SNMP v3 privacy password is required")
		}
	}
	return nil
}

// Build constructs an unconnected gosnmp.GoSNMP agent ready for Connect().
func Build(cfg Config, timeout time.Duration, retries int) (*gosnmp.GoSNMP, error) {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	agent := &gosnmp.GoSNMP{
		Target:         cfg.IP,
		Port:           uint16(cfg.Port),
		Timeout:        timeout,
		Retries:        retries,
		MaxRepetitions: 10,
	}

	if cfg.Version == "v2c" {
		agent.Version = gosnmp.Version2c
		agent.Community = cfg.Community
		return agent, nil
	}

	agent.Version = gosnmp.Version3
	agent.SecurityModel = gosnmp.UserSecurityModel
	usm := &gosnmp.UsmSecurityParameters{
		UserName: cfg.V3Username,
	}

	switch cfg.V3SecurityLevel {
	case "authNoPriv":
		authProto, err := parseAuthProtocol(cfg.V3AuthProtocol)
		if err != nil {
			return nil, err
		}
		agent.MsgFlags = gosnmp.AuthNoPriv
		usm.AuthenticationProtocol = authProto
		usm.AuthenticationPassphrase = cfg.V3AuthPassword
	case "authPriv":
		authProto, err := parseAuthProtocol(cfg.V3AuthProtocol)
		if err != nil {
			return nil, err
		}
		privProto, err := parsePrivProtocol(cfg.V3PrivProtocol)
		if err != nil {
			return nil, err
		}
		agent.MsgFlags = gosnmp.AuthPriv
		usm.AuthenticationProtocol = authProto
		usm.AuthenticationPassphrase = cfg.V3AuthPassword
		usm.PrivacyProtocol = privProto
		usm.PrivacyPassphrase = cfg.V3PrivPassword
	default:
		agent.MsgFlags = gosnmp.NoAuthNoPriv
	}

	agent.SecurityParameters = usm
	return agent, nil
}

// TestConnection connects to the target and fetches sysName.0, sysDescr.0,
// and sysObjectID.0 to verify reachability and SNMP v2c / v3 credentials end-to-end.
func TestConnection(cfg Config) (sysName string, sysDescr string, sysObjectID string, err error) {
	agent, err := Build(cfg, 4*time.Second, 1)
	if err != nil {
		return "", "", "", err
	}
	if err := agent.Connect(); err != nil {
		return "", "", "", fmt.Errorf("connect failed: %w", err)
	}
	defer agent.Conn.Close()

	// sysName.0, sysDescr.0, sysObjectID.0
	pkt, err := agent.Get([]string{
		".1.3.6.1.2.1.1.5.0",
		".1.3.6.1.2.1.1.1.0",
		".1.3.6.1.2.1.1.2.0",
	})
	if err != nil {
		return "", "", "", fmt.Errorf("SNMP query failed: %w", err)
	}
	if pkt.Error != gosnmp.NoError {
		return "", "", "", fmt.Errorf("SNMP error: %s", pkt.Error.String())
	}

	for _, pdu := range pkt.Variables {
		val := pduToString(pdu)
		oid := strings.TrimPrefix(pdu.Name, ".")
		switch oid {
		case "1.3.6.1.2.1.1.5.0":
			sysName = val
		case "1.3.6.1.2.1.1.1.0":
			sysDescr = val
		case "1.3.6.1.2.1.1.2.0":
			sysObjectID = val
		}
	}
	return sysName, sysDescr, sysObjectID, nil
}

func pduToString(pdu gosnmp.SnmpPDU) string {
	switch pdu.Type {
	case gosnmp.OctetString:
		if b, ok := pdu.Value.([]byte); ok {
			return strings.TrimSpace(string(b))
		}
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.Null:
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", pdu.Value))
}

func parseAuthProtocol(proto string) (gosnmp.SnmpV3AuthProtocol, error) {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "MD5":
		return gosnmp.MD5, nil
	case "SHA", "SHA1":
		return gosnmp.SHA, nil
	case "SHA224":
		return gosnmp.SHA224, nil
	case "SHA256":
		return gosnmp.SHA256, nil
	case "SHA384":
		return gosnmp.SHA384, nil
	case "SHA512":
		return gosnmp.SHA512, nil
	default:
		return gosnmp.NoAuth, fmt.Errorf("unsupported SNMP v3 auth protocol: %s", proto)
	}
}

func parsePrivProtocol(proto string) (gosnmp.SnmpV3PrivProtocol, error) {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "DES":
		return gosnmp.DES, nil
	case "AES", "AES128":
		return gosnmp.AES, nil
	case "AES192":
		return gosnmp.AES192, nil
	case "AES256":
		return gosnmp.AES256, nil
	default:
		return gosnmp.NoPriv, fmt.Errorf("unsupported SNMP v3 privacy protocol: %s", proto)
	}
}
