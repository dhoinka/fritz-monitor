package http

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"fritz-monitor/internal/fritz"
	"fritz-monitor/internal/monitor"
	"fritz-monitor/internal/storage"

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
	"points": func(samples []fritz.Status) (string, error) {
		type point struct {
			T        int64    `json:"t"`
			Download *float64 `json:"download"`
			Upload   *float64 `json:"upload"`
		}
		points := make([]point, len(samples))
		for i, s := range samples {
			points[i] = point{s.At.UnixMilli(), s.Download, s.Upload}
		}
		data, err := json.Marshal(points)
		return string(data), err
	},
}).ParseFS(files, "*.html"))

func duration(seconds *uint64) string {
	if seconds == nil {
		return "—"
	}
	n := *seconds
	return fmt.Sprintf("%dd %dh %dm", n/86400, n/3600%24, n/60%60)
}

func render(name string, status func() monitor.State, store *storage.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		history, err := store.Recent(c.Request().Context(), 100)
		if err != nil {
			return echo.NewHTTPError(500, "Could not load chart history")
		}
		s := struct {
			monitor.State
			History []fritz.Status
		}{status(), history}
		var buf bytes.Buffer
		if err := pages.ExecuteTemplate(&buf, name, s); err != nil {
			return err
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.HTMLBlob(http.StatusOK, buf.Bytes())
	}
}

func metrics(store *storage.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		w := c.Response()
		w.Header().Set("Cache-Control", "no-store")
		from, to := int64(math.MinInt64), int64(math.MaxInt64)
		if c.Request().URL.Query().Has("range") {
			window, err := time.ParseDuration(c.QueryParam("range"))
			if err != nil || window <= 0 {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "range must be a positive duration such as 5m or 24h"})
			}
			now := time.Now()
			from, to = now.Add(-window).UnixNano(), now.UnixNano()
		}
		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)
		prefix := "["
		err := store.History(c.Request().Context(), from, to, func(s fritz.Status) error {
			if _, err := io.WriteString(w, prefix); err != nil {
				return err
			}
			prefix = ","
			return encoder.Encode(s)
		})
		if err != nil {
			if prefix == "[" {
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not read metrics"})
			}
			return err
		}
		if prefix == "[" {
			return c.JSON(http.StatusOK, []fritz.Status{})
		}
		_, err = io.WriteString(w, "]")
		return err
	}
}

func NewHandler(status func() monitor.State, store *storage.Store) http.Handler {
	e := echo.New()
	e.StaticFS("/static", echo.MustSubFS(files, "static"))
	e.GET("/", render("index.html", status, store))
	e.GET("/dashboard", render("dashboard.html", status, store))
	e.GET("/api/metrics", metrics(store))
	e.GET("/api/prometheus", prometheusMetrics(status))
	e.GET("/api/status", func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		s := status()
		if s.Error != "" {
			return c.JSON(503, s)
		}
		return c.JSON(200, s)
	})
	return e
}
