package models

import "time"

// Host represents a monitored network device (Mikrotik, Fortigate, etc.)
type Host struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	IP                  string `json:"ip"`
	Community           string `json:"community"`
	Enabled             bool   `json:"enabled"`
	SNMPVersion         string `json:"snmp_version"`
	SNMPPort            int    `json:"snmp_port"`
	SNMPV3SecurityLevel string `json:"snmp_v3_security_level"`
	SNMPV3Username      string `json:"snmp_v3_username"`
	SNMPV3AuthProtocol  string `json:"snmp_v3_auth_protocol"`
	SNMPV3AuthPassword  string `json:"snmp_v3_auth_password"`
	SNMPV3PrivProtocol  string `json:"snmp_v3_priv_protocol"`
	SNMPV3PrivPassword  string `json:"snmp_v3_priv_password"`
	DeviceTemplate      string `json:"device_template"`
}

// Interface represents a physical or virtual port on a host
type Interface struct {
	ID         int64  `json:"id"`
	HostID     int64  `json:"host_id"`
	IndexNum   int    `json:"index_num"`
	Name       string `json:"name"`
	Monitoring bool   `json:"monitoring"` // True if we are actively recording this port's speed
}

// Metric represents a single speed recording snapshot
type Metric struct {
	ID          int64     `json:"id"`
	InterfaceID int64     `json:"interface_id"`
	Download    float64   `json:"download_mbps"`
	Upload      float64   `json:"upload_mbps"`
	Timestamp   time.Time `json:"timestamp"`
}

// AlertRule matches the exact structure we built in the Vue frontend
type AlertRule struct {
	ID                    int      `json:"id"`
	HostID                int      `json:"host_id"`
	Ports                 []string `json:"ports"`
	Direction             string   `json:"direction"`
	AlertThresholdMbps    int      `json:"alert_threshold_mbps"`
	AlertDurationMins     int      `json:"alert_duration_mins"`
	AlertTemplate         string   `json:"alert_template"`
	RecoveryThresholdMbps int      `json:"recovery_threshold_mbps"`
	RecoveryDurationMins  int      `json:"recovery_duration_mins"`
	RecoveryTemplate      string   `json:"recovery_template"`
	AlertCap              int      `json:"alert_cap"` // 0 = unlimited, >= 1 = max alerts until recovered
	Enabled               bool     `json:"enabled"`
}