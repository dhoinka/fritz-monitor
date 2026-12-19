package monitor

import (
	"context"
	"errors"
	"testing"
	"time"

	"fritz-monitor/internal/fritz"
)

type fakeRouter struct{ calls int }

func (r *fakeRouter) Poll(_ context.Context, prev fritz.Snapshot) (fritz.Snapshot, error) {
	r.calls++
	switch r.calls {
	case 2:
		return fritz.Snapshot{}, errors.New("offline")
	case 4:
		return fritz.Snapshot{}, fritz.ErrAuth
	}
	return fritz.Snapshot{At: time.Unix(int64(r.calls), 0)}, nil
}

func TestCollector(t *testing.T) {
	var m Monitor
	router := new(fakeRouter)
	poll := m.collector(t.Context(), router)
	poll()
	poll()
	if s := m.Status(); s.Error == "" || len(s.History) != 1 {
		t.Fatal("outage should retain previous reading")
	}
	poll()
	if s := m.Status(); s.Error != "" || len(s.History) != 2 || s.At.Unix() != 3 {
		t.Fatal("collector failed to recover")
	}
	poll()
	poll()
	if router.calls != 4 || m.Status().Error == "" {
		t.Fatal("authentication failure should stop polling")
	}
}
