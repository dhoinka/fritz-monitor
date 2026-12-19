package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fritz-monitor/internal/fritz"
	monitorhttp "fritz-monitor/internal/http"
	"fritz-monitor/internal/monitor"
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
	store, err := storage.Open(ctx, path)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	m, err := monitor.Start(ctx, client, store)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Shutdown()
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           monitorhttp.NewHandler(m.Status, store),
		ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	log.Print("Dashboard at http://127.0.0.1:8080")
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
