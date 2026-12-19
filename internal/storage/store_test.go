package storage

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"fritz-monitor/internal/fritz"
)

func TestReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "history.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	rate := 0.0
	sample := fritz.Status{At: at, Model: "router", Download: &rate, Warnings: []string{"missing hosts"}}
	if err := store.Insert(ctx, sample); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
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
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for i := 0; i < 600; i++ {
		if err := store.Insert(ctx, fritz.Status{At: time.Unix(1, 0), Hosts: &i}); err != nil {
			t.Fatal(err)
		}
	}
	count := 0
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

func TestMigrateTimestamp(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "legacy.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Unix(1700000000, 123456789)
	if err := store.Insert(ctx, fritz.Status{At: at}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.conn.ExecContext(ctx, "ALTER TABLE readings RENAME COLUMN create_at TO at_ns"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rows, err := store.Recent(ctx, 1)
	if err != nil || len(rows) != 1 || !rows[0].At.Equal(at) {
		t.Fatalf("migrated readings: %v, %v", rows, err)
	}
}
