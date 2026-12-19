package monitor

import (
	"context"
	"errors"
	"log"
	"time"

	"fritz-monitor/internal/fritz"

	"github.com/go-co-op/gocron/v2"
)

type Poller interface {
	Poll(context.Context, fritz.Snapshot) (fritz.Snapshot, error)
}

// Start polls immediately and skips ticks while a previous poll is running.
// The caller must call Shutdown when finished.
func Start(ctx context.Context, client Poller) (*Monitor, error) {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}
	m := &Monitor{scheduler: scheduler}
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
				m.ReportError("Access denied. Check credentials and permissions, then restart.")
			} else {
				m.ReportError("Router unavailable. Retrying…")
			}
			return
		}
		previous = sample
		m.Record(sample)
	}
}
