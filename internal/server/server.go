package server

import (
	"context"
	"net/http"
	"time"

	"fritz-monitor/internal/handler"
	"fritz-monitor/internal/monitor"
	"fritz-monitor/internal/storage"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func Start(ctx context.Context, status func() monitor.State, store *storage.Store) error {
	config := echo.StartConfig{
		Address: "127.0.0.1:8080",
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 5 * time.Second
			return nil
		},
	}
	return config.Start(ctx, New(status, store))
}

func New(status func() monitor.State, store *storage.Store) http.Handler {
	e := echo.New()
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod: true, LogRoutePath: true, LogStatus: true, LogLatency: true, HandleError: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			c.Logger().Info("request", "method", v.Method, "route", v.RoutePath, "status", v.Status, "latency", v.Latency)
			return nil
		},
	}))
	e.StaticFS("/static", handler.Static())
	e.GET("/", handler.Render("index.html", status, store))
	e.GET("/dashboard", handler.Render("dashboard.html", status, store))
	e.GET("/api/metrics", handler.Metrics(store))
	e.GET("/api/prometheus", handler.Prometheus(status))
	e.GET("/api/status", handler.Status(status))
	return e
}
