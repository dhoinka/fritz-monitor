package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/dhoinka/fritz-monitor/internal/db"
	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/monitor"
	"github.com/dhoinka/fritz-monitor/internal/server"
	"github.com/dhoinka/fritz-monitor/internal/storage"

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
	address := os.Getenv("FRITZ_LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	if err := server.Start(ctx, address, m.Status, store); err != nil {
		log.Fatal(err)
	}
}
