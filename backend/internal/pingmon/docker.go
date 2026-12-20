package pingmon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	TypePing   = "ping"
	TypeDocker = "docker"

	DefaultDockerHost = "/var/run/docker.sock"
)

var containerNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

// ValidContainerName validates a Docker container name or ID.
func ValidContainerName(name string) bool {
	name = strings.TrimPrefix(strings.TrimSpace(name), "/")
	return containerNamePattern.MatchString(name)
}

// NormalizeMonitorType returns TypePing or TypeDocker.
func NormalizeMonitorType(t string) string {
	if strings.EqualFold(strings.TrimSpace(t), TypeDocker) {
		return TypeDocker
	}
	return TypePing
}

// NormalizeDockerHost validates a Docker Engine endpoint (Unix socket or HTTP/TCP URL)
// and returns the canonical display string, HTTP base URL, and optional Unix socket path.
func NormalizeDockerHost(raw string) (display string, baseURL string, unixSocket string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = DefaultDockerHost
	}
	if strings.ContainsAny(s, "\r\n\t ") {
		return "", "", "", errors.New("docker host contains invalid whitespace")
	}

	if strings.HasPrefix(s, "unix://") {
		sock := strings.TrimPrefix(s, "unix://")
		if !strings.HasPrefix(sock, "/") || len(sock) < 2 {
			return "", "", "", errors.New("invalid unix socket path")
		}
		return sock, "http://docker", sock, nil
	}

	if strings.HasPrefix(s, "/") {
		if len(s) < 2 {
			return "", "", "", errors.New("invalid unix socket path")
		}
		return s, "http://docker", s, nil
	}

	if strings.HasPrefix(strings.ToLower(s), "tcp://") {
		s = "http://" + s[6:]
	}

	u, perr := url.Parse(s)
	if perr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", "", errors.New("docker host must be a unix socket (e.g. /var/run/docker.sock) or http(s)/tcp URL (e.g. http://192.168.1.10:2375)")
	}
	cleanBase := strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
	return cleanBase, cleanBase, "", nil
}

func newDockerHTTPClient(unixSocket string, timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	transport := &http.Transport{
		DisableKeepAlives: true,
	}
	if unixSocket != "" {
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", unixSocket)
		}
	} else {
		transport.DialContext = dialer.DialContext
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
}

// DockerContainerInfo is a summary item returned when browsing containers on a Docker host.
type DockerContainerInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
}

// ListDockerContainers queries GET /containers/json?all=1 on the target Docker daemon.
func ListDockerContainers(dockerHost string, timeoutSec int) ([]DockerContainerInfo, error) {
	display, baseURL, unixSocket, err := NormalizeDockerHost(dockerHost)
	if err != nil {
		return nil, err
	}
	if timeoutSec < 1 {
		timeoutSec = 3
	}
	client := newDockerHTTPClient(unixSocket, time.Duration(timeoutSec)*time.Second)

	req, err := http.NewRequest(http.MethodGet, baseURL+"/containers/json?all=1", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach Docker daemon (%s): %v", display, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("Docker API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var raw []struct {
		ID     string   `json:"Id"`
		Names  []string `json:"Names"`
		Image  string   `json:"Image"`
		State  string   `json:"State"`
		Status string   `json:"Status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed parsing Docker response: %v", err)
	}

	list := make([]DockerContainerInfo, 0, len(raw))
	for _, c := range raw {
		name := ""
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		shortID := c.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		if name == "" {
			name = shortID
		}
		list = append(list, DockerContainerInfo{
			ID:     shortID,
			Name:   name,
			Image:  c.Image,
			State:  c.State,
			Status: c.Status,
		})
	}

	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, nil
}

// CheckDockerContainer inspects a single Docker container and evaluates whether it is online/healthy.
func CheckDockerContainer(dockerHost, container string, timeoutSec int) (latencyMs float64, message string, up bool, err error) {
	display, baseURL, unixSocket, err := NormalizeDockerHost(dockerHost)
	if err != nil {
		return 0, "", false, err
	}
	container = strings.TrimPrefix(strings.TrimSpace(container), "/")
	if !ValidContainerName(container) {
		return 0, "", false, errors.New("invalid container name or ID")
	}
	if timeoutSec < 1 {
		timeoutSec = 2
	}

	client := newDockerHTTPClient(unixSocket, time.Duration(timeoutSec)*time.Second)
	endpoint := baseURL + "/containers/" + url.PathEscape(container) + "/json"

	start := time.Now()
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, "", false, err
	}
	resp, err := client.Do(req)
	latencyMs = float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return 0, "", false, fmt.Errorf("Docker daemon unreachable (%s): %v", display, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return latencyMs, fmt.Sprintf("container %q not found", container), false, fmt.Errorf("container %q not found", container)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := fmt.Sprintf("Docker API status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		return latencyMs, msg, false, errors.New(msg)
	}

	var info struct {
		Name   string `json:"Name"`
		Config struct {
			Image string `json:"Image"`
		} `json:"Config"`
		State struct {
			Status     string `json:"Status"`
			Running    bool   `json:"Running"`
			Paused     bool   `json:"Paused"`
			Restarting bool   `json:"Restarting"`
			OOMKilled  bool   `json:"OOMKilled"`
			Dead       bool   `json:"Dead"`
			ExitCode   int    `json:"ExitCode"`
			Error      string `json:"Error"`
			Health     *struct {
				Status string `json:"Status"`
			} `json:"Health"`
		} `json:"State"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return latencyMs, "", false, fmt.Errorf("invalid Docker inspect payload: %v", err)
	}

	st := info.State
	healthStatus := ""
	if st.Health != nil {
		healthStatus = strings.ToLower(strings.TrimSpace(st.Health.Status))
	}

	if st.Running && !st.Paused && !st.Restarting && !st.Dead {
		if healthStatus == "unhealthy" {
			return latencyMs, "running (unhealthy)", false, errors.New("container is running but unhealthy")
		}
		if healthStatus != "" {
			return latencyMs, fmt.Sprintf("running · %s (%.2f ms)", healthStatus, latencyMs), true, nil
		}
		return latencyMs, fmt.Sprintf("running (%.2f ms)", latencyMs), true, nil
	}

	if st.Restarting {
		return latencyMs, "restarting", false, errors.New("container is restarting")
	}
	if st.Paused {
		return latencyMs, "paused", false, errors.New("container is paused")
	}

	reason := st.Status
	if reason == "" {
		reason = "stopped"
	}
	if st.OOMKilled {
		reason = fmt.Sprintf("%s (code %d, OOMKilled)", reason, st.ExitCode)
	} else if st.Status == "exited" || st.ExitCode != 0 {
		reason = fmt.Sprintf("%s (code %d)", reason, st.ExitCode)
	}
	if st.Error != "" {
		reason = fmt.Sprintf("%s: %s", reason, st.Error)
	}
	return latencyMs, reason, false, errors.New(reason)
}
