package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"fritz-monitor/internal/fritz"
	"fritz-monitor/internal/storage/db"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Store struct {
	conn    *sql.DB
	queries *db.Queries
}

func Open(ctx context.Context, path string) (*Store, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	// Keep connection-local settings consistent. Page reads release the connection
	// before writing to the network so slow clients cannot block the collector.
	conn.SetMaxOpenConns(1)
	if err := initialize(ctx, conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("initialize SQLite: %w", err)
	}
	return &Store{conn: conn, queries: db.New(conn)}, nil
}

func initialize(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, "PRAGMA busy_timeout=5000; PRAGMA journal_mode=WAL;"); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var legacy bool
	const check = "SELECT EXISTS(SELECT 1 FROM pragma_table_info('readings') WHERE name = 'at_ns')"
	if err := tx.QueryRowContext(ctx, check).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		if _, err := tx.ExecContext(ctx, "ALTER TABLE readings RENAME COLUMN at_ns TO create_at"); err != nil {
			return fmt.Errorf("rename reading timestamp: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.conn.Close() }

func number[To, From int | int64 | uint64](v *From) *To {
	if v == nil {
		return nil
	}
	n := To(*v)
	return &n
}

func (s *Store) Insert(ctx context.Context, r fritz.Status) error {
	warnings, err := json.Marshal(r.Warnings)
	if err != nil {
		return err
	}
	return s.queries.InsertReading(ctx, db.InsertReadingParams{
		CreateAt: r.At.UnixNano(), Model: r.Model, Firmware: r.Firmware, WanStatus: r.WANStatus, Ip: r.IP,
		Uptime: number[int64](r.Uptime), WanSeconds: number[int64](r.WANSeconds),
		Received: number[int64](r.Received), Sent: number[int64](r.Sent), Hosts: number[int64](r.Hosts),
		Download: r.Download, Upload: r.Upload, Warnings: string(warnings),
	})
}

func decode(row db.Reading) (fritz.Status, error) {
	r := fritz.Status{
		At: time.Unix(0, row.CreateAt), Model: row.Model, Firmware: row.Firmware, WANStatus: row.WanStatus, IP: row.Ip,
		Uptime: number[uint64](row.Uptime), WANSeconds: number[uint64](row.WanSeconds),
		Received: number[uint64](row.Received), Sent: number[uint64](row.Sent), Hosts: number[int](row.Hosts),
		Download: row.Download, Upload: row.Upload,
	}
	if err := json.Unmarshal([]byte(row.Warnings), &r.Warnings); err != nil {
		return r, fmt.Errorf("decode reading %d: %w", row.ID, err)
	}
	return r, nil
}

func (s *Store) Recent(ctx context.Context, limit int64) ([]fritz.Status, error) {
	rows, err := s.queries.Recent(ctx, limit)
	if err != nil {
		return nil, err
	}
	slices.Reverse(rows)
	result := make([]fritz.Status, len(rows))
	for i, row := range rows {
		result[i], err = decode(row)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// History visits readings in chronological order, including both endpoints.
// The row ID breaks ties when two readings share a timestamp.
func (s *Store) History(ctx context.Context, from, to int64, visit func(fritz.Status) error) error {
	cursor := db.PageParams{AfterNs: from, EndNs: to}
	for {
		rows, err := s.queries.Page(ctx, cursor)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			r, err := decode(row)
			if err != nil {
				return err
			}
			if err = visit(r); err != nil {
				return err
			}
			cursor.AfterNs, cursor.AfterID = row.CreateAt, row.ID
		}
	}
}
