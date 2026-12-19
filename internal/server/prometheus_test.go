package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/fritz"
)

func TestPrometheusMetrics(t *testing.T) {
	m := setup(t)
	h := New(m.Status, m.store)
	scrape := func() string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/prometheus", nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain; version=0.0.4") {
			t.Fatal(w)
		}
		return w.Body.String()
	}
	if body := scrape(); !strings.HasSuffix(body, "fritz_up 0\n") {
		t.Fatal(body)
	}
	received, download := int64(123), 0.25
	m.Record(fritz.Status{At: time.Unix(12345, 0), IP: "192.0.2.1", WANStatus: "Connected", Hosts: new(int64), Received: &received, Download: &download})
	body := scrape()
	for _, line := range []string{"fritz_up 1", "fritz_last_success_timestamp_seconds 12345", "fritz_known_hosts 0", "fritz_wan_connected 1", "# TYPE fritz_wan_received_bytes_total counter", "fritz_wan_received_bytes_total 123", "fritz_wan_download_bits_per_second 250000"} {
		if !strings.Contains(body, "\n"+line+"\n") {
			t.Errorf("missing %q in %s", line, body)
		}
	}
	if strings.Contains(body, "192.0.2.1") || strings.Contains(body, "fritz_wan_upload") {
		t.Fatal(body)
	}
	m.ReportError("offline")
	body = scrape()
	if !strings.Contains(body, "fritz_up 0\n") || !strings.Contains(body, "fritz_last_success_timestamp_seconds 12345\n") || strings.Contains(body, "fritz_wan_") {
		t.Fatal(body)
	}
}
