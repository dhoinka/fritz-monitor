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
	"fritz-monitor/internal/web"

	"github.com/go-co-op/gocron/v2"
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
	monitor := new(web.Monitor)
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		log.Fatal(err)
	}
	defer scheduler.Shutdown()
	_, err = scheduler.NewJob(gocron.DurationJob(5*time.Second), gocron.NewTask(collector(ctx, client, monitor)),
		gocron.WithStartAt(gocron.WithStartImmediately()),
		gocron.WithSingletonMode(gocron.LimitModeReschedule))
	if err != nil {
		log.Fatal(err)
	}
	scheduler.Start()
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: monitor.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	log.Print("Dashboard at http://127.0.0.1:8080")
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func collector(ctx context.Context, client *fritz.Client, monitor *web.Monitor) func() {
	var previous fritz.Snapshot
	var denied bool
	return func() {
		if denied || ctx.Err() != nil {
			return
		}
		timeout, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		sample, err := client.Poll(timeout, previous)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Print(err)
			previous = fritz.Snapshot{}
			denied = errors.Is(err, fritz.ErrAuth)
			if denied {
				monitor.ReportError("Access denied. Check credentials and permissions, then restart.")
			} else {
				monitor.ReportError("Router unavailable. Retrying…")
			}
			return
		}
		previous = sample
		monitor.Record(sample)
	}
}
