package logcollector

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"opennetwork/internal/db"

	"github.com/jackc/pgx/v5"
)

const (
	DefaultSyslogPort = 5514
	ingestQueueCap    = 8192
	flushBatchMax     = 200
	flushInterval     = 400 * time.Millisecond
)

var (
	ingestCh = make(chan LogEntry, ingestQueueCap)

	srcMu            sync.RWMutex
	sourcesByIP      = map[string]LogSource{}
	sourcesByID      = map[int64]LogSource{}
	acceptUnreg      = true
	recordingEnabled = true

	pollMu         sync.Mutex
	nextPollByID   = map[int64]time.Time{}
	pollingByID    = map[int64]bool{}

	statusMu       sync.RWMutex
	listenerPort   = DefaultSyslogPort
	udpListening   = false
	tcpListening   = false
	lastListenErr  = ""
	ingestedCount  atomic.Int64
	seenSenderIPs  = map[string]bool{}
)

// Start launches the Syslog UDP/TCP receivers, batch PostgreSQL writer, and UniFi API poller.
func Start() {
	port := DefaultSyslogPort
	if raw := strings.TrimSpace(os.Getenv("SYSLOG_PORT")); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil && p > 0 && p <= 65535 {
			port = p
		}
	}
	statusMu.Lock()
	listenerPort = port
	statusMu.Unlock()

	ReloadSources()

	go runBatchFlusher()
	go runUDPListener(port)
	go runTCPListener(port)
	go runUniFiScheduler()

	log.Printf("[logcollector] Router Log Collector (Tool 5) started (Syslog UDP/TCP :%d + UniFi API poller)", port)
}

// GetStatus returns live collector & syslog listener status.
func GetStatus() ListenerStatus {
	statusMu.RLock()
	port := listenerPort
	udp := udpListening
	tcp := tcpListening
	lerr := lastListenErr
	statusMu.RUnlock()

	srcMu.RLock()
	unreg := acceptUnreg
	rec := recordingEnabled
	srcMu.RUnlock()

	return ListenerStatus{
		Port:                   port,
		RecordingEnabled:       rec,
		UDPListening:           udp,
		TCPListening:           tcp,
		AcceptUnregistered:     unreg,
		QueueDepth:             len(ingestCh),
		TotalIngestedSinceBoot: ingestedCount.Load(),
		LastError:              lerr,
	}
}

// ReloadSources refreshes the in-memory source lookup map and collector config from PostgreSQL.
func ReloadSources() {
	if db.DB == nil {
		return
	}

	unreg := true
	var val string
	if err := db.DB.QueryRow(`SELECT value FROM settings WHERE key = 'log_accept_unregistered'`).Scan(&val); err == nil {
		unreg = strings.ToLower(strings.TrimSpace(val)) != "false"
	}

	rec := true
	var recVal string
	if err := db.DB.QueryRow(`SELECT value FROM settings WHERE key = 'log_recording_enabled'`).Scan(&recVal); err == nil {
		rec = strings.ToLower(strings.TrimSpace(recVal)) != "false"
	}

	rows, err := db.DB.Query(`
		SELECT id, name, vendor, ingest_mode, source_ip, api_url, api_site,
		       api_username, api_password, api_key, tls_skip_verify, poll_interval_sec, enabled
		FROM log_sources`)
	if err != nil {
		log.Printf("[logcollector] failed reloading log_sources: %v", err)
		return
	}
	defer rows.Close()

	byIP := map[string]LogSource{}
	byID := map[int64]LogSource{}
	for rows.Next() {
		var s LogSource
		var tlsInt, enInt int
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Vendor, &s.IngestMode, &s.SourceIP, &s.APIURL, &s.APISite,
			&s.APIUsername, &s.APIPassword, &s.APIKey, &tlsInt, &s.PollIntervalSec, &enInt,
		); err != nil {
			continue
		}
		s.TLSSkipVerify = tlsInt == 1
		s.Enabled = enInt == 1
		s.Vendor = NormalizeVendor(s.Vendor)
		s.IngestMode = NormalizeIngestMode(s.Vendor, s.IngestMode)
		byID[s.ID] = s
		if ip := strings.TrimSpace(s.SourceIP); ip != "" {
			byIP[ip] = s
		}
	}

	srcMu.Lock()
	sourcesByIP = byIP
	sourcesByID = byID
	acceptUnreg = unreg
	recordingEnabled = rec
	srcMu.Unlock()
}

func lookupSourceByIP(ip string) (*LogSource, bool, bool) {
	srcMu.RLock()
	defer srcMu.RUnlock()
	if s, ok := sourcesByIP[ip]; ok {
		cp := s
		return &cp, acceptUnreg, recordingEnabled
	}
	return nil, acceptUnreg, recordingEnabled
}

func runUDPListener(port int) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: port}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Printf("[logcollector] UDP :%d listen error: %v", port, err)
		statusMu.Lock()
		lastListenErr = fmt.Sprintf("UDP:%d %v", port, err)
		statusMu.Unlock()
		return
	}
	defer conn.Close()
	_ = conn.SetReadBuffer(4 * 1024 * 1024)

	statusMu.Lock()
	udpListening = true
	statusMu.Unlock()

	buf := make([]byte, 65535)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		if n == 0 {
			continue
		}
		senderIP := remote.IP.String()
		raw := string(buf[:n])
		handleIncomingSyslog(raw, senderIP, ProtoSyslogUDP)
	}
}

func runTCPListener(port int) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Printf("[logcollector] TCP :%d listen error: %v", port, err)
		statusMu.Lock()
		lastListenErr = fmt.Sprintf("TCP:%d %v", port, err)
		statusMu.Unlock()
		return
	}
	defer ln.Close()

	statusMu.Lock()
	tcpListening = true
	statusMu.Unlock()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleTCPConn(conn)
	}
}

func handleTCPConn(conn net.Conn) {
	defer conn.Close()
	senderIP := ""
	if host, _, err := net.SplitHostPort(conn.RemoteAddr().String()); err == nil {
		senderIP = host
	}
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 64*1024), 512*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			handleIncomingSyslog(line, senderIP, ProtoSyslogTCP)
		}
	}
}

func handleIncomingSyslog(raw, senderIP, proto string) {
	senderIP = strings.TrimPrefix(strings.TrimSpace(senderIP), "::ffff:")
	src, allowUnreg, recEnabled := lookupSourceByIP(senderIP)

	statusMu.Lock()
	if !seenSenderIPs[senderIP] {
		seenSenderIPs[senderIP] = true
		matched := "unregistered"
		if src != nil {
			matched = fmt.Sprintf("source=%q (%s)", src.Name, src.Vendor)
		}
		log.Printf("[logcollector] First %s syslog received from %s (%s, recording=%v)", proto, senderIP, matched, recEnabled)
	}
	statusMu.Unlock()

	if !recEnabled {
		return
	}
	if src != nil && !src.Enabled {
		return
	}
	if src == nil && !allowUnreg {
		return
	}
	entry := ParseSyslogMessage(raw, senderIP, proto, src)
	Enqueue(entry)
}

// Enqueue pushes a parsed LogEntry into the async batch ingestion pipeline.
func Enqueue(entry LogEntry) {
	select {
	case ingestCh <- entry:
	default:
		// Drop oldest only under extreme overload to protect app memory
		select {
		case <-ingestCh:
		default:
		}
		ingestCh <- entry
	}
}

func runBatchFlusher() {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]LogEntry, 0, flushBatchMax)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := PersistBatch(batch); err != nil {
			log.Printf("[logcollector] batch flush error (%d logs): %v", len(batch), err)
		}
		batch = batch[:0]
	}

	for {
		select {
		case e := <-ingestCh:
			batch = append(batch, e)
			if len(batch) >= flushBatchMax {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// PersistBatch writes a slice of LogEntry records into PostgreSQL (using pgxpool CopyFrom
// for high-speed syslog inserts and ON CONFLICT DO NOTHING for deduplicated API events)
// and broadcasts them to the Redis Live Tail stream.
func PersistBatch(entries []LogEntry) error {
	if db.DB == nil || len(entries) == 0 {
		return nil
	}

	var bulkEntries []LogEntry
	var dedupEntries []LogEntry
	for _, e := range entries {
		if e.ExternalID != "" {
			dedupEntries = append(dedupEntries, e)
		} else {
			bulkEntries = append(bulkEntries, e)
		}
	}

	sourceHits := map[int64]int64{}
	var published []LogEntry

	// 1. High-throughput bulk path via pgxpool CopyFrom (for syslog entries)
	if len(bulkEntries) > 0 {
		if db.Pool != nil {
			rows := make([][]any, 0, len(bulkEntries))
			for _, e := range bulkEntries {
				extraBytes, _ := json.Marshal(e.Extra)
				if len(extraBytes) == 0 || string(extraBytes) == "null" {
					extraBytes = []byte("{}")
				}
				rows = append(rows, []any{
					e.SourceID, e.SourceName, e.SourceIP, e.Vendor, e.ProtocolIngest,
					e.Timestamp.UTC(), e.Severity, e.Category, e.Action,
					e.SrcIP, e.SrcPort, e.DstIP, e.DstPort, e.NetProto,
					e.MACAddress, e.Username, e.Hostname, e.AppName,
					e.Message, e.RawMessage, string(extraBytes),
				})
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			_, err := db.Pool.CopyFrom(
				ctx,
				pgx.Identifier{"router_logs"},
				[]string{
					"source_id", "source_name", "source_ip", "vendor", "protocol_ingest",
					"timestamp", "severity", "category", "action",
					"src_ip", "src_port", "dst_ip", "dst_port", "net_proto",
					"mac_address", "username", "hostname", "app_name",
					"message", "raw_message", "extra_json",
				},
				pgx.CopyFromRows(rows),
			)
			cancel()
			if err != nil {
				return err
			}
			for _, e := range bulkEntries {
				if e.SourceID != nil {
					sourceHits[*e.SourceID]++
				}
				published = append(published, e)
			}
		} else {
			// Fallback path (e.g., unit tests where Pool is nil)
			for _, e := range bulkEntries {
				if err := insertSingleLog(e, false); err == nil {
					if e.SourceID != nil {
						sourceHits[*e.SourceID]++
					}
					published = append(published, e)
				}
			}
		}
	}

	// 2. Deduplicated path (UniFi API events & alarms)
	for _, e := range dedupEntries {
		inserted, err := insertDedupLog(e)
		if err != nil {
			log.Printf("[logcollector] insert dedup log error: %v", err)
			continue
		}
		if inserted {
			if e.SourceID != nil {
				sourceHits[*e.SourceID]++
			}
			published = append(published, e)
		}
	}

	// 3. Update per-source ingested counters & last_log_at
	now := time.Now().UTC()
	for sid, count := range sourceHits {
		_, _ = db.DB.Exec(
			`UPDATE log_sources SET logs_ingested = logs_ingested + ?, last_log_at = ? WHERE id = ?`,
			count, now, sid,
		)
	}

	// 4. Publish newly stored logs to Redis Pub/Sub for SSE Live Tail
	if len(published) > 0 {
		ingestedCount.Add(int64(len(published)))
		for _, e := range published {
			if raw, err := json.Marshal(e); err == nil {
				db.PublishLiveLog(raw)
			}
		}
	}

	return nil
}

func insertSingleLog(e LogEntry, withExternalID bool) error {
	extraBytes, _ := json.Marshal(e.Extra)
	if len(extraBytes) == 0 || string(extraBytes) == "null" {
		extraBytes = []byte("{}")
	}
	var extVal interface{} = nil
	if withExternalID && e.ExternalID != "" {
		extVal = e.ExternalID
	}
	_, err := db.DB.Exec(`
		INSERT INTO router_logs (
			source_id, source_name, source_ip, vendor, protocol_ingest,
			timestamp, severity, category, action,
			src_ip, src_port, dst_ip, dst_port, net_proto,
			mac_address, username, hostname, app_name,
			message, raw_message, extra_json, external_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?)`,
		e.SourceID, e.SourceName, e.SourceIP, e.Vendor, e.ProtocolIngest,
		e.Timestamp.UTC(), e.Severity, e.Category, e.Action,
		e.SrcIP, e.SrcPort, e.DstIP, e.DstPort, e.NetProto,
		e.MACAddress, e.Username, e.Hostname, e.AppName,
		e.Message, e.RawMessage, string(extraBytes), extVal,
	)
	return err
}

func insertDedupLog(e LogEntry) (bool, error) {
	extraBytes, _ := json.Marshal(e.Extra)
	if len(extraBytes) == 0 || string(extraBytes) == "null" {
		extraBytes = []byte("{}")
	}
	res, err := db.DB.Exec(`
		INSERT INTO router_logs (
			source_id, source_name, source_ip, vendor, protocol_ingest,
			timestamp, severity, category, action,
			src_ip, src_port, dst_ip, dst_port, net_proto,
			mac_address, username, hostname, app_name,
			message, raw_message, extra_json, external_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?)
		ON CONFLICT (source_id, external_id) WHERE external_id IS NOT NULL DO NOTHING`,
		e.SourceID, e.SourceName, e.SourceIP, e.Vendor, e.ProtocolIngest,
		e.Timestamp.UTC(), e.Severity, e.Category, e.Action,
		e.SrcIP, e.SrcPort, e.DstIP, e.DstPort, e.NetProto,
		e.MACAddress, e.Username, e.Hostname, e.AppName,
		e.Message, e.RawMessage, string(extraBytes), e.ExternalID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func runUniFiScheduler() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	reloadTick := 0
	for range ticker.C {
		reloadTick++
		if reloadTick%3 == 0 {
			ReloadSources()
		}

		srcMu.RLock()
		rec := recordingEnabled
		var targets []LogSource
		if rec {
			for _, s := range sourcesByID {
				if s.Enabled && IsUniFiVendor(s.Vendor) && (s.IngestMode == IngestAPI || s.IngestMode == IngestBoth) && s.APIURL != "" {
					targets = append(targets, s)
				}
			}
		}
		srcMu.RUnlock()

		now := time.Now()
		for _, src := range targets {
			interval := src.PollIntervalSec
			if interval < 15 {
				interval = 60
			}
			pollMu.Lock()
			if pollingByID[src.ID] || now.Before(nextPollByID[src.ID]) {
				pollMu.Unlock()
				continue
			}
			pollingByID[src.ID] = true
			nextPollByID[src.ID] = now.Add(time.Duration(interval) * time.Second)
			pollMu.Unlock()

			go func(s LogSource) {
				defer func() {
					pollMu.Lock()
					pollingByID[s.ID] = false
					pollMu.Unlock()
				}()
				_, _ = pollAndRecordUniFi(s)
			}(src)
		}
	}
}

// PollSourceNow triggers an immediate UniFi API poll for a single source ID.
func PollSourceNow(sourceID int64) (int, error) {
	ReloadSources()
	srcMu.RLock()
	src, ok := sourcesByID[sourceID]
	srcMu.RUnlock()
	if !ok {
		return 0, fmt.Errorf("log source %d not found", sourceID)
	}
	if !IsUniFiVendor(src.Vendor) {
		return 0, fmt.Errorf("source %q uses syslog push and does not support API polling", src.Name)
	}
	return pollAndRecordUniFi(src)
}

func pollAndRecordUniFi(src LogSource) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	entries, err := PollUniFiSource(ctx, src)
	if err != nil {
		if db.DB != nil {
			_, _ = db.DB.Exec(
				`UPDATE log_sources SET last_poll_status = 'error', last_poll_error = ? WHERE id = ?`,
				err.Error(), src.ID,
			)
		}
		return 0, err
	}

	if err := PersistBatch(entries); err != nil {
		if db.DB != nil {
			_, _ = db.DB.Exec(
				`UPDATE log_sources SET last_poll_status = 'error', last_poll_error = ? WHERE id = ?`,
				err.Error(), src.ID,
			)
		}
		return 0, err
	}

	if db.DB != nil {
		_, _ = db.DB.Exec(
			`UPDATE log_sources SET last_poll_status = 'ok', last_poll_error = '' WHERE id = ?`,
			src.ID,
		)
	}
	return len(entries), nil
}

// IngestTestSample generates a realistic vendor syslog entry and persists it immediately
// through the real parser + PostgreSQL + Redis Live Tail pipeline.
func IngestTestSample(vendor string) (LogEntry, error) {
	v := NormalizeVendor(vendor)
	now := time.Now().UTC()

	var raw, senderIP string
	var src LogSource
	switch v {
	case VendorFortiGate:
		senderIP = "10.10.1.1"
		src = LogSource{Name: "FG-School-Core (Sample)", Vendor: VendorFortiGate, SourceIP: senderIP}
		raw = fmt.Sprintf(
			`<188>date=%s time=%s devname="FG-School-Core" devid="FGT60F-SAMPLE" logid="0316013056" type="utm" subtype="webfilter" level="warning" vd="root" srcip=192.168.50.114 srcport=51422 srcintf="student-vlan" dstip=104.18.26.120 dstport=443 dstintf="wan1" proto=6 action="blocked" policyid=14 service="HTTPS" user="student-lab12" srcmac="a4:83:e7:2b:11:9c" hostname="tiktok.com" app="TikTok" msg="URL belongs to a denied category in school policy"`,
			now.Format("2006-01-02"), now.Format("15:04:05"),
		)
	case VendorUniFiOS, VendorUniFiDocker:
		senderIP = "192.168.1.1"
		src = LogSource{Name: "UniFi-Gateway (Sample)", Vendor: v, SourceIP: senderIP}
		raw = `<132>UniFi-UDM kernel: [LAN_IN-2001-D] IN=br20 OUT=eth8 MAC=a4:83:e7:2b:11:9c SRC=192.168.20.88 DST=185.220.101.4 PROTO=TCP SPT=54901 DPT=9001`
	default:
		senderIP = "192.168.88.1"
		src = LogSource{Name: "MikroTik-Core (Sample)", Vendor: VendorMikroTik, SourceIP: senderIP}
		raw = `<132>firewall,info forward: in:vlan-students out:ether1-wan, connection-state:new src-mac a4:83:e7:2b:11:9c, proto TCP (SYN), 192.168.88.45:54321->142.250.190.78:443, len 60 [policy-drop]`
	}

	entry := ParseSyslogMessage(raw, senderIP, ProtoSyslogUDP, &src)
	entry.SourceID = nil // Sample entry is not bound to a persisted source_id
	if err := PersistBatch([]LogEntry{entry}); err != nil {
		return entry, err
	}
	return entry, nil
}

// Helper for nullable SQL timestamp scanning
func NullableTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}
