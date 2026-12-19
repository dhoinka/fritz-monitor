package web

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"fritz-monitor/internal/fritz"
	"github.com/labstack/echo/v4"
)

//go:embed index.html
var page string

type state struct {
	fritz.Snapshot
	Error string
}
type Monitor struct{ latest atomic.Pointer[state] }

func (m *Monitor) Run(ctx context.Context, c *fritz.Client) {
	var previous fritz.Snapshot
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		timeout, cancel := context.WithTimeout(ctx, 10*time.Second)
		sample, err := c.Poll(timeout, previous)
		cancel()
		if ctx.Err() != nil {
			return
		}
		next := state{Snapshot: sample}
		if err != nil {
			log.Print(err)
			next.Error = "Router unavailable. Retrying…"
			if errors.Is(err, fritz.ErrAuth) {
				m.latest.Store(&state{Error: "Access denied. Check credentials and permissions, then restart."})
				return
			}
		}
		previous = sample
		m.latest.Store(&next)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Monitor) Handler() http.Handler {
	e := echo.New()
	e.GET("/", func(c echo.Context) error { return c.HTML(200, page) })
	e.GET("/api/status", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		s := m.latest.Load()
		if s == nil {
			return c.JSON(503, state{Error: "Connecting to router…"})
		}
		if s.Error != "" {
			return c.JSON(503, s)
		}
		return c.JSON(200, s)
	})
	return e
}
