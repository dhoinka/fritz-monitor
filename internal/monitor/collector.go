package monitor

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/storage"

	"github.com/go-co-op/gocron/v2"
)

type Poller interface {
	Poll(context.Context, fritz.Status) (fritz.Status, error)
}

// Start polls immediately and skips ticks while a previous poll is running.
// The caller must call Shutdown when finished.
func Start(ctx context.Context, client Poller, store *storage.Store) (*Monitor, error) {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}
	m := &Monitor{scheduler: scheduler, store: store}
	recent, err := store.Recent(ctx, 1)
	if err != nil {
		scheduler.Shutdown()
		return nil, err
	}
	if len(recent) > 0 {
		m.latest = State{Status: recent[0], Error: "Connecting to router…"}
	}
	_, err = scheduler.NewJob(
		gocron.DurationJob(5*time.Second),
		gocron.NewTask(m.collector(ctx, client)),
		gocron.WithStartAt(gocron.WithStartImmediately()),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	)
	if err != nil {
		scheduler.Shutdown()
		return nil, err
	}
	scheduler.Start()
	return m, nil
}

func (m *Monitor) Shutdown() error { return m.scheduler.Shutdown() }

func (m *Monitor) collector(ctx context.Context, client Poller) func() {
	var previous fritz.Status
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
			previous = fritz.Status{}
			denied = errors.Is(err, fritz.ErrAuth)
			if denied {
				m.ReportError("Access denied. Check credentials and permissions, then restart.")
			} else {
				m.ReportError("Router unavailable. Retrying…")
			}
			return
		}
		previous = sample
		if err := m.store.Insert(ctx, sample); err != nil {
			log.Printf("save reading: %v", err)
			m.ReportError("Could not save reading. Retrying…")
			return
		}
		m.Record(sample)
	}
}
