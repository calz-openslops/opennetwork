// Package speedtest implements Tool 4 (Speed Test):
// a pure-Go global & local bandwidth test engine supporting Speedtest.net
// servers across countries (Cambodia, Hong Kong, Singapore, US, Europe, etc.)
// as well as Cloudflare Global Edge fallback.
package speedtest

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"opennetwork/internal/db"
)

const (
	ProviderOokla      = "ookla"
	ProviderCloudflare = "cloudflare"
	TimeLayout         = "2006-01-02 15:04:05"
)

// Server describes a speed test endpoint.
type Server struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"` // city
	Sponsor     string   `json:"sponsor"`
	Country     string   `json:"country"`
	CountryCode string   `json:"country_code"`
	Host        string   `json:"host"`
	URL         string   `json:"url"`
	DistanceKm  float64  `json:"distance_km"`
	Provider    string   `json:"provider"` // ookla | cloudflare
	LatencyMs   *float64 `json:"latency_ms,omitempty"`
}

// CurvePoint represents a real-time throughput sample during a test.
type CurvePoint struct {
	ElapsedSec float64 `json:"t"`
	Phase      string  `json:"phase"` // download | upload
	Mbps       float64 `json:"mbps"`
}

// Result is the persisted outcome of a speed test run.
type Result struct {
	ID              int64   `json:"id"`
	ServerID        string  `json:"server_id"`
	ServerName      string  `json:"server_name"`
	Sponsor         string  `json:"sponsor"`
	City            string  `json:"city"`
	Country         string  `json:"country"`
	CountryCode     string  `json:"country_code"`
	IsLocal         bool    `json:"is_local"`
	PingMs          float64 `json:"ping_ms"`
	JitterMs        float64 `json:"jitter_ms"`
	DownloadMbps    float64 `json:"download_mbps"`
	UploadMbps      float64 `json:"upload_mbps"`
	BytesDownloaded int64   `json:"bytes_downloaded"`
	BytesUploaded   int64   `json:"bytes_uploaded"`
	Timestamp       string  `json:"timestamp"`
}

// JobStatus is returned to the UI while polling an active or completed test.
type JobStatus struct {
	JobID            string       `json:"job_id"`
	Phase            string       `json:"phase"` // resolving | ping | download | upload | done | error | cancelled
	ProgressPct      int          `json:"progress_pct"`
	Server           Server       `json:"server"`
	IsLocal          bool         `json:"is_local"`
	PingMs           float64      `json:"ping_ms"`
	JitterMs         float64      `json:"jitter_ms"`
	LiveDownloadMbps float64      `json:"live_download_mbps"`
	LiveUploadMbps   float64      `json:"live_upload_mbps"`
	DownloadMbps     float64      `json:"download_mbps"`
	UploadMbps       float64      `json:"upload_mbps"`
	BytesDownloaded  int64        `json:"bytes_downloaded"`
	BytesUploaded    int64        `json:"bytes_uploaded"`
	Curve            []CurvePoint `json:"curve"`
	Done             bool         `json:"done"`
	Error            string       `json:"error,omitempty"`
	Result           *Result      `json:"result,omitempty"`
}

type jobEntry struct {
	mu        sync.Mutex
	status    JobStatus
	cancel    context.CancelFunc
	createdAt time.Time
}

type serverCacheEntry struct {
	servers   []Server
	fetchedAt time.Time
}

var (
	jobsMu      sync.RWMutex
	jobs        = map[string]*jobEntry{}
	cacheMu     sync.RWMutex
	serverCache = map[string]serverCacheEntry{}

	// Pre-generated 2MB incompressible random upload chunk reused safely across workers
	uploadChunkOnce sync.Once
	uploadChunkData []byte
)

func getUploadChunk() []byte {
	uploadChunkOnce.Do(func() {
		uploadChunkData = make([]byte, 2*1024*1024)
		_, _ = rand.Read(uploadChunkData)
	})
	return uploadChunkData
}

// CloudflareServer returns the built-in Cloudflare Global Edge speedtest target.
func CloudflareServer() Server {
	return Server{
		ID:          "cloudflare-edge",
		Name:        "Global Anycast Edge",
		Sponsor:     "Cloudflare",
		Country:     "Global",
		CountryCode: "GL",
		Host:        "speed.cloudflare.com",
		URL:         "https://speed.cloudflare.com/",
		Provider:    ProviderCloudflare,
	}
}

// FetchServers queries Speedtest.net's public server directory for a country/city/ISP.
func FetchServers(search string, limit int) ([]Server, error) {
	q := strings.TrimSpace(search)
	if limit <= 0 || limit > 30 {
		limit = 15
	}
	cacheKey := strings.ToLower(q) + ":" + fmt.Sprintf("%d", limit)

	cacheMu.RLock()
	if entry, ok := serverCache[cacheKey]; ok && time.Since(entry.fetchedAt) < 10*time.Minute {
		out := make([]Server, len(entry.servers))
		copy(out, entry.servers)
		cacheMu.RUnlock()
		return out, nil
	}
	cacheMu.RUnlock()

	endpoint := fmt.Sprintf("https://www.speedtest.net/api/js/servers?engine=js&limit=%d", limit)
	if q != "" {
		endpoint += "&search=" + url.QueryEscape(q)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "opennetwork-speedtest/0.1.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed fetching speedtest servers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server directory returned HTTP %d", resp.StatusCode)
	}

	var raw []struct {
		ID       string      `json:"id"`
		Name     string      `json:"name"`
		Sponsor  string      `json:"sponsor"`
		Country  string      `json:"country"`
		CC       string      `json:"cc"`
		Host     string      `json:"host"`
		URL      string      `json:"url"`
		Distance interface{} `json:"distance"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2*1024*1024)).Decode(&raw); err != nil {
		return nil, fmt.Errorf("invalid server list response: %w", err)
	}

	servers := make([]Server, 0, len(raw))
	for _, r := range raw {
		if r.URL == "" {
			continue
		}
		var dist float64
		switch v := r.Distance.(type) {
		case float64:
			dist = v
		}
		servers = append(servers, Server{
			ID:          r.ID,
			Name:        strings.TrimSpace(r.Name),
			Sponsor:     strings.TrimSpace(r.Sponsor),
			Country:     strings.TrimSpace(r.Country),
			CountryCode: strings.ToUpper(strings.TrimSpace(r.CC)),
			Host:        strings.TrimSpace(r.Host),
			URL:         strings.TrimSpace(r.URL),
			DistanceKm:  math.Round(dist),
			Provider:    ProviderOokla,
		})
	}

	cacheMu.Lock()
	serverCache[cacheKey] = serverCacheEntry{servers: servers, fetchedAt: time.Now()}
	cacheMu.Unlock()

	return servers, nil
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        32,
			MaxIdleConnsPerHost: 16,
			IdleConnTimeout:     30 * time.Second,
			DisableCompression:  true,
		},
	}
}

func ooklaBaseURL(rawURL string) string {
	idx := strings.LastIndex(rawURL, "/")
	if idx <= 0 {
		return strings.TrimRight(rawURL, "/") + "/"
	}
	return rawURL[:idx+1]
}

// PingServer resolves any redirect on the target server and measures HTTP RTT latency & jitter.
func PingServer(ctx context.Context, srv Server) (float64, float64, string, error) {
	client := newHTTPClient(6 * time.Second)
	var latencyURL string
	if srv.Provider == ProviderCloudflare {
		latencyURL = "https://speed.cloudflare.com/__down?bytes=0"
	} else {
		latencyURL = ooklaBaseURL(srv.URL) + "latency.txt"
	}

	// Warmup request: establishes TCP/TLS and captures final post-redirect URL
	resolvedBase := ooklaBaseURL(srv.URL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latencyURL, nil)
	if err != nil {
		return 0, 0, "", err
	}
	req.Header.Set("User-Agent", "opennetwork-speedtest/0.1.1")

	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, "", err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return 0, 0, "", fmt.Errorf("server returned HTTP %d", resp.StatusCode)
	}
	if resp.Request != nil && resp.Request.URL != nil && srv.Provider != ProviderCloudflare {
		resolvedBase = ooklaBaseURL(resp.Request.URL.String())
		latencyURL = resolvedBase + "latency.txt"
	}

	// Measure 5 sequential RTT samples over the reused keep-alive connection
	const samples = 5
	rtts := make([]float64, 0, samples)
	for i := 0; i < samples; i++ {
		if ctx.Err() != nil {
			return 0, 0, resolvedBase, ctx.Err()
		}
		sep := "?"
		if strings.Contains(latencyURL, "?") {
			sep = "&"
		}
		u := fmt.Sprintf("%s%sr=%d", latencyURL, sep, time.Now().UnixNano())
		r, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		r.Header.Set("User-Agent", "opennetwork-speedtest/0.1.1")
		start := time.Now()
		res, err := client.Do(r)
		elapsed := float64(time.Since(start).Microseconds()) / 1000.0
		if err != nil {
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		res.Body.Close()
		if res.StatusCode < 400 {
			rtts = append(rtts, elapsed)
		}
	}

	if len(rtts) == 0 {
		return 0, 0, resolvedBase, errors.New("server did not respond to latency probes")
	}

	sum := 0.0
	for _, v := range rtts {
		sum += v
	}
	avg := sum / float64(len(rtts))

	jitter := 0.0
	if len(rtts) > 1 {
		diffSum := 0.0
		for i := 1; i < len(rtts); i++ {
			diffSum += math.Abs(rtts[i] - rtts[i-1])
		}
		jitter = diffSum / float64(len(rtts)-1)
	}

	return round2(avg), round2(jitter), resolvedBase, nil
}

// StartJob starts an asynchronous speed test and returns its job ID.
func StartJob(srv Server, isLocal bool, streams, durationSec int) string {
	if streams < 1 {
		streams = 6
	}
	if streams > 8 {
		streams = 8
	}
	if durationSec < 4 {
		durationSec = 8
	}
	if durationSec > 20 {
		durationSec = 20
	}

	randBytes := make([]byte, 8)
	_, _ = rand.Read(randBytes)
	jobID := hex.EncodeToString(randBytes)

	ctx, cancel := context.WithCancel(context.Background())
	entry := &jobEntry{
		cancel:    cancel,
		createdAt: time.Now(),
		status: JobStatus{
			JobID:       jobID,
			Phase:       "ping",
			ProgressPct: 2,
			Server:      srv,
			IsLocal:     isLocal,
			Curve:       []CurvePoint{},
		},
	}

	jobsMu.Lock()
	// Prune old completed jobs (> 30 min)
	for id, j := range jobs {
		if time.Since(j.createdAt) > 30*time.Minute {
			delete(jobs, id)
		}
	}
	jobs[jobID] = entry
	jobsMu.Unlock()

	go runJob(ctx, entry, srv, isLocal, streams, durationSec)
	return jobID
}

// GetJobStatus returns a snapshot of a speed test job.
func GetJobStatus(jobID string) (JobStatus, bool) {
	jobsMu.RLock()
	entry, ok := jobs[jobID]
	jobsMu.RUnlock()
	if !ok {
		return JobStatus{}, false
	}
	entry.mu.Lock()
	defer entry.mu.Unlock()
	st := entry.status
	curveCopy := make([]CurvePoint, len(st.Curve))
	copy(curveCopy, st.Curve)
	st.Curve = curveCopy
	return st, true
}

// CancelJob aborts a running speed test job.
func CancelJob(jobID string) bool {
	jobsMu.RLock()
	entry, ok := jobs[jobID]
	jobsMu.RUnlock()
	if !ok {
		return false
	}
	entry.cancel()
	entry.mu.Lock()
	if !entry.status.Done {
		entry.status.Phase = "cancelled"
		entry.status.Done = true
	}
	entry.mu.Unlock()
	return true
}

type countingReader struct {
	r     io.Reader
	total *atomic.Int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		c.total.Add(int64(n))
	}
	return n, err
}

func runJob(ctx context.Context, entry *jobEntry, srv Server, isLocal bool, streams, durationSec int) {
	fail := func(msg string) {
		entry.mu.Lock()
		if ctx.Err() != nil {
			entry.status.Phase = "cancelled"
		} else {
			entry.status.Phase = "error"
			entry.status.Error = msg
		}
		entry.status.Done = true
		entry.mu.Unlock()
	}

	// --- PHASE 1: PING & JITTER ---
	pingMs, jitterMs, resolvedBase, err := PingServer(ctx, srv)
	if err != nil {
		fail(fmt.Sprintf("Server unreachable: %v", err))
		return
	}
	entry.mu.Lock()
	entry.status.PingMs = pingMs
	entry.status.JitterMs = jitterMs
	entry.status.Phase = "download"
	entry.status.ProgressPct = 10
	entry.mu.Unlock()

	// --- PHASE 2: DOWNLOAD ---
	dlMbps, dlBytes, err := measureDownload(ctx, entry, srv, resolvedBase, streams, durationSec)
	if err != nil {
		fail(fmt.Sprintf("Download test failed: %v", err))
		return
	}
	entry.mu.Lock()
	entry.status.DownloadMbps = dlMbps
	entry.status.LiveDownloadMbps = dlMbps
	entry.status.BytesDownloaded = dlBytes
	entry.status.Phase = "upload"
	entry.status.ProgressPct = 55
	entry.mu.Unlock()

	// --- PHASE 3: UPLOAD ---
	upStreams := streams
	if upStreams > 4 {
		upStreams = 4
	}
	ulMbps, ulBytes, err := measureUpload(ctx, entry, srv, resolvedBase, upStreams, durationSec)
	if err != nil {
		fail(fmt.Sprintf("Upload test failed: %v", err))
		return
	}

	// --- SAVE RESULT TO SQLITE ---
	nowStr := time.Now().UTC().Format(TimeLayout)
	res := &Result{
		ServerID:        srv.ID,
		ServerName:      fmt.Sprintf("%s (%s)", srv.Sponsor, srv.Name),
		Sponsor:         srv.Sponsor,
		City:            srv.Name,
		Country:         srv.Country,
		CountryCode:     srv.CountryCode,
		IsLocal:         isLocal,
		PingMs:          pingMs,
		JitterMs:        jitterMs,
		DownloadMbps:    dlMbps,
		UploadMbps:      ulMbps,
		BytesDownloaded: dlBytes,
		BytesUploaded:   ulBytes,
		Timestamp:       nowStr,
	}
	if db.DB != nil {
		localInt := 0
		if isLocal {
			localInt = 1
		}
		execRes, dbErr := db.DB.Exec(`
			INSERT INTO speedtest_results (
				server_id, server_name, sponsor, city, country, country_code, is_local,
				ping_ms, jitter_ms, download_mbps, upload_mbps, bytes_downloaded, bytes_uploaded, timestamp
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			res.ServerID, res.ServerName, res.Sponsor, res.City, res.Country, res.CountryCode, localInt,
			res.PingMs, res.JitterMs, res.DownloadMbps, res.UploadMbps, res.BytesDownloaded, res.BytesUploaded, res.Timestamp,
		)
		if dbErr == nil {
			res.ID, _ = execRes.LastInsertId()
		} else {
			log.Printf("[speedtest] failed saving result: %v", dbErr)
		}
	}

	entry.mu.Lock()
	entry.status.UploadMbps = ulMbps
	entry.status.LiveUploadMbps = ulMbps
	entry.status.BytesUploaded = ulBytes
	entry.status.ProgressPct = 100
	entry.status.Phase = "done"
	entry.status.Done = true
	entry.status.Result = res
	entry.mu.Unlock()
}

func measureDownload(ctx context.Context, entry *jobEntry, srv Server, resolvedBase string, streams, durationSec int) (float64, int64, error) {
	phaseCtx, cancel := context.WithTimeout(ctx, time.Duration(durationSec)*time.Second)
	defer cancel()

	client := newHTTPClient(time.Duration(durationSec+4) * time.Second)
	var totalBytes atomic.Int64
	var wg sync.WaitGroup

	// Determine download URLs to try (4000x4000 ~31MB, fallback 2000x2000 ~8MB)
	downloadURLs := []string{
		resolvedBase + "random4000x4000.jpg",
		resolvedBase + "random2000x2000.jpg",
	}
	if srv.Provider == ProviderCloudflare {
		downloadURLs = []string{"https://speed.cloudflare.com/__down?bytes=25000000"}
	}

	for w := 0; w < streams; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			urlIdx := 0
			buf := make([]byte, 64*1024)
			for phaseCtx.Err() == nil {
				target := downloadURLs[urlIdx]
				sep := "?"
				if strings.Contains(target, "?") {
					sep = "&"
				}
				u := fmt.Sprintf("%s%sr=%d-%d", target, sep, workerID, time.Now().UnixNano())
				req, err := http.NewRequestWithContext(phaseCtx, http.MethodGet, u, nil)
				if err != nil {
					return
				}
				req.Header.Set("User-Agent", "opennetwork-speedtest/0.1.1")
				resp, err := client.Do(req)
				if err != nil {
					if phaseCtx.Err() != nil {
						return
					}
					time.Sleep(150 * time.Millisecond)
					continue
				}
				if resp.StatusCode != http.StatusOK {
					resp.Body.Close()
					if urlIdx+1 < len(downloadURLs) {
						urlIdx++
						continue
					}
					time.Sleep(200 * time.Millisecond)
					continue
				}
				for phaseCtx.Err() == nil {
					n, rerr := resp.Body.Read(buf)
					if n > 0 {
						totalBytes.Add(int64(n))
					}
					if rerr != nil {
						break
					}
				}
				resp.Body.Close()
			}
		}(w)
	}

	mbps, bytesDone := sampleThroughput(phaseCtx, entry, "download", 10, 54, durationSec, &totalBytes)
	wg.Wait()
	if ctx.Err() != nil {
		return 0, bytesDone, ctx.Err()
	}
	if bytesDone == 0 {
		return 0, 0, errors.New("received 0 bytes from server")
	}
	return mbps, bytesDone, nil
}

func measureUpload(ctx context.Context, entry *jobEntry, srv Server, resolvedBase string, streams, durationSec int) (float64, int64, error) {
	phaseCtx, cancel := context.WithTimeout(ctx, time.Duration(durationSec)*time.Second)
	defer cancel()

	client := newHTTPClient(time.Duration(durationSec+4) * time.Second)
	var totalBytes atomic.Int64
	var wg sync.WaitGroup
	chunk := getUploadChunk()

	uploadURL := resolvedBase + "upload.php"
	if srv.Provider == ProviderCloudflare {
		uploadURL = "https://speed.cloudflare.com/__up"
	}

	for w := 0; w < streams; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for phaseCtx.Err() == nil {
				u := fmt.Sprintf("%s?r=%d-%d", uploadURL, workerID, time.Now().UnixNano())
				body := &countingReader{
					r:     bytes.NewReader(chunk[:512*1024]),
					total: &totalBytes,
				}
				req, err := http.NewRequestWithContext(phaseCtx, http.MethodPost, u, body)
				if err != nil {
					return
				}
				req.ContentLength = 512 * 1024
				req.Header.Set("Content-Type", "application/octet-stream")
				req.Header.Set("User-Agent", "opennetwork-speedtest/0.1.1")
				resp, err := client.Do(req)
				if err != nil {
					if phaseCtx.Err() != nil {
						return
					}
					time.Sleep(150 * time.Millisecond)
					continue
				}
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
				resp.Body.Close()
			}
		}(w)
	}

	mbps, bytesDone := sampleThroughput(phaseCtx, entry, "upload", 55, 98, durationSec, &totalBytes)
	wg.Wait()
	if ctx.Err() != nil {
		return 0, bytesDone, ctx.Err()
	}
	return mbps, bytesDone, nil
}

// sampleThroughput samples instantaneous speed every 250ms and computes sustained Mbps
// after discarding the initial 1-second TCP slow-start warmup.
func sampleThroughput(phaseCtx context.Context, entry *jobEntry, phase string, pctStart, pctEnd, durationSec int, totalBytes *atomic.Int64) (float64, int64) {
	start := time.Now()
	prevTime := start
	prevBytes := int64(0)

	warmupCaptured := false
	var warmupTime time.Time
	var warmupBytes int64

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-phaseCtx.Done():
			now := time.Now()
			finalBytes := totalBytes.Load()
			var mbps float64
			if warmupCaptured && now.Sub(warmupTime) > 500*time.Millisecond && finalBytes > warmupBytes {
				mbps = float64(finalBytes-warmupBytes) * 8.0 / now.Sub(warmupTime).Seconds() / 1_000_000.0
			} else if now.Sub(start) > 0 {
				mbps = float64(finalBytes) * 8.0 / now.Sub(start).Seconds() / 1_000_000.0
			}
			return round2(mbps), finalBytes

		case now := <-ticker.C:
			curBytes := totalBytes.Load()
			elapsed := now.Sub(start).Seconds()
			if !warmupCaptured && elapsed >= 1.0 {
				warmupCaptured = true
				warmupTime = now
				warmupBytes = curBytes
			}

			dt := now.Sub(prevTime).Seconds()
			var instMbps float64
			if dt > 0 {
				instMbps = float64(curBytes-prevBytes) * 8.0 / dt / 1_000_000.0
			}
			prevTime = now
			prevBytes = curBytes

			frac := elapsed / float64(durationSec)
			if frac > 1 {
				frac = 1
			}
			pct := pctStart + int(frac*float64(pctEnd-pctStart))

			entry.mu.Lock()
			entry.status.ProgressPct = pct
			if phase == "download" {
				entry.status.LiveDownloadMbps = round2(instMbps)
				entry.status.BytesDownloaded = curBytes
			} else {
				entry.status.LiveUploadMbps = round2(instMbps)
				entry.status.BytesUploaded = curBytes
			}
			entry.status.Curve = append(entry.status.Curve, CurvePoint{
				ElapsedSec: round2(elapsed),
				Phase:      phase,
				Mbps:       round2(instMbps),
			})
			entry.mu.Unlock()
		}
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
