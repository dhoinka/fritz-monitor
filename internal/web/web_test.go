package web

import (
	"net/http/httptest"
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
