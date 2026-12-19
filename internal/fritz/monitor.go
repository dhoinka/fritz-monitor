package fritz

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Status struct {
	At         time.Time `json:"at"`
	Model      string    `json:"model"`
	Firmware   string    `json:"firmware"`
	WANStatus  string    `json:"status"`
	IP         string    `json:"ip"`
	Uptime     *uint64   `json:"uptime"`
	WANSeconds *uint64   `json:"wanSeconds"`
	Received   *uint64   `json:"received"`
	Sent       *uint64   `json:"sent"`
	Hosts      *int      `json:"hosts"`
	Download   *float64  `json:"download"`
	Upload     *float64  `json:"upload"`
	Warnings   []string  `json:"warnings"`
}

// Poll is called serially by the background collector.
func (c *Client) Poll(ctx context.Context, prev Status) (Status, error) {
	if c.services == nil {
		if err := c.discover(ctx); err != nil {
			return Status{}, err
		}
	}
	info, err := c.call(ctx, "DeviceInfo", "GetInfo")
	if err != nil {
		c.services = nil
		return Status{}, fmt.Errorf("device info: %w", err)
	}
	s := Status{Model: info.Model, Firmware: info.Firmware, Uptime: info.Uptime}
	if s.Uptime == nil {
		return Status{}, errors.New("missing device uptime")
	}
	active := ""
	for _, name := range []string{"WANPPPConnection", "WANIPConnection"} {
		r, err := c.call(ctx, name, "GetStatusInfo")
		if errors.Is(err, ErrAuth) {
			return Status{}, err
		}
		if err == nil && (s.WANStatus == "" || r.Status == "Connected") {
			active = name
			s.WANStatus, s.WANSeconds = r.Status, r.WANSeconds
			if s.WANStatus == "Connected" {
				break
			}
		}
	}
	if s.WANStatus == "" {
		s.Warnings = append(s.Warnings, "WAN status unavailable")
	}
	if s.WANStatus == "Connected" {
		r, err := c.call(ctx, active, "GetExternalIPAddress")
		if err != nil || r.IP == "" {
			s.Warnings = append(s.Warnings, "WAN address unavailable")
		} else {
			s.IP = r.IP
		}
	}
	hosts, err := c.call(ctx, "Hosts", "GetHostNumberOfEntries")
	if err != nil || hosts.Hosts == nil {
		s.Warnings = append(s.Warnings, "Host count unavailable")
	} else {
		s.Hosts = hosts.Hosts
	}
	const wan = "WANCommonInterfaceConfig"
	rx, e1 := c.call(ctx, wan, "GetTotalBytesReceived")
	tx, e2 := c.call(ctx, wan, "GetTotalBytesSent")
	s.At = time.Now()
	if e1 != nil || e2 != nil || rx.Received == nil || tx.Sent == nil {
		s.Warnings = append(s.Warnings, "Traffic counters unavailable")
		return s, nil
	}
	s.Received, s.Sent = rx.Received, tx.Sent
	elapsed := s.At.Sub(prev.At).Seconds()
	if elapsed > 0 && elapsed < 20 && prev.Uptime != nil && *s.Uptime >= *prev.Uptime && s.WANStatus == prev.WANStatus && (s.WANSeconds == nil || prev.WANSeconds == nil || *s.WANSeconds >= *prev.WANSeconds) {
		s.Download = rate(prev.Received, s.Received, elapsed)
		s.Upload = rate(prev.Sent, s.Sent, elapsed)
	}
	return s, nil
}

func rate(old, current *uint64, seconds float64) *float64 {
	if old == nil {
		return nil
	}
	// TR-064 ui4 counters wrap at 4 GiB.
	delta := *current - *old
	if *current < *old {
		if *old > 0xffffffff || *old < 0xc0000000 || *current > 0x40000000 {
			return nil
		}
		delta = uint64(uint32(delta))
	}
	mbps := float64(delta) * 8 / seconds / 1e6
	return &mbps
}
