package logcollector

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	priRe          = regexp.MustCompile(`^<(\d{1,3})>`)
	rfc3164HdrRe   = regexp.MustCompile(`^([A-Z][a-z]{2}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+([^\s:]+)\s+(.*)$`)
	rfc5424HdrRe   = regexp.MustCompile(`^1\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(?:-|\[[^\]]*\])\s*(.*)$`)
	macRe          = regexp.MustCompile(`(?i)\b([0-9a-f]{2}(?::[0-9a-f]{2}){5})\b`)
	ipPortArrowRe  = regexp.MustCompile(`(\d{1,3}(?:\.\d{1,3}){3})(?::(\d+))?\s*->\s*(\d{1,3}(?:\.\d{1,3}){3})(?::(\d+))?`)
	mkProtoRe      = regexp.MustCompile(`(?i)\bproto\s+([A-Z0-9-]+)`)
	mkInOutRe      = regexp.MustCompile(`\bin:([^\s,]+)\s+out:([^\s,]+)`)
	mkDhcpRe       = regexp.MustCompile(`(?i)(assigned|deassigned)\s+(\d{1,3}(?:\.\d{1,3}){3})\s+(?:for|from|to)\s+([0-9a-f:]{17})`)
	mkLoginRe      = regexp.MustCompile(`(?i)(?:user\s+(\S+)\s+logged\s+(in|out)|login\s+failure\s+for\s+user\s+(\S+))\s+(?:from\s+(\d{1,3}(?:\.\d{1,3}){3}))?(?:\s+via\s+(\S+))?`)
	kvTokenRe      = regexp.MustCompile(`([A-Za-z0-9_.-]+)=("(?:\\.|[^"])*"|\S+)`)
	ipv4Re         = regexp.MustCompile(`\b(\d{1,3}(?:\.\d{1,3}){3})\b`)
	unifiIptableRe   = regexp.MustCompile(`\b(SRC|DST|SPT|DPT|PROTO|IN|OUT|MAC)=([^\s]+)`)
	mkTopicsPrefixRe = regexp.MustCompile(`(?i)^([a-z0-9_-]+(?:,[a-z0-9_-]+)*)(?::)?\s+(.*)$`)
	mkKnownTopics    = map[string]bool{
		"firewall": true, "dhcp": true, "system": true, "wireless": true, "wifi": true,
		"caps": true, "interface": true, "hotspot": true, "pppoe": true, "dns": true,
		"ipsec": true, "l2tp": true, "wireguard": true, "ovpn": true, "route": true,
		"bridge": true, "script": true, "account": true, "critical": true, "error": true,
		"warning": true, "info": true, "debug": true, "web-proxy": true, "health": true,
	}
)

func syslogSeverityName(sev int) string {
	switch sev {
	case 0:
		return "emerg"
	case 1:
		return "alert"
	case 2:
		return "crit"
	case 3:
		return "error"
	case 4:
		return "warning"
	case 5:
		return "notice"
	case 6:
		return "info"
	case 7:
		return "debug"
	default:
		return "info"
	}
}

func normalizeSeverity(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "emerg", "emergency":
		return "emerg"
	case "alert":
		return "alert"
	case "crit", "critical":
		return "crit"
	case "err", "error":
		return "error"
	case "warn", "warning":
		return "warning"
	case "notice", "information":
		return "notice"
	case "debug":
		return "debug"
	default:
		return "info"
	}
}

func protoNumberName(raw string) string {
	switch strings.TrimSpace(raw) {
	case "1":
		return "ICMP"
	case "6":
		return "TCP"
	case "17":
		return "UDP"
	case "47":
		return "GRE"
	case "50":
		return "ESP"
	case "58":
		return "ICMPv6"
	default:
		return strings.ToUpper(strings.TrimSpace(raw))
	}
}

func isMikroTikTopicsToken(token string) bool {
	tok := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(token), ":"))
	if tok == "" {
		return false
	}
	parts := strings.Split(tok, ",")
	matched := 0
	for _, p := range parts {
		if mkKnownTopics[p] {
			matched++
		}
	}
	return matched > 0 && matched == len(parts)
}

// DetectVendor inspects a raw syslog payload and guesses the device vendor.
func DetectVendor(raw string) string {
	lower := strings.ToLower(raw)
	// FortiGate signatures: structured key=value with devid/logid/subtype/srcip
	if (strings.Contains(lower, "devid=") || strings.Contains(lower, "logid=") || strings.Contains(lower, "vd=")) &&
		(strings.Contains(lower, "devname=") || strings.Contains(lower, "subtype=") || strings.Contains(lower, "type=")) {
		return VendorFortiGate
	}
	// MikroTik RouterOS signatures (both BSD syslog and default raw RouterOS format)
	if strings.Contains(lower, "firewall,info") ||
		strings.Contains(lower, "dhcp,info") ||
		strings.Contains(lower, "wireless,info") ||
		strings.Contains(lower, "system,info") ||
		strings.Contains(lower, "caps,info") ||
		strings.Contains(lower, "connection-state:") ||
		(strings.Contains(lower, "src-mac ") && strings.Contains(lower, "proto ")) {
		return VendorMikroTik
	}
	fields := strings.Fields(strings.TrimSpace(priRe.ReplaceAllString(raw, "")))
	if len(fields) >= 2 && (isMikroTikTopicsToken(fields[0]) || (len(fields) >= 3 && isMikroTikTopicsToken(fields[1]))) {
		return VendorMikroTik
	}
	// UniFi AP / Gateway / Switch syslog signatures
	if strings.Contains(lower, "evt_") ||
		strings.Contains(lower, "hostapd:") ||
		strings.Contains(lower, "ubnt") ||
		strings.Contains(lower, "unifi") ||
		strings.Contains(lower, "stahtd") ||
		strings.Contains(lower, "[wan_in-") ||
		strings.Contains(lower, "[lan_in-") ||
		strings.Contains(lower, "[wan_local-") {
		return VendorUniFiOS
	}
	return VendorGeneric
}

// ParseSyslogMessage parses a raw RFC3164/RFC5424 syslog line into a structured LogEntry.
func ParseSyslogMessage(raw, senderIP, protoIngest string, src *LogSource) LogEntry {
	cleaned := strings.TrimSpace(strings.TrimRight(raw, "\r\n\x00"))
	now := time.Now().UTC()

	entry := LogEntry{
		SourceIP:       senderIP,
		ProtocolIngest: protoIngest,
		Timestamp:      now,
		Severity:       "info",
		Category:       "system",
		RawMessage:     cleaned,
		Message:        cleaned,
		Extra:          map[string]interface{}{},
	}

	if src != nil {
		id := src.ID
		entry.SourceID = &id
		entry.SourceName = src.Name
		entry.Vendor = NormalizeVendor(src.Vendor)
	} else {
		entry.SourceName = senderIP
		entry.Vendor = DetectVendor(cleaned)
	}

	body := cleaned
	// 1. Strip PRI <N>
	if m := priRe.FindStringSubmatch(body); m != nil {
		if pri, err := strconv.Atoi(m[1]); err == nil {
			entry.Severity = syslogSeverityName(pri % 8)
			entry.Extra["syslog_facility"] = pri / 8
		}
		body = strings.TrimSpace(body[len(m[0]):])
	}

	// 2. Strip RFC5424 or RFC3164 header if present
	if m := rfc5424HdrRe.FindStringSubmatch(body); m != nil {
		if ts, err := time.Parse(time.RFC3339Nano, m[1]); err == nil {
			entry.Timestamp = ts.UTC()
		}
		if m[2] != "-" && entry.Hostname == "" {
			entry.Hostname = m[2]
		}
		if m[3] != "-" {
			entry.AppName = m[3]
		}
		body = strings.TrimSpace(m[6])
	} else if m := rfc3164HdrRe.FindStringSubmatch(body); m != nil {
		// m[1]=MMM DD HH:MM:SS, m[2]=host, m[3]=msg
		if m[2] != "" && !strings.Contains(m[2], "=") {
			entry.Extra["syslog_host"] = m[2]
			if entry.SourceName == senderIP {
				entry.SourceName = m[2]
			}
		}
		body = strings.TrimSpace(m[3])
	}

	// Auto-detect vendor again on stripped body if generic
	if entry.Vendor == VendorGeneric {
		entry.Vendor = DetectVendor(body)
	}

	entry.Message = body

	switch entry.Vendor {
	case VendorFortiGate:
		parseFortiGate(body, &entry)
	case VendorMikroTik:
		parseMikroTik(body, &entry)
	case VendorUniFiOS, VendorUniFiDocker:
		parseUniFiSyslog(body, &entry)
	default:
		parseGenericSyslog(body, &entry)
	}

	return entry
}

func parseFortiGate(body string, e *LogEntry) {
	kvs := map[string]string{}
	for _, m := range kvTokenRe.FindAllStringSubmatch(body, -1) {
		k := strings.ToLower(m[1])
		v := strings.Trim(m[2], `"`)
		kvs[k] = v
		e.Extra[k] = v
	}
	if len(kvs) == 0 {
		return
	}

	if d, ok := kvs["devname"]; ok && d != "" && (e.SourceName == "" || e.SourceName == e.SourceIP) {
		e.SourceName = d
	}
	if lvl, ok := kvs["level"]; ok && lvl != "" {
		e.Severity = normalizeSeverity(lvl)
	}

	// Timestamp from date=YYYY-MM-DD time=HH:MM:SS (+ optional tz)
	if dt, ok := kvs["date"]; ok {
		if tm, ok2 := kvs["time"]; ok2 {
			combined := dt + " " + tm
			if tz, ok3 := kvs["tz"]; ok3 && len(tz) == 5 {
				if parsed, err := time.Parse("2006-01-02 15:04:05 -0700", combined+" "+tz); err == nil {
					e.Timestamp = parsed.UTC()
				}
			} else if parsed, err := time.Parse("2006-01-02 15:04:05", combined); err == nil {
				e.Timestamp = parsed.UTC()
			}
		}
	}

	typ := strings.ToLower(kvs["type"])
	sub := strings.ToLower(kvs["subtype"])
	switch {
	case typ == "utm" || sub == "webfilter" || sub == "app-ctrl" || sub == "ips" || sub == "virus":
		e.Category = "utm"
	case sub == "dns":
		e.Category = "dns"
	case typ == "traffic":
		e.Category = "traffic"
	case sub == "vpn":
		e.Category = "vpn"
	case sub == "user" || sub == "admin":
		e.Category = "auth"
	case sub == "wireless":
		e.Category = "wireless"
	case typ != "":
		e.Category = typ
	}

	e.SrcIP = firstNonEmpty(kvs["srcip"], kvs["remip"])
	e.DstIP = firstNonEmpty(kvs["dstip"], kvs["locip"])
	e.SrcPort, _ = strconv.Atoi(kvs["srcport"])
	e.DstPort, _ = strconv.Atoi(kvs["dstport"])
	e.NetProto = protoNumberName(kvs["proto"])
	e.Action = strings.ToLower(firstNonEmpty(kvs["action"], kvs["eventtype"]))
	e.Username = firstNonEmpty(kvs["user"], kvs["unauthuser"], kvs["xauthuser"])
	e.MACAddress = strings.ToLower(firstNonEmpty(kvs["srcmac"], kvs["mastersrcmac"]))
	e.Hostname = firstNonEmpty(kvs["hostname"], kvs["qname"], kvs["url"], kvs["dstname"])
	e.AppName = firstNonEmpty(kvs["app"], kvs["service"], kvs["subtype"])

	// Build a clean human-readable summary message if FortiGate didn't provide msg=
	if msg := kvs["msg"]; msg != "" {
		if e.Hostname != "" && !strings.Contains(msg, e.Hostname) {
			e.Message = fmt.Sprintf("%s (%s)", msg, e.Hostname)
		} else {
			e.Message = msg
		}
	} else {
		parts := []string{}
		if sub != "" {
			parts = append(parts, strings.ToUpper(sub))
		}
		if e.Action != "" {
			parts = append(parts, "action="+e.Action)
		}
		if e.AppName != "" {
			parts = append(parts, e.AppName)
		}
		if e.Hostname != "" {
			parts = append(parts, e.Hostname)
		}
		if pid := kvs["policyid"]; pid != "" {
			parts = append(parts, "policy="+pid)
		}
		if len(parts) > 0 {
			e.Message = strings.Join(parts, " · ")
		}
	}
}

func parseMikroTik(body string, e *LogEntry) {
	// Extract MikroTik topic prefix, handling both raw RouterOS ("firewall,info forward: ...")
	// and identity-prefixed RouterOS ("CoreRouter firewall,info forward: ...")
	parts := strings.SplitN(strings.TrimSpace(body), " ", 2)
	topics := ""
	rest := body
	if len(parts) == 2 {
		if isMikroTikTopicsToken(parts[0]) {
			topics = strings.ToLower(strings.TrimSuffix(parts[0], ":"))
			rest = strings.TrimSpace(parts[1])
			e.Extra["topics"] = topics
		} else {
			sub := strings.SplitN(strings.TrimSpace(parts[1]), " ", 2)
			if len(sub) == 2 && isMikroTikTopicsToken(sub[0]) {
				if e.SourceName == "" || e.SourceName == e.SourceIP {
					e.SourceName = strings.TrimSuffix(parts[0], ":")
				}
				e.Extra["router_identity"] = strings.TrimSuffix(parts[0], ":")
				topics = strings.ToLower(strings.TrimSuffix(sub[0], ":"))
				rest = strings.TrimSpace(sub[1])
				e.Extra["topics"] = topics
			}
		}
	}
	lower := strings.ToLower(rest)

	// Severity from MikroTik topics
	switch {
	case strings.Contains(topics, "critical"):
		e.Severity = "crit"
	case strings.Contains(topics, "error"):
		e.Severity = "error"
	case strings.Contains(topics, "warning"):
		e.Severity = "warning"
	case strings.Contains(topics, "debug"):
		e.Severity = "debug"
	}

	// Category from topics or content
	switch {
	case strings.Contains(topics, "firewall") || strings.Contains(lower, "connection-state:") || strings.Contains(lower, "in:") && strings.Contains(lower, "out:"):
		e.Category = "firewall"
		e.AppName = "firewall"
	case strings.Contains(topics, "dhcp"):
		e.Category = "dhcp"
		e.AppName = "dhcp"
	case strings.Contains(topics, "wireless") || strings.Contains(topics, "caps") || strings.Contains(topics, "wifi"):
		e.Category = "wireless"
		e.AppName = "wireless"
	case strings.Contains(topics, "account") || strings.Contains(lower, "logged in") || strings.Contains(lower, "login failure"):
		e.Category = "auth"
		e.AppName = "account"
	case strings.Contains(topics, "dns"):
		e.Category = "dns"
		e.AppName = "dns"
	case strings.Contains(topics, "ipsec") || strings.Contains(topics, "l2tp") || strings.Contains(topics, "wireguard") || strings.Contains(topics, "ovpn"):
		e.Category = "vpn"
		e.AppName = "vpn"
	default:
		if topics != "" {
			e.AppName = strings.Split(topics, ",")[0]
		}
	}

	// Extract MAC address
	if m := macRe.FindStringSubmatch(body); m != nil {
		e.MACAddress = strings.ToLower(m[1])
	}

	// Extract src->dst IP:port
	if m := ipPortArrowRe.FindStringSubmatch(body); m != nil {
		e.SrcIP = m[1]
		e.SrcPort, _ = strconv.Atoi(m[2])
		e.DstIP = m[3]
		e.DstPort, _ = strconv.Atoi(m[4])
	}

	// Extract protocol
	if m := mkProtoRe.FindStringSubmatch(body); m != nil {
		e.NetProto = strings.ToUpper(m[1])
	}

	// Extract in/out interfaces
	if m := mkInOutRe.FindStringSubmatch(body); m != nil {
		e.Extra["in_interface"] = m[1]
		e.Extra["out_interface"] = m[2]
	}

	// Firewall action hints (log-prefix or chain keywords)
	switch {
	case strings.Contains(lower, "drop") || strings.Contains(lower, "dropped"):
		e.Action = "drop"
		if e.Severity == "info" {
			e.Severity = "warning"
		}
	case strings.Contains(lower, "reject") || strings.Contains(lower, "block") || strings.Contains(lower, "deny"):
		e.Action = "deny"
		if e.Severity == "info" {
			e.Severity = "warning"
		}
	case strings.Contains(lower, "accept") || strings.Contains(lower, "allow"):
		e.Action = "allow"
	case strings.Contains(lower, "forward:"):
		e.Action = "forward"
	}

	// DHCP lease parsing
	if m := mkDhcpRe.FindStringSubmatch(body); m != nil {
		e.Category = "dhcp"
		e.Action = strings.ToLower(m[1])
		e.SrcIP = m[2]
		e.MACAddress = strings.ToLower(m[3])
	}

	// Wireless connect/disconnect
	if e.Category == "wireless" {
		if strings.Contains(lower, "disconnected") {
			e.Action = "disconnected"
		} else if strings.Contains(lower, "connected") {
			e.Action = "connected"
		}
	}

	// Account login/logout/failure
	if m := mkLoginRe.FindStringSubmatch(body); m != nil {
		e.Category = "auth"
		if m[1] != "" {
			e.Username = m[1]
			if strings.ToLower(m[2]) == "in" {
				e.Action = "login"
			} else {
				e.Action = "logout"
			}
		} else if m[3] != "" {
			e.Username = m[3]
			e.Action = "login_failed"
			e.Severity = "warning"
		}
		if m[4] != "" {
			e.SrcIP = m[4]
		}
		if m[5] != "" {
			e.AppName = m[5]
		}
	}

	e.Message = rest
}

func parseUniFiSyslog(body string, e *LogEntry) {
	lower := strings.ToLower(body)

	// Extract iptables-style firewall logs from UniFi Gateways (UDM / USG / UXG)
	if strings.Contains(body, "SRC=") && strings.Contains(body, "DST=") {
		e.Category = "firewall"
		e.AppName = "unifi-fw"
		for _, m := range unifiIptableRe.FindAllStringSubmatch(body, -1) {
			k, v := m[1], m[2]
			e.Extra[strings.ToLower(k)] = v
			switch k {
			case "SRC":
				e.SrcIP = v
			case "DST":
				e.DstIP = v
			case "SPT":
				e.SrcPort, _ = strconv.Atoi(v)
			case "DPT":
				e.DstPort, _ = strconv.Atoi(v)
			case "PROTO":
				e.NetProto = strings.ToUpper(v)
			}
		}
		switch {
		case strings.Contains(lower, "-d]") || strings.Contains(lower, "drop") || strings.Contains(lower, "block"):
			e.Action = "drop"
			if e.Severity == "info" {
				e.Severity = "warning"
			}
		case strings.Contains(lower, "-r]") || strings.Contains(lower, "reject"):
			e.Action = "reject"
			if e.Severity == "info" {
				e.Severity = "warning"
			}
		case strings.Contains(lower, "-a]") || strings.Contains(lower, "accept"):
			e.Action = "allow"
		}
	} else if strings.Contains(lower, "hostapd") || strings.Contains(lower, "stahtd") || strings.Contains(lower, "evt_wu_") {
		e.Category = "wireless"
		e.AppName = "unifi-wifi"
		switch {
		case strings.Contains(lower, "disassociated") || strings.Contains(lower, "disconnected") || strings.Contains(lower, "deauth"):
			e.Action = "disconnected"
		case strings.Contains(lower, "associated") || strings.Contains(lower, "connected") || strings.Contains(lower, "roam"):
			e.Action = "connected"
		}
	} else if strings.Contains(lower, "ips") || strings.Contains(lower, "suricata") || strings.Contains(lower, "threat") {
		e.Category = "utm"
		e.AppName = "unifi-ips"
		e.Action = "alert"
		if e.Severity == "info" {
			e.Severity = "warning"
		}
	} else if strings.Contains(lower, "dhcp") {
		e.Category = "dhcp"
		e.AppName = "unifi-dhcp"
	}

	if e.MACAddress == "" {
		if m := macRe.FindStringSubmatch(body); m != nil {
			e.MACAddress = strings.ToLower(m[1])
		}
	}
	if e.SrcIP == "" {
		if m := ipv4Re.FindStringSubmatch(body); m != nil {
			e.SrcIP = m[1]
		}
	}
	e.Message = body
}

func parseGenericSyslog(body string, e *LogEntry) {
	if m := ipPortArrowRe.FindStringSubmatch(body); m != nil {
		e.SrcIP = m[1]
		e.SrcPort, _ = strconv.Atoi(m[2])
		e.DstIP = m[3]
		e.DstPort, _ = strconv.Atoi(m[4])
	} else if m := ipv4Re.FindStringSubmatch(body); m != nil {
		e.SrcIP = m[1]
	}
	if m := macRe.FindStringSubmatch(body); m != nil {
		e.MACAddress = strings.ToLower(m[1])
	}
	e.Message = body
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
