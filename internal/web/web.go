package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"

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
	"points": func(samples []fritz.Snapshot) (string, error) {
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

func (m *Monitor) render(name string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		s := m.status()
		var buf bytes.Buffer
		if err := pages.ExecuteTemplate(&buf, name, s); err != nil {
			return err
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.HTMLBlob(http.StatusOK, buf.Bytes())
	}
}

func (m *Monitor) Handler() http.Handler {
	e := echo.New()
	e.StaticFS("/static", echo.MustSubFS(files, "static"))
	e.GET("/", m.render("index.html"))
	e.GET("/dashboard", m.render("dashboard.html"))
	e.GET("/api/status", func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		s := m.status()
		if s.Error != "" {
			return c.JSON(503, s)
		}
		return c.JSON(200, s)
	})
	return e
}
