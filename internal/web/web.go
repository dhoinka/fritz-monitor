package web

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"fritz-monitor/internal/fritz"
	"github.com/labstack/echo/v5"
)

//go:embed *.html static
var files embed.FS

var pages = template.Must(template.New("dashboard").Funcs(template.FuncMap{
	"duration": duration,
	"rate": func(n *float64) string {
		if n == nil {
			return "—"
		}
		return fmt.Sprintf("%.2f", *n)
	},
	"join": strings.Join,
}).ParseFS(files, "*.html"))

func duration(seconds *uint64) string {
	if seconds == nil {
		return "—"
	}
	n := *seconds
	return fmt.Sprintf("%dd %dh %dm", n/86400, n/3600%24, n/60%60)
}

func (m *Monitor) render(name string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		s := m.latest.Load()
		if s == nil {
			s = &state{Error: "Connecting to router…"}
		}
		var buf bytes.Buffer
		if err := pages.ExecuteTemplate(&buf, name, s); err != nil {
			return err
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.HTMLBlob(http.StatusOK, buf.Bytes())
	}
}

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
	e.StaticFS("/static", echo.MustSubFS(files, "static"))
	e.GET("/", m.render("index.html"))
	e.GET("/dashboard", m.render("dashboard.html"))
	e.GET("/api/status", func(c *echo.Context) error {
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
