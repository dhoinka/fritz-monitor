package handler

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/monitor"
	"github.com/dhoinka/fritz-monitor/internal/storage"

	"github.com/labstack/echo/v5"
)

func Status(status func() monitor.State) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		s := status()
		if s.Error != "" {
			return c.JSON(http.StatusServiceUnavailable, s)
		}
		return c.JSON(http.StatusOK, s)
	}
}

func Metrics(store *storage.Store) echo.HandlerFunc {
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
