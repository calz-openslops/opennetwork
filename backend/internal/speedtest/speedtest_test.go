package speedtest

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"opennetwork/internal/db"
)

func TestSpeedTestFullRunAgainstMockOoklaServer(t *testing.T) {
	db.InitDB(filepath.Join(t.TempDir(), "speedtest.db"))
	t.Cleanup(func() {
		if db.DB != nil {
			_ = db.DB.Close()
		}
	})

	payload := bytes.Repeat([]byte("A"), 256*1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/speedtest/latency.txt":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("test=test\n"))
		case r.URL.Path == "/speedtest/random4000x4000.jpg":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(payload)
		case r.URL.Path == "/speedtest/upload.php":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("size=524288"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	target := Server{
		ID:          "mock-kh",
		Name:        "Phnom Penh",
		Sponsor:     "Mock ISP",
		Country:     "Cambodia",
		CountryCode: "KH",
		URL:         srv.URL + "/speedtest/upload.php",
		Provider:    ProviderOokla,
	}

	jobID := StartJob(target, true, 2, 4)

	deadline := time.Now().Add(15 * time.Second)
	var final JobStatus
	for time.Now().Before(deadline) {
		st, ok := GetJobStatus(jobID)
		if !ok {
			t.Fatalf("job %s disappeared", jobID)
		}
		if st.Done {
			final = st
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	if !final.Done || final.Phase != "done" {
		t.Fatalf("expected completed job, got phase=%s err=%s", final.Phase, final.Error)
	}
	if final.DownloadMbps <= 0 || final.UploadMbps <= 0 {
		t.Fatalf("expected positive speeds, got dl=%.2f ul=%.2f", final.DownloadMbps, final.UploadMbps)
	}
	if final.Result == nil || final.Result.ID == 0 {
		t.Fatalf("expected persisted result in SQLite, got %+v", final.Result)
	}
	if len(final.Curve) == 0 {
		t.Fatalf("expected non-empty live throughput curve")
	}
}
