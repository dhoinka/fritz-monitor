package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/dhoinka/fritz-monitor/internal/monitor"

	"github.com/labstack/echo/v5"
)

// Prometheus exposes one consistent reading in Prometheus text format.
// Only fixed names and numeric values are emitted, with no router-provided labels.
func Prometheus(status func() monitor.State) echo.HandlerFunc {
	return func(c *echo.Context) error {
		s := status()
		var b strings.Builder
		write := func(name, help, kind string, value any) {
			name = "fritz_" + name
			fmt.Fprintf(&b, "# HELP %s %s\n", name, help)
			fmt.Fprintf(&b, "# TYPE %s %s\n", name, kind)
			fmt.Fprintf(&b, "%s %v\n", name, value)
		}
		up := 0
		if s.Error == "" && !s.At.IsZero() {
			up = 1
		}
		write("up", "Whether the latest router poll succeeded.", "gauge", up)
		if !s.At.IsZero() {
			write("last_success_timestamp_seconds", "Unix time of the last successful router poll.", "gauge", s.At.Unix())
		}
		if up == 1 {
			if s.Uptime != nil {
				write("uptime_seconds", "Router uptime in seconds.", "gauge", *s.Uptime)
			}
			if s.WANSeconds != nil {
				write("wan_uptime_seconds", "WAN connection uptime in seconds.", "gauge", *s.WANSeconds)
			}
			if s.WANStatus != "" {
				connected := 0
				if s.WANStatus == "Connected" {
					connected = 1
				}
				write("wan_connected", "Whether the WAN connection is connected.", "gauge", connected)
			}
			if s.Hosts != nil {
				write("known_hosts", "Known hosts including inactive entries.", "gauge", *s.Hosts)
			}
			if s.Received != nil {
				write("wan_received_bytes_total", "WAN bytes received from the router counter.", "counter", *s.Received)
			}
			if s.Sent != nil {
				write("wan_sent_bytes_total", "WAN bytes sent from the router counter.", "counter", *s.Sent)
			}
			if s.Download != nil {
				write("wan_download_bits_per_second", "Download rate in bits per second.", "gauge", *s.Download*1e6)
			}
			if s.Upload != nil {
				write("wan_upload_bits_per_second", "Upload rate in bits per second.", "gauge", *s.Upload*1e6)
			}
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.Blob(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(b.String()))
	}
}
