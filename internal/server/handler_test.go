package server

import (
	"encoding/json"
	"html"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/db"
	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/monitor"
	"github.com/dhoinka/fritz-monitor/internal/storage"
)

type fixture struct {
	*monitor.Monitor
	store *storage.Store
	t     *testing.T
}

func setup(t *testing.T) *fixture {
	conn, err := db.Open(t.Context(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	store := storage.New(conn)
	return &fixture{new(monitor.Monitor), store, t}
}

func (f *fixture) Record(s fritz.Status) {
	if s.At.IsZero() {
		s.At = time.Now()
	}
	if err := f.store.Insert(f.t.Context(), s); err != nil {
		f.t.Fatal(err)
	}
	f.Monitor.Record(s)
}

func TestStatus(t *testing.T) {
	m := setup(t)
	h := New(m.Status, m.store)
	for i, code := range []int{503, 200, 503, 200} {
		switch i {
		case 1:
			for n := 1; n <= 205; n++ {
				m.Record(fritz.Status{At: time.Unix(int64(n), 0)})
			}
		case 2:
			m.ReportError("offline")
		case 3:
			m.Record(fritz.Status{At: time.Unix(206, 0)})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/status", nil))
		if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w)
		}
		var got monitor.State
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			continue
		}
		last := int64(205)
		if i == 3 {
			last++
		}
		if got.At.Unix() != last {
			t.Fatal("incorrect latest sample")
		}
	}
}

func TestDashboard(t *testing.T) {
	m := setup(t)
	h := New(m.Status, m.store)
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return w.Body.String()
	}
	page := get("/")
	for _, want := range []string{
		`hx-swap="innerMorph"`, `hx-trigger="every 5s"`,
		`id="traffic" hx-morph-skip`, `id="scale" hx-morph-skip`,
		"Connecting to router",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("missing %s in %s", want, page)
		}
	}
	if !strings.Contains(page, "https://cdn.jsdelivr.net/npm/htmx.org@") || !strings.Contains(page, "integrity=\"sha384-") {
		t.Fatal("missing CDN script or integrity hash")
	}
	for _, asset := range []string{"chart.js", "dashboard.css"} {
		if get("/static/"+asset) == "" {
			t.Fatal(asset)
		}
	}
	s := new(fritz.Status)
	s.Model = "<router>"
	s.WANStatus = "Connected"
	s.Download = new(float64)
	s.Hosts = new(int64)
	m.Record(*s)
	fragment := get("/dashboard")
	for _, want := range []string{
		"&lt;router&gt;", `data-points="[{`, `download&#34;:0`,
		`<strong>0.00</strong>`, `Known hosts<b>0</b>`, `WAN status<b>Connected</b>`,
	} {
		if !strings.Contains(fragment, want) {
			t.Fatalf("missing %s in %s", want, fragment)
		}
	}
	if strings.Contains(fragment, "<main") {
		t.Fatal("polling container duplicated")
	}
}

func TestChartHistory(t *testing.T) {
	m := setup(t)
	h := New(m.Status, m.store)
	for i := 1; i <= 101; i++ {
		m.Record(fritz.Status{At: time.Unix(int64(i)*5, 0)})
	}
	for _, path := range []string{"/", "/dashboard"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		_, rest, _ := strings.Cut(w.Body.String(), `data-points="`)
		raw, _, _ := strings.Cut(rest, `"`)
		var points []struct{ T int64 }
		if err := json.Unmarshal([]byte(html.UnescapeString(raw)), &points); err != nil {
			t.Fatal(err)
		}
		if len(points) != 100 || points[0].T != 10000 || points[99].T != 505000 {
			t.Fatalf("%s: wrong chart history", path)
		}
	}
}

func TestStatusJSONKeys(t *testing.T) {
	m := setup(t)
	m.Record(fritz.Status{})
	w := httptest.NewRecorder()
	New(m.Status, m.store).ServeHTTP(w, httptest.NewRequest("GET", "/api/status", nil))
	var response map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if _, ok := response["history"]; ok {
		t.Fatal("status must not include history")
	}
	if response["error"] == nil {
		t.Error("missing error key")
	}
	for _, key := range strings.Fields("at model firmware status ip uptime wanSeconds received sent hosts download upload warnings") {
		if response[key] == nil {
			t.Errorf("missing JSON key %q", key)
		}
	}
}

func TestMetrics(t *testing.T) {
	now := time.Now()
	m := setup(t)
	ages := []time.Duration{25 * time.Hour, 2 * time.Hour, time.Minute}
	for _, age := range ages {
		m.Record(fritz.Status{At: now.Add(-age)})
	}
	m.ReportError("offline")
	h := New(m.Status, m.store)
	for _, tc := range []struct {
		query       string
		code, count int
	}{
		{"?range=24h", 200, 2},
		{"?range=5m", 200, 1},
		{"?range=10s", 200, 0},
		{"", 200, 3},
		{"?range=", 400, 0},
		{"?range=bad", 400, 0},
		{"?range=0s", 400, 0},
		{"?range=-5m", 400, 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/api/metrics"+tc.query, nil))
			if w.Code != tc.code || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal(w)
			}
			if tc.code != 200 {
				return
			}
			var got []fritz.Status
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got == nil || len(got) != tc.count {
				t.Fatal(w.Body)
			}
			for i, s := range got {
				if !s.At.Equal(now.Add(-ages[3-tc.count+i])) {
					t.Fatal("incorrect sample or order")
				}
			}
		})
	}
}

func TestFullHistory(t *testing.T) {
	m := setup(t)
	h := New(m.Status, m.store)
	for _, count := range []int{0, 205} {
		for n := 1; n <= count; n++ {
			m.Record(fritz.Status{At: time.Unix(int64(n), 0)})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/metrics", nil))
		var rows []fritz.Status
		if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil || rows == nil || len(rows) != count {
			t.Fatalf("wanted %d readings, got %d: %v", count, len(rows), err)
		}
		for n, r := range rows {
			if r.At.Unix() != int64(n+1) {
				t.Fatalf("incorrect order at %d", n)
			}
		}
	}
}
