package monitor

import (
	"sync"

	"github.com/dhoinka/fritz-monitor/internal/fritz"
	"github.com/dhoinka/fritz-monitor/internal/storage"

	"github.com/go-co-op/gocron/v2"
)

type State struct {
	fritz.Status
	Error string `json:"error"`
}

type Monitor struct {
	scheduler gocron.Scheduler
	store     *storage.Store
	mu        sync.RWMutex
	latest    State
}

func (m *Monitor) Record(s fritz.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latest = State{Status: s}
}

func (m *Monitor) ReportError(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latest.Error = message
}

func (m *Monitor) Status() State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := m.latest
	if s.At.IsZero() && s.Error == "" {
		s.Error = "Connecting to router…"
	}
	return s
}
