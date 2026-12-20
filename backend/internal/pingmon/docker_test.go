package pingmon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeDockerHost(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		isUnix  bool
		wantErr bool
	}{
		{"", "/var/run/docker.sock", true, false},
		{"/var/run/docker.sock", "/var/run/docker.sock", true, false},
		{"unix:///var/run/docker.sock", "/var/run/docker.sock", true, false},
		{"tcp://192.168.1.50:2375", "http://192.168.1.50:2375", false, false},
		{"http://192.168.1.50:2375/", "http://192.168.1.50:2375", false, false},
		{"https://docker.local:2376", "https://docker.local:2376", false, false},
		{"ftp://bad:21", "", false, true},
		{"http://bad host:2375", "", false, true},
	}

	for _, tc := range cases {
		disp, _, sock, err := NormalizeDockerHost(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("NormalizeDockerHost(%q) expected error, got nil", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizeDockerHost(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if disp != tc.want || (sock != "") != tc.isUnix {
			t.Errorf("NormalizeDockerHost(%q) = (%q, sock=%q), want (%q, isUnix=%v)", tc.in, disp, sock, tc.want, tc.isUnix)
		}
	}
}

func TestCheckDockerContainerMockServer(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/containers/nginx/json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"Name": "/nginx",
			"State": map[string]interface{}{
				"Status":  "running",
				"Running": true,
				"Health":  map[string]string{"Status": "healthy"},
			},
		})
	})
	mux.HandleFunc("/containers/crashed/json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"Name": "/crashed",
			"State": map[string]interface{}{
				"Status":    "exited",
				"Running":   false,
				"OOMKilled": true,
				"ExitCode":  137,
			},
		})
	})
	mux.HandleFunc("/containers/sick/json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"Name": "/sick",
			"State": map[string]interface{}{
				"Status":  "running",
				"Running": true,
				"Health":  map[string]string{"Status": "unhealthy"},
			},
		})
	})
	mux.HandleFunc("/containers/json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"Id": "1234567890abcdef", "Names": []string{"/nginx"}, "Image": "nginx:alpine", "State": "running", "Status": "Up 2 hours"},
			{"Id": "fedcba0987654321", "Names": []string{"/crashed"}, "Image": "app:1", "State": "exited", "Status": "Exited (137)"},
		})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Healthy running container
	_, msg, up, err := CheckDockerContainer(srv.URL, "nginx", 2)
	if err != nil || !up {
		t.Fatalf("expected nginx up, got up=%v err=%v msg=%q", up, err, msg)
	}

	// Crashed OOM container
	_, msg, up, err = CheckDockerContainer(srv.URL, "crashed", 2)
	if err == nil || up {
		t.Fatalf("expected crashed down, got up=%v err=%v msg=%q", up, err, msg)
	}

	// Unhealthy running container
	_, msg, up, err = CheckDockerContainer(srv.URL, "sick", 2)
	if err == nil || up {
		t.Fatalf("expected sick unhealthy -> down, got up=%v err=%v msg=%q", up, err, msg)
	}

	// Missing container -> 404
	_, _, up, err = CheckDockerContainer(srv.URL, "missing", 2)
	if err == nil || up {
		t.Fatalf("expected missing container error, got up=%v err=%v", up, err)
	}

	// List containers
	list, err := ListDockerContainers(srv.URL, 2)
	if err != nil || len(list) != 2 || list[0].Name != "crashed" || list[1].Name != "nginx" {
		t.Fatalf("unexpected container list: %+v err=%v", list, err)
	}
}
