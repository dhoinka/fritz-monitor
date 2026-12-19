package monitor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/db"
	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/storage"
)

type fakeRouter struct{ calls int }

func (r *fakeRouter) Poll(_ context.Context, prev fritz.Status) (fritz.Status, error) {
	r.calls++
	switch r.calls {
	case 2:
		return fritz.Status{}, errors.New("offline")
	case 4:
		return fritz.Status{}, fritz.ErrAuth
	}
	return fritz.Status{At: time.Unix(int64(r.calls), 0)}, nil
}

func TestCollector(t *testing.T) {
	conn, err := db.Open(t.Context(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := storage.New(conn)
	m := Monitor{store: store}
	router := new(fakeRouter)
	poll := m.collector(t.Context(), router)
	poll()
	poll()
	if s := m.Status(); s.Error == "" || s.At.Unix() != 1 {
		t.Fatal("outage should retain previous reading")
	}
	poll()
	if s := m.Status(); s.Error != "" || s.At.Unix() != 3 {
		t.Fatal("collector failed to recover")
	}
	poll()
	poll()
	rows, err := store.Recent(t.Context(), 10)
	if err != nil || len(rows) != 2 {
		t.Fatalf("saved readings: %v %v", rows, err)
	}
	if router.calls != 4 || m.Status().Error == "" {
		t.Fatal("authentication failure should stop polling")
	}
}
