package db

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_create_readings.sql
var schema string

// Open initializes SQLite and returns a connection pool owned by the caller.
func Open(ctx context.Context, path string) (*sql.DB, error) {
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
	return conn, nil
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

	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	return tx.Commit()
}
