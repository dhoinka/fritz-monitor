package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"fritz-monitor/internal/db"
	"fritz-monitor/internal/fritz"
	"fritz-monitor/internal/monitor"
	"fritz-monitor/internal/server"
	"fritz-monitor/internal/storage"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Parser errors may contain credentials.
		log.Fatal("cannot load .env, check file permissions and syntax")
	}

	base := os.Getenv("FRITZ_URL")
	if base == "" {
		base = "http://192.168.178.1:49000"
	}
	user, password := os.Getenv("FRITZ_USER"), os.Getenv("FRITZ_PASSWORD")
	if user == "" || password == "" {
		log.Fatal("set FRITZ_USER and FRITZ_PASSWORD")
	}
	client, err := fritz.New(base, user, password)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	path := os.Getenv("FRITZ_DB_PATH")
	if path == "" {
		path = "fritz-monitor.db"
	}
	conn, err := db.Open(ctx, path)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	store := storage.New(conn)
	m, err := monitor.Start(ctx, client, store)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Shutdown()
	if err := server.Start(ctx, m.Status, store); err != nil {
		log.Fatal(err)
	}
}
