package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/db"
	"github.com/dhoinka/fritz-monitor/internal/fritz"
)

type Store struct {
	queries *db.Queries
}

func New(conn db.DBTX) *Store {
	return &Store{queries: db.New(conn)}
}

func (s *Store) Insert(ctx context.Context, r fritz.Status) error {
	warnings, err := json.Marshal(r.Warnings)
	if err != nil {
		return err
	}
	return s.queries.InsertReading(ctx, db.InsertReadingParams{
		CreateAt: r.At.UnixNano(), Model: r.Model, Firmware: r.Firmware, WanStatus: r.WANStatus, Ip: r.IP,
		Uptime: r.Uptime, WanSeconds: r.WANSeconds,
		Received: r.Received, Sent: r.Sent, Hosts: r.Hosts,
		Download: r.Download, Upload: r.Upload, Warnings: string(warnings),
	})
}

func decode(row db.Reading) (fritz.Status, error) {
	r := fritz.Status{
		At: time.Unix(0, row.CreateAt), Model: row.Model, Firmware: row.Firmware, WANStatus: row.WanStatus, IP: row.Ip,
		Uptime: row.Uptime, WANSeconds: row.WanSeconds,
		Received: row.Received, Sent: row.Sent, Hosts: row.Hosts,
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
