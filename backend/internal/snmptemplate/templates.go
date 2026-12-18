// Package snmptemplate provides vendor-aware SNMP health metric collectors
// (CPU, RAM, Temperature, Used/Total Ports, Uptime, Model) for popular
// network hardware families plus standard-MIB fallbacks.
package snmptemplate

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"opennetwork/internal/snmpclient"

	"github.com/gosnmp/gosnmp"
)

// TemplateInfo describes a selectable device template for the UI and API.
type TemplateInfo struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Vendor      string   `json:"vendor"`
	Description string   `json:"description"`
	Metrics     []string `json:"metrics"`
}

// Catalog lists all supported device templates in display order.
var Catalog = []TemplateInfo{
	{
		ID:          "auto",
		Label:       "Auto-Detect (Recommended)",
		Vendor:      "Auto",
		Description: "Detects MikroTik, FortiGate, Cisco, UniFi, Ruijie, or TP-Link via SNMP sysObjectID / sysDescr.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "mikrotik",
		Label:       "MikroTik (RouterOS)",
		Vendor:      "MikroTik",
		Description: "RouterOS v6 & v7 health gauges, hrProcessorLoad, hrStorage RAM, and physical ports.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "fortigate",
		Label:       "FortiGate (FortiOS)",
		Vendor:      "Fortinet",
		Description: "FortiOS fgSysCpuUsage, fgSysMemUsage/Capacity, hardware thermal sensors, and ports.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "cisco",
		Label:       "Cisco Switch (IOS / Catalyst)",
		Vendor:      "Cisco",
		Description: "CISCO-PROCESS-MIB CPU, CISCO-MEMORY-POOL-MIB RAM, ENVMON/Entity temp, and switch ports.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "unifi",
		Label:       "UniFi AP (Ubiquiti)",
		Vendor:      "Ubiquiti",
		Description: "UCD-SNMP / HOST-RESOURCES CPU & RAM, LM-Sensors temperature, and radio/ethernet ports.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "ruijie",
		Label:       "Ruijie Switch (RGOS)",
		Vendor:      "Ruijie",
		Description: "Ruijie RGOS CPU/Memory MIBs, chassis temperature sensors, and switch ports.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "tplink",
		Label:       "TP-Link Switch (JetStream / Omada)",
		Vendor:      "TP-Link",
		Description: "TPLINK-SYSMONITOR-MIB CPU & RAM, Entity sensors, and switch port status.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
	{
		ID:          "generic",
		Label:       "Generic SNMP (Standard MIB)",
		Vendor:      "Generic",
		Description: "Standard HOST-RESOURCES-MIB, UCD-SNMP-MIB, ENTITY-SENSOR-MIB, and IF-MIB.",
		Metrics:     []string{"CPU", "RAM", "Temp", "Ports", "Uptime"},
	},
}

// HealthSnapshot holds a single point-in-time system health reading for a host.
type HealthSnapshot struct {
	DetectedTemplate string    `json:"detected_template"`
	CPUPercent       *float64  `json:"cpu_percent"`
	RAMPercent       *float64  `json:"ram_percent"`
	RAMUsedMB        *float64  `json:"ram_used_mb"`
	RAMTotalMB       *float64  `json:"ram_total_mb"`
	TempCelsius      *float64  `json:"temp_celsius"`
	PortsUp          *int      `json:"ports_up"`
	PortsTotal       *int      `json:"ports_total"`
	UptimeSeconds    *int64    `json:"uptime_seconds"`
	Model            string    `json:"model"`
	Timestamp        time.Time `json:"timestamp"`
}

// NormalizeTemplate ensures a stored or requested template ID is valid.
func NormalizeTemplate(id string) string {
	v := strings.ToLower(strings.TrimSpace(id))
	for _, t := range Catalog {
		if t.ID == v {
			return t.ID
		}
	}
	return "auto"
}

// Detect identifies the best matching vendor template from sysObjectID and sysDescr.
func Detect(sysObjectID, sysDescr string) string {
	oid := strings.TrimPrefix(strings.TrimSpace(sysObjectID), ".")
	descr := strings.ToLower(strings.TrimSpace(sysDescr))

	// Check Enterprise OID prefixes first (most accurate)
	switch {
	case strings.HasPrefix(oid, "1.3.6.1.4.1.14988"):
		return "mikrotik"
	case strings.HasPrefix(oid, "1.3.6.1.4.1.12356"):
		return "fortigate"
	case strings.HasPrefix(oid, "1.3.6.1.4.1.9.") || oid == "1.3.6.1.4.1.9":
		return "cisco"
	case strings.HasPrefix(oid, "1.3.6.1.4.1.41112") || strings.HasPrefix(oid, "1.3.6.1.4.1.10002"):
		return "unifi"
	case strings.HasPrefix(oid, "1.3.6.1.4.1.4881"):
		return "ruijie"
	case strings.HasPrefix(oid, "1.3.6.1.4.1.11863"):
		return "tplink"
	}

	// Fallback to sysDescr keywords (e.g. UniFi APs often report Linux Net-SNMP .8072)
	switch {
	case strings.Contains(descr, "mikrotik") || strings.Contains(descr, "routeros"):
		return "mikrotik"
	case strings.Contains(descr, "fortigate") || strings.Contains(descr, "fortinet") || strings.Contains(descr, "fortios"):
		return "fortigate"
	case strings.Contains(descr, "cisco") || strings.Contains(descr, "catalyst") || strings.Contains(descr, "ios"):
		return "cisco"
	case strings.Contains(descr, "unifi") || strings.Contains(descr, "uap") || strings.Contains(descr, "ubnt") || strings.Contains(descr, "ubiquiti"):
		return "unifi"
	case strings.Contains(descr, "ruijie") || strings.Contains(descr, "rgos") || strings.Contains(descr, "reyee"):
		return "ruijie"
	case strings.Contains(descr, "tp-link") || strings.Contains(descr, "tplink") || strings.Contains(descr, "jetstream") || strings.Contains(descr, "tl-sg"):
		return "tplink"
	}

	return "generic"
}

// Collect opens an SNMP session and collects system health metrics using the
// configured (or auto-detected) device template.
func Collect(cfg snmpclient.Config, templateID string) (*HealthSnapshot, error) {
	agent, err := snmpclient.Build(cfg, 4*time.Second, 1)
	if err != nil {
		return nil, err
	}
	if err := agent.Connect(); err != nil {
		return nil, err
	}
	defer agent.Conn.Close()

	return CollectWithAgent(agent, templateID)
}

// CollectWithAgent gathers health metrics over an already-connected GoSNMP agent.
func CollectWithAgent(agent *gosnmp.GoSNMP, templateID string) (*HealthSnapshot, error) {
	snap := &HealthSnapshot{
		Timestamp: time.Now().UTC(),
	}

	// 1. Query standard MIB-2 system scalars: sysDescr, sysObjectID, sysUpTime
	var sysDescr, sysObjectID string
	sysPkt, err := agent.Get([]string{
		".1.3.6.1.2.1.1.1.0", // sysDescr
		".1.3.6.1.2.1.1.2.0", // sysObjectID
		".1.3.6.1.2.1.1.3.0", // sysUpTime (TimeTicks, 1/100s)
	})
	if err != nil {
		return nil, err
	}
	for _, pdu := range sysPkt.Variables {
		oid := strings.TrimPrefix(pdu.Name, ".")
		switch oid {
		case "1.3.6.1.2.1.1.1.0":
			sysDescr = pduString(pdu)
		case "1.3.6.1.2.1.1.2.0":
			sysObjectID = pduString(pdu)
		case "1.3.6.1.2.1.1.3.0":
			if ticks, ok := pduUint64(pdu); ok {
				sec := int64(ticks / 100)
				snap.UptimeSeconds = &sec
			}
		}
	}

	snap.Model = summarizeModel(sysDescr)

	effective := NormalizeTemplate(templateID)
	if effective == "auto" {
		effective = Detect(sysObjectID, sysDescr)
	}
	snap.DetectedTemplate = effective

	// 2. Collect vendor-specific CPU, RAM, and Temperature (with clean standard fallbacks)
	switch effective {
	case "mikrotik":
		collectMikroTik(agent, snap)
	case "fortigate":
		collectFortiGate(agent, snap)
	case "cisco":
		collectCisco(agent, snap)
	case "unifi":
		collectUniFi(agent, snap)
	case "ruijie":
		collectRuijie(agent, snap)
	case "tplink":
		collectTPLink(agent, snap)
	default:
		collectGeneric(agent, snap)
	}

	// Fill any missing metrics using standard MIBs where possible
	if snap.CPUPercent == nil {
		if v, ok := walkAveragePercent(agent, ".1.3.6.1.2.1.25.3.3.1.2"); ok {
			snap.CPUPercent = ptrFloat(v)
		}
	}
	if snap.RAMPercent == nil {
		collectHostResourcesRAM(agent, snap)
	}
	if snap.TempCelsius == nil {
		if t, ok := collectEntitySensorTemp(agent); ok {
			snap.TempCelsius = ptrFloat(t)
		}
	}

	// 3. Collect Used / Total Ports via IF-MIB
	if up, total, ok := collectPortCounts(agent); ok {
		snap.PortsUp = &up
		snap.PortsTotal = &total
	}

	return snap, nil
}

// =============================================================================
// VENDOR COLLECTORS
// =============================================================================

func collectMikroTik(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: HOST-RESOURCES-MIB hrProcessorLoad averaged across cores
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.2.1.25.3.3.1.2"); ok {
		snap.CPUPercent = ptrFloat(v)
	}

	// RAM: HOST-RESOURCES-MIB hrStorageRam
	collectHostResourcesRAM(agent, snap)

	// Temperature (RouterOS v6 scalars)
	if v, ok := getScalarFloat(agent, ".1.3.6.1.4.1.14988.1.1.3.10.0"); ok && v > 0 {
		temp := normalizeTenthsCelsius(v)
		snap.TempCelsius = ptrFloat(temp)
	} else if v, ok := getScalarFloat(agent, ".1.3.6.1.4.1.14988.1.1.3.11.0"); ok && v > 0 {
		temp := normalizeTenthsCelsius(v)
		snap.TempCelsius = ptrFloat(temp)
	} else {
		// RouterOS v7 health gauge table:
		// mtxrGaugeName  = .1.3.6.1.4.1.14988.1.1.3.100.1.2.<idx>
		// mtxrGaugeValue = .1.3.6.1.4.1.14988.1.1.3.100.1.3.<idx>
		// mtxrGaugeType  = .1.3.6.1.4.1.14988.1.1.3.100.1.4.<idx> (1 = celsius)
		names := walkStringMap(agent, ".1.3.6.1.4.1.14988.1.1.3.100.1.2")
		vals := walkFloatMap(agent, ".1.3.6.1.4.1.14988.1.1.3.100.1.3")
		types := walkFloatMap(agent, ".1.3.6.1.4.1.14988.1.1.3.100.1.4")

		var best *float64
		for idx, val := range vals {
			name := strings.ToLower(names[idx])
			isTemp := types[idx] == 1 || strings.Contains(name, "temp")
			if !isTemp || val <= 0 {
				continue
			}
			c := val
			if c > 150 {
				c = c / 10.0
			}
			if c > 0 && c < 140 {
				if best == nil || strings.Contains(name, "cpu") || c > *best {
					vCopy := round1(c)
					best = &vCopy
				}
			}
		}
		if best != nil {
			snap.TempCelsius = best
		}
	}

	// Better model/version string if available
	if ver, ok := getScalarString(agent, ".1.3.6.1.4.1.14988.1.1.4.4.0"); ok && ver != "" {
		if snap.Model == "" {
			snap.Model = "RouterOS " + ver
		} else if !strings.Contains(snap.Model, ver) {
			snap.Model = snap.Model + " (v" + ver + ")"
		}
	}
}

func collectFortiGate(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// fgSysCpuUsage (.1.3.6.1.4.1.12356.101.4.1.3.0)
	// fgSysMemUsage (.1.3.6.1.4.1.12356.101.4.1.4.0)
	// fgSysMemCapacity (.1.3.6.1.4.1.12356.101.4.1.5.0) in KB
	// fgSysVersion (.1.3.6.1.4.1.12356.101.4.1.1.0)
	pkt, err := agent.Get([]string{
		".1.3.6.1.4.1.12356.101.4.1.3.0",
		".1.3.6.1.4.1.12356.101.4.1.4.0",
		".1.3.6.1.4.1.12356.101.4.1.5.0",
		".1.3.6.1.4.1.12356.101.4.1.1.0",
	})
	if err == nil {
		var memPct, memCapKB float64
		var hasMemPct, hasMemCap bool
		for _, pdu := range pkt.Variables {
			oid := strings.TrimPrefix(pdu.Name, ".")
			switch oid {
			case "1.3.6.1.4.1.12356.101.4.1.3.0":
				if v, ok := pduFloat(pdu); ok && v >= 0 && v <= 100 {
					snap.CPUPercent = ptrFloat(round1(v))
				}
			case "1.3.6.1.4.1.12356.101.4.1.4.0":
				if v, ok := pduFloat(pdu); ok && v >= 0 && v <= 100 {
					memPct = v
					hasMemPct = true
				}
			case "1.3.6.1.4.1.12356.101.4.1.5.0":
				if v, ok := pduFloat(pdu); ok && v > 0 {
					memCapKB = v
					hasMemCap = true
				}
			case "1.3.6.1.4.1.12356.101.4.1.1.0":
				if s := pduString(pdu); s != "" {
					snap.Model = summarizeModel(s)
				}
			}
		}
		if hasMemPct {
			snap.RAMPercent = ptrFloat(round1(memPct))
			if hasMemCap {
				totalMB := round1(memCapKB / 1024.0)
				usedMB := round1(totalMB * (memPct / 100.0))
				snap.RAMTotalMB = &totalMB
				snap.RAMUsedMB = &usedMB
			}
		}
	}

	// Hardware thermal sensors: fgHwSensorEntName (.2) & fgHwSensorEntValue (.3)
	names := walkStringMap(agent, ".1.3.6.1.4.1.12356.101.4.3.2.1.2")
	vals := walkStringMap(agent, ".1.3.6.1.4.1.12356.101.4.3.2.1.3")
	var best *float64
	for idx, raw := range vals {
		name := strings.ToLower(names[idx])
		if !strings.Contains(name, "temp") && !strings.Contains(name, "thermal") && !strings.Contains(name, "dts") && !strings.Contains(name, "cpu") {
			continue
		}
		v, err := parseLeadingFloat(raw)
		if err != nil || v <= 0 || v > 140 {
			continue
		}
		if best == nil || v > *best {
			c := round1(v)
			best = &c
		}
	}
	if best != nil {
		snap.TempCelsius = best
	}
}

func collectCisco(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: CISCO-PROCESS-MIB cpmCPUTotal5secRev -> cpmCPUTotal1minRev -> legacy avgBusy1
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.9.9.109.1.1.1.1.6"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.9.9.109.1.1.1.1.7"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if v, ok := getScalarFloat(agent, ".1.3.6.1.4.1.9.2.1.57.0"); ok && v >= 0 && v <= 100 {
		snap.CPUPercent = ptrFloat(round1(v))
	}

	// RAM: CISCO-MEMORY-POOL-MIB (pool 1 = Processor memory, or sum across pools)
	usedMap := walkFloatMap(agent, ".1.3.6.1.4.1.9.9.48.1.1.1.5")
	freeMap := walkFloatMap(agent, ".1.3.6.1.4.1.9.9.48.1.1.1.6")
	var totalUsed, totalFree float64
	if u, ok := usedMap["1"]; ok {
		totalUsed = u
		totalFree = freeMap["1"]
	} else {
		for idx, u := range usedMap {
			totalUsed += u
			totalFree += freeMap[idx]
		}
	}
	if totalUsed+totalFree > 0 {
		total := totalUsed + totalFree
		pct := round1((totalUsed / total) * 100.0)
		usedMB := round1(totalUsed / (1024.0 * 1024.0))
		totalMB := round1(total / (1024.0 * 1024.0))
		snap.RAMPercent = &pct
		snap.RAMUsedMB = &usedMB
		snap.RAMTotalMB = &totalMB
	}

	// Temperature: CISCO-ENVMON-MIB ciscoEnvMonTemperatureStatusValue
	temps := walkFloatMap(agent, ".1.3.6.1.4.1.9.9.13.1.3.1.3")
	var maxT *float64
	for _, t := range temps {
		if t > 0 && t < 140 {
			if maxT == nil || t > *maxT {
				c := round1(t)
				maxT = &c
			}
		}
	}
	if maxT != nil {
		snap.TempCelsius = maxT
	}
}

func collectUniFi(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: UCD-SNMP ssCpuIdle (100 - idle) -> hrProcessorLoad -> load average
	if idle, ok := getScalarFloat(agent, ".1.3.6.1.4.1.2021.11.11.0"); ok && idle >= 0 && idle <= 100 {
		snap.CPUPercent = ptrFloat(round1(100.0 - idle))
	} else if v, ok := walkAveragePercent(agent, ".1.3.6.1.2.1.25.3.3.1.2"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if loadInt, ok := getScalarFloat(agent, ".1.3.6.1.4.1.2021.10.1.5.1"); ok && loadInt >= 0 {
		pct := math.Min(100.0, loadInt) // laLoadInt is load * 100
		snap.CPUPercent = ptrFloat(round1(pct))
	}

	// RAM: UCD-SNMP-MIB memory scalars (KB)
	collectUCDMemory(agent, snap)

	// Temperature: LM-SENSORS-MIB (milli-°C)
	lmTemps := walkFloatMap(agent, ".1.3.6.1.4.1.2021.13.16.2.1.3")
	var maxT *float64
	for _, raw := range lmTemps {
		c := raw
		if c > 1000 {
			c = c / 1000.0
		} else if c > 150 {
			c = c / 10.0
		}
		if c > 0 && c < 140 {
			if maxT == nil || c > *maxT {
				v := round1(c)
				maxT = &v
			}
		}
	}
	if maxT != nil {
		snap.TempCelsius = maxT
	}
}

func collectRuijie(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: RUIJIE-PROCESS-MIB ruijieCPUUtilization5Sec / 1Min
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.4881.1.1.10.2.36.1.1.1"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.4881.1.1.10.2.36.1.1.2"); ok {
		snap.CPUPercent = ptrFloat(v)
	}

	// RAM: RUIJIE-MEMORY-MIB ruijieMemoryPoolCurrUtilization (%)
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.4881.1.1.10.2.35.1.1.1.3"); ok {
		snap.RAMPercent = ptrFloat(v)
	}

	// Temperature: RUIJIE-SYSTEM-MIB ruijieSystemTemperatureCurrent
	temps := walkFloatMap(agent, ".1.3.6.1.4.1.4881.1.1.10.2.1.1.23.1.3")
	var maxT *float64
	for _, t := range temps {
		if t > 0 && t < 140 {
			if maxT == nil || t > *maxT {
				c := round1(t)
				maxT = &c
			}
		}
	}
	if maxT != nil {
		snap.TempCelsius = maxT
	}
}

func collectTPLink(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: TPLINK-SYSMONITOR-MIB tpSysMonitorCpu5Seconds / 1Minute
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.11863.6.4.1.1.1.1.2"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.11863.6.4.1.1.1.1.3"); ok {
		snap.CPUPercent = ptrFloat(v)
	}

	// RAM: TPLINK-SYSMONITOR-MIB tpSysMonitorMemoryUtilization
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.4.1.11863.6.4.1.2.1.1.2"); ok {
		snap.RAMPercent = ptrFloat(v)
	}
}

func collectGeneric(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	// CPU: HOST-RESOURCES-MIB -> UCD-SNMP ssCpuIdle
	if v, ok := walkAveragePercent(agent, ".1.3.6.1.2.1.25.3.3.1.2"); ok {
		snap.CPUPercent = ptrFloat(v)
	} else if idle, ok := getScalarFloat(agent, ".1.3.6.1.4.1.2021.11.11.0"); ok && idle >= 0 && idle <= 100 {
		snap.CPUPercent = ptrFloat(round1(100.0 - idle))
	}

	// RAM: HOST-RESOURCES-MIB -> UCD-SNMP
	collectHostResourcesRAM(agent, snap)
	if snap.RAMPercent == nil {
		collectUCDMemory(agent, snap)
	}
}

// =============================================================================
// SHARED STANDARD MIB HELPERS
// =============================================================================

func collectHostResourcesRAM(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	types := walkStringMap(agent, ".1.3.6.1.2.1.25.2.3.1.2")
	descrs := walkStringMap(agent, ".1.3.6.1.2.1.25.2.3.1.3")
	units := walkFloatMap(agent, ".1.3.6.1.2.1.25.2.3.1.4")
	sizes := walkFloatMap(agent, ".1.3.6.1.2.1.25.2.3.1.5")
	useds := walkFloatMap(agent, ".1.3.6.1.2.1.25.2.3.1.6")

	for idx, sz := range sizes {
		if sz <= 0 {
			continue
		}
		typ := strings.TrimPrefix(types[idx], ".")
		descr := strings.ToLower(descrs[idx])
		isRAM := typ == "1.3.6.1.2.1.25.2.1.2" ||
			strings.Contains(descr, "physical memory") ||
			strings.Contains(descr, "main memory") ||
			descr == "ram"
		if !isRAM {
			continue
		}
		unit := units[idx]
		if unit <= 0 {
			unit = 1024
		}
		used := useds[idx]
		totalBytes := sz * unit
		usedBytes := used * unit
		if totalBytes <= 0 {
			continue
		}
		pct := round1(math.Min(100, math.Max(0, (usedBytes/totalBytes)*100.0)))
		usedMB := round1(usedBytes / (1024.0 * 1024.0))
		totalMB := round1(totalBytes / (1024.0 * 1024.0))
		snap.RAMPercent = &pct
		snap.RAMUsedMB = &usedMB
		snap.RAMTotalMB = &totalMB
		return
	}
}

func collectUCDMemory(agent *gosnmp.GoSNMP, snap *HealthSnapshot) {
	pkt, err := agent.Get([]string{
		".1.3.6.1.4.1.2021.4.5.0",  // memTotalReal (KB)
		".1.3.6.1.4.1.2021.4.6.0",  // memAvailReal (KB)
		".1.3.6.1.4.1.2021.4.14.0", // memBuffer (KB)
		".1.3.6.1.4.1.2021.4.15.0", // memCached (KB)
	})
	if err != nil {
		return
	}
	var totalKB, availKB, bufKB, cacheKB float64
	for _, pdu := range pkt.Variables {
		v, ok := pduFloat(pdu)
		if !ok {
			continue
		}
		switch strings.TrimPrefix(pdu.Name, ".") {
		case "1.3.6.1.4.1.2021.4.5.0":
			totalKB = v
		case "1.3.6.1.4.1.2021.4.6.0":
			availKB = v
		case "1.3.6.1.4.1.2021.4.14.0":
			bufKB = v
		case "1.3.6.1.4.1.2021.4.15.0":
			cacheKB = v
		}
	}
	if totalKB <= 0 {
		return
	}
	usedKB := totalKB - availKB - bufKB - cacheKB
	if usedKB < 0 {
		usedKB = totalKB - availKB
	}
	if usedKB < 0 {
		usedKB = 0
	}
	pct := round1(math.Min(100, (usedKB/totalKB)*100.0))
	usedMB := round1(usedKB / 1024.0)
	totalMB := round1(totalKB / 1024.0)
	snap.RAMPercent = &pct
	snap.RAMUsedMB = &usedMB
	snap.RAMTotalMB = &totalMB
}

// collectEntitySensorTemp reads ENTITY-SENSOR-MIB celsius sensors (type == 8).
func collectEntitySensorTemp(agent *gosnmp.GoSNMP) (float64, bool) {
	types := walkFloatMap(agent, ".1.3.6.1.2.1.99.1.1.1.1")
	if len(types) == 0 {
		return 0, false
	}
	vals := walkFloatMap(agent, ".1.3.6.1.2.1.99.1.1.1.4")
	precisions := walkFloatMap(agent, ".1.3.6.1.2.1.99.1.1.1.3")

	var maxT float64
	var found bool
	for idx, stype := range types {
		if stype != 8 { // 8 = celsius
			continue
		}
		raw, ok := vals[idx]
		if !ok || raw <= 0 {
			continue
		}
		prec := precisions[idx]
		val := raw
		if prec > 0 && prec <= 4 {
			val = raw / math.Pow10(int(prec))
		}
		if val > 0 && val < 140 {
			if !found || val > maxT {
				maxT = val
				found = true
			}
		}
	}
	if !found {
		return 0, false
	}
	return round1(maxT), true
}

// collectPortCounts counts active/total physical ports via IF-MIB.
func collectPortCounts(agent *gosnmp.GoSNMP) (up int, total int, ok bool) {
	statuses := walkFloatMap(agent, ".1.3.6.1.2.1.2.2.1.8") // ifOperStatus: 1 = up
	if len(statuses) == 0 {
		return 0, 0, false
	}
	types := walkFloatMap(agent, ".1.3.6.1.2.1.2.2.1.3") // ifType

	var physUp, physTotal, allUp, allTotal int
	for idx, st := range statuses {
		allTotal++
		if int(st) == 1 {
			allUp++
		}
		if t, hasType := types[idx]; hasType && isPhysicalPortType(int(t)) {
			physTotal++
			if int(st) == 1 {
				physUp++
			}
		}
	}
	if physTotal > 0 {
		return physUp, physTotal, true
	}
	return allUp, allTotal, true
}

func isPhysicalPortType(ifType int) bool {
	switch ifType {
	case 6, // ethernetCsmacd
		62,  // fastEther
		69,  // fastEtherFX
		71,  // ieee80211 (wireless radio)
		117: // gigabitEthernet
		return true
	}
	return false
}

// =============================================================================
// LOW-LEVEL SNMP WALK & PARSE UTILITIES
// =============================================================================

func getScalarFloat(agent *gosnmp.GoSNMP, oid string) (float64, bool) {
	pkt, err := agent.Get([]string{oid})
	if err != nil || len(pkt.Variables) == 0 {
		return 0, false
	}
	return pduFloat(pkt.Variables[0])
}

func getScalarString(agent *gosnmp.GoSNMP, oid string) (string, bool) {
	pkt, err := agent.Get([]string{oid})
	if err != nil || len(pkt.Variables) == 0 {
		return "", false
	}
	s := pduString(pkt.Variables[0])
	if s == "" {
		return "", false
	}
	return s, true
}

func walkAveragePercent(agent *gosnmp.GoSNMP, baseOID string) (float64, bool) {
	vals := walkFloatMap(agent, baseOID)
	var sum float64
	var count int
	for _, v := range vals {
		if v >= 0 && v <= 100 {
			sum += v
			count++
		}
	}
	if count == 0 {
		return 0, false
	}
	return round1(sum / float64(count)), true
}

func walkFloatMap(agent *gosnmp.GoSNMP, baseOID string) map[string]float64 {
	res := map[string]float64{}
	_ = agent.Walk(baseOID, func(pdu gosnmp.SnmpPDU) error {
		if v, ok := pduFloat(pdu); ok {
			res[oidSuffix(baseOID, pdu.Name)] = v
		}
		return nil
	})
	return res
}

func walkStringMap(agent *gosnmp.GoSNMP, baseOID string) map[string]string {
	res := map[string]string{}
	_ = agent.Walk(baseOID, func(pdu gosnmp.SnmpPDU) error {
		if s := pduString(pdu); s != "" {
			res[oidSuffix(baseOID, pdu.Name)] = s
		}
		return nil
	})
	return res
}

func oidSuffix(baseOID, fullOID string) string {
	b := strings.TrimPrefix(baseOID, ".")
	f := strings.TrimPrefix(fullOID, ".")
	if strings.HasPrefix(f, b+".") {
		return strings.TrimPrefix(f, b+".")
	}
	parts := strings.Split(f, ".")
	return parts[len(parts)-1]
}

func pduFloat(pdu gosnmp.SnmpPDU) (float64, bool) {
	switch pdu.Type {
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.Null, gosnmp.EndOfMibView:
		return 0, false
	case gosnmp.OctetString:
		if b, ok := pdu.Value.([]byte); ok {
			if v, err := parseLeadingFloat(string(b)); err == nil {
				return v, true
			}
		}
		return 0, false
	}
	bi := gosnmp.ToBigInt(pdu.Value)
	if bi == nil {
		return 0, false
	}
	f, _ := bi.Float64()
	return f, true
}

func pduUint64(pdu gosnmp.SnmpPDU) (uint64, bool) {
	switch pdu.Type {
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.Null, gosnmp.EndOfMibView:
		return 0, false
	}
	bi := gosnmp.ToBigInt(pdu.Value)
	if bi == nil || bi.Sign() < 0 {
		return 0, false
	}
	return bi.Uint64(), true
}

func pduString(pdu gosnmp.SnmpPDU) string {
	switch pdu.Type {
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.Null, gosnmp.EndOfMibView:
		return ""
	case gosnmp.OctetString:
		if b, ok := pdu.Value.([]byte); ok {
			return strings.TrimSpace(string(b))
		}
	}
	return strings.TrimSpace(fmt.Sprintf("%v", pdu.Value))
}

func parseLeadingFloat(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	// Strip units like "42.5 C" or "42C"
	end := 0
	for end < len(s) {
		ch := s[end]
		if (ch >= '0' && ch <= '9') || ch == '.' || (end == 0 && (ch == '-' || ch == '+')) {
			end++
		} else {
			break
		}
	}
	if end == 0 {
		return 0, fmt.Errorf("no numeric prefix in %q", raw)
	}
	return strconv.ParseFloat(s[:end], 64)
}

func normalizeTenthsCelsius(v float64) float64 {
	if v > 150 {
		return round1(v / 10.0)
	}
	return round1(v)
}

func summarizeModel(sysDescr string) string {
	s := strings.TrimSpace(sysDescr)
	if s == "" {
		return ""
	}
	// Take first line only and cap length cleanly
	if idx := strings.IndexAny(s, "\r\n"); idx != -1 {
		s = strings.TrimSpace(s[:idx])
	}
	if len(s) > 90 {
		return s[:87] + "..."
	}
	return s
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func ptrFloat(v float64) *float64 {
	return &v
}
