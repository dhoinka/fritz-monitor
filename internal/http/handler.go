package http

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"fritz-monitor/internal/fritz"
	"fritz-monitor/internal/monitor"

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

func render(name string, status func() monitor.State) echo.HandlerFunc {
	return func(c *echo.Context) error {
		s := status()
		var buf bytes.Buffer
		if err := pages.ExecuteTemplate(&buf, name, s); err != nil {
			return err
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.HTMLBlob(http.StatusOK, buf.Bytes())
	}
}

func metrics(status func() monitor.State) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		if !c.Request().URL.Query().Has("range") {
			return c.JSON(http.StatusOK, status().History)
		}
		window, err := time.ParseDuration(c.QueryParam("range"))
		if err != nil || window <= 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "range must be a positive duration such as 5m or 24h",
			})
		}

		history := status().History
		now := time.Now()
		start := now.Add(-window)
		metrics := make([]fritz.Status, 0, len(history))
		for _, sample := range history {
			if !sample.At.Before(start) && !sample.At.After(now) {
				metrics = append(metrics, sample)
			}
		}
		return c.JSON(http.StatusOK, metrics)
	}
}

func NewHandler(status func() monitor.State) http.Handler {
	e := echo.New()
	e.StaticFS("/static", echo.MustSubFS(files, "static"))
	e.GET("/", render("index.html", status))
	e.GET("/dashboard", render("dashboard.html", status))
	e.GET("/api/metrics", metrics(status))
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
