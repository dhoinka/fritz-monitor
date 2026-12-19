package storage

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/db"
	"github.com/dhoinka/fritz-monitor/internal/fritz"
)

func TestReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "history.db")
	conn, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	store := New(conn)
	at := time.Now()
	rate := 0.0
	sample := fritz.Status{At: at, Model: "router", Download: &rate, Warnings: []string{"missing hosts"}}
	if err := store.Insert(ctx, sample); err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	conn, err = db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store = New(conn)
	rows, err := store.Recent(ctx, 1)
	if err != nil || len(rows) != 1 {
		t.Fatalf("after restart: %v, %v", rows, err)
	}
	got := rows[0]
	if !got.At.Equal(at) || got.Model != sample.Model || got.Download == nil || *got.Download != 0 || got.Upload != nil || len(got.Warnings) != 1 || got.Warnings[0] != "missing hosts" {
		t.Fatalf("unexpected reading: %+v", got)
	}
}

func TestHistoryPagination(t *testing.T) {
	ctx := t.Context()
	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := New(conn)
	for i := int64(0); i < 600; i++ {
		if err := store.Insert(ctx, fritz.Status{At: time.Unix(1, 0), Hosts: &i}); err != nil {
			t.Fatal(err)
		}
	}
	count := int64(0)
	err = store.History(ctx, math.MinInt64, math.MaxInt64, func(s fritz.Status) error {
		if s.Hosts == nil || *s.Hosts != count {
			t.Fatalf("out of order at %d", count)
		}
		count++
		return nil
	})
	if err != nil || count != 600 {
		t.Fatalf("read %d rows: %v", count, err)
	}
}
