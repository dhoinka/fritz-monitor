package web

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatus(t *testing.T) {
	m := new(Monitor)
	h := m.Handler()
	for _, tc := range []struct {
		s    *state
		code int
	}{{nil, 503}, {&state{Error: "offline"}, 503}, {&state{}, 200}} {
		m.latest.Store(tc.s)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/status", nil))
		if w.Code != tc.code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w)
		}
	}
}

func TestDashboard(t *testing.T) {
	m := new(Monitor)
	h := m.Handler()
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
	if !strings.Contains(page, `hx-trigger="every 5s"`) || !strings.Contains(page, "Connecting to router") {
		t.Fatal(page)
	}
	if !strings.Contains(page, "https://cdn.jsdelivr.net/npm/htmx.org@") || !strings.Contains(page, "integrity=\"sha384-") {
		t.Fatal("missing CDN script or integrity hash")
	}
	for _, asset := range []string{"chart.js", "dashboard.css"} {
		if get("/static/"+asset) == "" {
			t.Fatal(asset)
		}
	}
	s := new(state)
	s.Model = "<router>"
	s.Download = new(float64)
	s.Hosts = new(int)
	m.latest.Store(s)
	fragment := get("/dashboard")
	for _, want := range []string{"&lt;router&gt;", `data-download="0"`, "<strong>0.00</strong>", "Known hosts<b>0</b>"} {
		if !strings.Contains(fragment, want) {
			t.Fatalf("missing %s in %s", want, fragment)
		}
	}
	if strings.Contains(fragment, "<main") {
		t.Fatal("polling container duplicated")
	}
}
