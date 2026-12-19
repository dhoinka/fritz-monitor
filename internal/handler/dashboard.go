package handler

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/monitor"
	"github.com/dhoinka/fritz-monitor/internal/storage"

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

func duration(seconds *int64) string {
	if seconds == nil {
		return "—"
	}
	n := *seconds
	return fmt.Sprintf("%dd %dh %dm", n/86400, n/3600%24, n/60%60)
}

func Render(name string, status func() monitor.State, store *storage.Store) echo.HandlerFunc {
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

func Static() fs.FS {
	return echo.MustSubFS(files, "static")
}
