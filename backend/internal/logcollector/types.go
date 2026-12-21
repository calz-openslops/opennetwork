package logcollector

import (
	"strings"
	"time"
)

const (
	VendorMikroTik    = "mikrotik"
	VendorFortiGate   = "fortigate"
	VendorUniFiOS     = "unifi_os"
	VendorUniFiDocker = "unifi_docker"
	VendorGeneric     = "generic"

	IngestSyslog = "syslog"
	IngestAPI    = "api"
	IngestBoth   = "both"

	ProtoSyslogUDP = "syslog_udp"
	ProtoSyslogTCP = "syslog_tcp"
	ProtoUniFiAPI  = "unifi_api"
)

// NormalizeVendor validates and normalizes a router/controller vendor identifier.
func NormalizeVendor(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case VendorMikroTik, "routeros":
		return VendorMikroTik
	case VendorFortiGate, "fortios", "fortinet":
		return VendorFortiGate
	case VendorUniFiOS, "unifi_cloudkey", "cloudkey", "unifi_app", "unifi":
		return VendorUniFiOS
	case VendorUniFiDocker, "unifi_local", "unifi_controller":
		return VendorUniFiDocker
	default:
		return VendorGeneric
	}
}

// IsUniFiVendor reports whether the vendor supports UniFi Controller API polling.
func IsUniFiVendor(v string) bool {
	v = NormalizeVendor(v)
	return v == VendorUniFiOS || v == VendorUniFiDocker
}

// NormalizeIngestMode returns a valid ingest mode for the given vendor.
func NormalizeIngestMode(vendor, raw string) string {
	v := NormalizeVendor(vendor)
	if !IsUniFiVendor(v) {
		return IngestSyslog
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case IngestSyslog:
		return IngestSyslog
	case IngestBoth:
		return IngestBoth
	default:
		return IngestAPI
	}
}

// LogSource represents a configured router or UniFi controller source.
type LogSource struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Vendor          string     `json:"vendor"`
	IngestMode      string     `json:"ingest_mode"`
	SourceIP        string     `json:"source_ip"`
	APIURL          string     `json:"api_url"`
	APISite         string     `json:"api_site"`
	APIUsername     string     `json:"api_username"`
	APIPassword     string     `json:"api_password,omitempty"`
	HasAPIPassword  bool       `json:"has_api_password"`
	APIKey          string     `json:"api_key,omitempty"`
	HasAPIKey       bool       `json:"has_api_key"`
	TLSSkipVerify   bool       `json:"tls_skip_verify"`
	PollIntervalSec int        `json:"poll_interval_sec"`
	Enabled         bool       `json:"enabled"`
	LastLogAt       *time.Time `json:"last_log_at"`
	LastPollStatus  string     `json:"last_poll_status"`
	LastPollError   string     `json:"last_poll_error"`
	LogsIngested    int64      `json:"logs_ingested"`
	CreatedAt       time.Time  `json:"created_at"`
}

// LogEntry is a parsed, structured router/controller log record ready for PostgreSQL & Redis.
type LogEntry struct {
	ID             int64                  `json:"id,omitempty"`
	SourceID       *int64                 `json:"source_id"`
	SourceName     string                 `json:"source_name"`
	SourceIP       string                 `json:"source_ip"`
	Vendor         string                 `json:"vendor"`
	ProtocolIngest string                 `json:"protocol_ingest"`
	Timestamp      time.Time              `json:"timestamp"`
	Severity       string                 `json:"severity"`
	Category       string                 `json:"category"`
	Action         string                 `json:"action"`
	SrcIP          string                 `json:"src_ip"`
	SrcPort        int                    `json:"src_port"`
	DstIP          string                 `json:"dst_ip"`
	DstPort        int                    `json:"dst_port"`
	NetProto       string                 `json:"net_proto"`
	MACAddress     string                 `json:"mac_address"`
	Username       string                 `json:"username"`
	Hostname       string                 `json:"hostname"`
	AppName        string                 `json:"app_name"`
	Message        string                 `json:"message"`
	RawMessage     string                 `json:"raw_message"`
	Extra          map[string]interface{} `json:"extra"`
	ExternalID     string                 `json:"-"`
}

// ListenerStatus summarizes live Syslog UDP/TCP listener state.
type ListenerStatus struct {
	Port                   int    `json:"syslog_port"`
	RecordingEnabled       bool   `json:"recording_enabled"`
	UDPListening           bool   `json:"udp_listening"`
	TCPListening           bool   `json:"tcp_listening"`
	AcceptUnregistered     bool   `json:"accept_unregistered"`
	QueueDepth             int    `json:"queue_depth"`
	TotalIngestedSinceBoot int64  `json:"ingested_since_boot"`
	LastError              string `json:"last_error,omitempty"`
}
