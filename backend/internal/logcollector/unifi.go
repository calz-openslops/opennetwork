package logcollector

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// UniFiTestResult summarizes a live connectivity test against a UniFi controller.
type UniFiTestResult struct {
	OK            bool   `json:"ok"`
	Controller    string `json:"controller"`
	Site          string `json:"site"`
	EventsCount   int    `json:"events_count"`
	AlarmsCount   int    `json:"alarms_count"`
	ActiveClients int    `json:"active_clients"`
	Message       string `json:"message"`
}

type unifiClient struct {
	src        LogSource
	baseURL    string
	site       string
	httpClient *http.Client
	csrfToken  string
}

func newUniFiClient(src LogSource) (*unifiClient, error) {
	rawURL := strings.TrimSpace(src.APIURL)
	if rawURL == "" {
		return nil, errors.New("UniFi controller URL is required (e.g. https://192.168.1.1 or https://192.168.1.10:8443)")
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("enter a valid http:// or https:// controller URL")
	}

	site := strings.TrimSpace(src.APISite)
	if site == "" {
		site = "default"
	}

	jar, _ := cookiejar.New(nil)
	hc := &http.Client{
		Timeout: 12 * time.Second,
		Jar:     jar,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: src.TLSSkipVerify},
		},
	}

	return &unifiClient{
		src:        src,
		baseURL:    strings.TrimRight(u.String(), "/"),
		site:       site,
		httpClient: hc,
	}, nil
}

func (c *unifiClient) apiPrefix() string {
	if NormalizeVendor(c.src.Vendor) == VendorUniFiOS {
		return "/proxy/network/api/s/" + url.PathEscape(c.site)
	}
	return "/api/s/" + url.PathEscape(c.site)
}

func (c *unifiClient) login(ctx context.Context) error {
	// Modern UniFi OS / UniFi Network App supports X-API-KEY header directly without login
	if strings.TrimSpace(c.src.APIKey) != "" {
		return nil
	}
	if strings.TrimSpace(c.src.APIUsername) == "" || c.src.APIPassword == "" {
		return errors.New("provide either a UniFi API Key or Username & Password")
	}

	loginPath := "/api/login"
	if NormalizeVendor(c.src.Vendor) == VendorUniFiOS {
		loginPath = "/api/auth/login"
	}

	body, _ := json.Marshal(map[string]interface{}{
		"username": c.src.APIUsername,
		"password": c.src.APIPassword,
		"remember": true,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+loginPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("authentication rejected (HTTP %d) — verify local admin credentials (2FA/cloud accounts require a Local Access account or API Key)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("login failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	if tok := resp.Header.Get("X-CSRF-Token"); tok != "" {
		c.csrfToken = tok
	}
	return nil
}

func (c *unifiClient) getJSON(ctx context.Context, path string) ([]map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+c.apiPrefix()+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if key := strings.TrimSpace(c.src.APIKey); key != "" {
		req.Header.Set("X-API-KEY", key)
	}
	if c.csrfToken != "" {
		req.Header.Set("X-CSRF-Token", c.csrfToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("controller denied API access (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("API %s returned HTTP %d: %s", path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var envelope struct {
		Meta struct {
			RC  string `json:"rc"`
			Msg string `json:"msg"`
		} `json:"meta"`
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8*1024*1024)).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode %s failed: %w", path, err)
	}
	if envelope.Meta.RC != "" && envelope.Meta.RC != "ok" {
		return nil, fmt.Errorf("UniFi API error: %s", envelope.Meta.Msg)
	}
	return envelope.Data, nil
}

// TestUniFiConnection authenticates against a UniFi OS / Cloud Key or local Docker UniFi Controller
// and verifies event, alarm, and active client endpoints.
func TestUniFiConnection(ctx context.Context, src LogSource) UniFiTestResult {
	vendor := NormalizeVendor(src.Vendor)
	label := "UniFi OS / Cloud Key / UniFi App"
	if vendor == VendorUniFiDocker {
		label = "UniFi Local Docker Controller"
	}

	client, err := newUniFiClient(src)
	if err != nil {
		return UniFiTestResult{OK: false, Controller: label, Site: src.APISite, Message: err.Error()}
	}
	if err := client.login(ctx); err != nil {
		return UniFiTestResult{OK: false, Controller: label, Site: client.site, Message: err.Error()}
	}

	events, err := client.getJSON(ctx, "/stat/event?_limit=20")
	if err != nil {
		return UniFiTestResult{OK: false, Controller: label, Site: client.site, Message: err.Error()}
	}
	alarms, _ := client.getJSON(ctx, "/stat/alarm?_limit=20")
	clients, _ := client.getJSON(ctx, "/stat/sta")

	return UniFiTestResult{
		OK:            true,
		Controller:    label,
		Site:          client.site,
		EventsCount:   len(events),
		AlarmsCount:   len(alarms),
		ActiveClients: len(clients),
		Message:       fmt.Sprintf("Connected to %s (site: %s) — %d recent events, %d alarms, %d active clients", label, client.site, len(events), len(alarms), len(clients)),
	}
}

// PollUniFiSource fetches recent events and alarms from a UniFi controller and maps them to LogEntry items.
func PollUniFiSource(ctx context.Context, src LogSource) ([]LogEntry, error) {
	client, err := newUniFiClient(src)
	if err != nil {
		return nil, err
	}
	if err := client.login(ctx); err != nil {
		return nil, err
	}

	// Build active client MAC -> IP/Hostname lookup table to enrich events with client IP
	macToIP := map[string]string{}
	macToHost := map[string]string{}
	if stations, err := client.getJSON(ctx, "/stat/sta"); err == nil {
		for _, sta := range stations {
			mac := strings.ToLower(strField(sta, "mac"))
			if mac == "" {
				continue
			}
			if ip := strField(sta, "ip"); ip != "" {
				macToIP[mac] = ip
			}
			if host := firstNonEmpty(strField(sta, "name"), strField(sta, "hostname")); host != "" {
				macToHost[mac] = host
			}
		}
	}

	var entries []LogEntry
	events, err := client.getJSON(ctx, "/stat/event?_limit=200")
	if err != nil {
		return nil, err
	}
	for _, ev := range events {
		entries = append(entries, mapUniFiItem(src, ev, false, macToIP, macToHost))
	}

	if alarms, err := client.getJSON(ctx, "/stat/alarm?_limit=100"); err == nil {
		for _, al := range alarms {
			entries = append(entries, mapUniFiItem(src, al, true, macToIP, macToHost))
		}
	}

	return entries, nil
}

func mapUniFiItem(src LogSource, item map[string]interface{}, isAlarm bool, macToIP, macToHost map[string]string) LogEntry {
	id := src.ID
	vendor := NormalizeVendor(src.Vendor)

	ts := time.Now().UTC()
	if rawMs, ok := floatField(item, "time"); ok && rawMs > 0 {
		if rawMs > 1e12 {
			ts = time.UnixMilli(int64(rawMs)).UTC()
		} else {
			ts = time.Unix(int64(rawMs), 0).UTC()
		}
	} else if dt := strField(item, "datetime"); dt != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, dt); err == nil {
			ts = parsed.UTC()
		}
	}

	key := strField(item, "key")
	sub := strings.ToLower(strField(item, "subsystem"))
	msg := firstNonEmpty(strField(item, "msg"), key)
	mac := strings.ToLower(firstNonEmpty(strField(item, "user"), strField(item, "guest"), strField(item, "client"), strField(item, "ap"), strField(item, "sw"), strField(item, "gw")))
	srcIP := firstNonEmpty(strField(item, "src_ip"), strField(item, "ip"), strField(item, "client_ip"), macToIP[mac])
	dstIP := firstNonEmpty(strField(item, "dst_ip"), strField(item, "dest_ip"))
	hostname := firstNonEmpty(strField(item, "hostname"), strField(item, "host"), strField(item, "ssid"), macToHost[mac])
	username := firstNonEmpty(strField(item, "admin"), strField(item, "username"))

	severity := "info"
	if isAlarm {
		severity = "warning"
	}
	lowerKey := strings.ToLower(key)
	switch {
	case strings.Contains(lowerKey, "ips") || strings.Contains(lowerKey, "threat") || strings.Contains(lowerKey, "block") || strings.Contains(lowerKey, "rogue"):
		severity = "alert"
	case strings.Contains(lowerKey, "fail") || strings.Contains(lowerKey, "error") || strings.Contains(lowerKey, "lost_contact") || strings.Contains(lowerKey, "disconnect"):
		if isAlarm {
			severity = "error"
		} else {
			severity = "notice"
		}
	}

	category := "system"
	switch {
	case strings.Contains(lowerKey, "ips") || strings.Contains(lowerKey, "threat") || strings.Contains(lowerKey, "dpi"):
		category = "utm"
	case strings.Contains(lowerKey, "fw") || strings.Contains(lowerKey, "block") || strings.Contains(lowerKey, "firewall"):
		category = "firewall"
	case sub == "wlan" || strings.Contains(lowerKey, "_wu_") || strings.Contains(lowerKey, "_ap_") || strings.Contains(lowerKey, "roam"):
		category = "wireless"
	case strings.Contains(lowerKey, "admin") || strings.Contains(lowerKey, "login") || strings.Contains(lowerKey, "auth"):
		category = "auth"
	case strings.Contains(lowerKey, "dhcp"):
		category = "dhcp"
	case strings.Contains(lowerKey, "vpn"):
		category = "vpn"
	case sub == "lan" || sub == "wan":
		category = "traffic"
	}

	action := ""
	switch {
	case strings.Contains(lowerKey, "disconnected") || strings.Contains(lowerKey, "lost_contact"):
		action = "disconnected"
	case strings.Contains(lowerKey, "connected") || strings.Contains(lowerKey, "roam"):
		action = "connected"
	case strings.Contains(lowerKey, "blocked") || strings.Contains(lowerKey, "ips"):
		action = "blocked"
	case strings.Contains(lowerKey, "login"):
		action = "login"
	case isAlarm:
		action = "alarm"
	}

	extID := strField(item, "_id")
	if extID == "" {
		sum := sha1.Sum([]byte(fmt.Sprintf("%d|%s|%d|%s", src.ID, key, ts.UnixMilli(), msg)))
		extID = hex.EncodeToString(sum[:])
	}
	if isAlarm {
		extID = "alarm:" + extID
	} else {
		extID = "event:" + extID
	}

	rawBytes, _ := json.Marshal(item)

	return LogEntry{
		SourceID:       &id,
		SourceName:     src.Name,
		SourceIP:       firstNonEmpty(src.SourceIP, extractHostFromURL(src.APIURL)),
		Vendor:         vendor,
		ProtocolIngest: ProtoUniFiAPI,
		Timestamp:      ts,
		Severity:       severity,
		Category:       category,
		Action:         action,
		SrcIP:          srcIP,
		SrcPort:        intField(item, "src_port"),
		DstIP:          dstIP,
		DstPort:        intField(item, "dst_port"),
		NetProto:       strings.ToUpper(strField(item, "proto")),
		MACAddress:     mac,
		Username:       username,
		Hostname:       hostname,
		AppName:        firstNonEmpty(key, sub, "unifi"),
		Message:        msg,
		RawMessage:     string(rawBytes),
		Extra:          item,
		ExternalID:     extID,
	}
}

func strField(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", t))
	}
}

func floatField(m map[string]interface{}, key string) (float64, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		return t, true
	case int64:
		return float64(t), true
	case int:
		return float64(t), true
	default:
		return 0, false
	}
}

func intField(m map[string]interface{}, key string) int {
	if f, ok := floatField(m, key); ok {
		return int(f)
	}
	return 0
}

func extractHostFromURL(raw string) string {
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	if u, err := url.Parse(raw); err == nil {
		return u.Hostname()
	}
	return ""
}
