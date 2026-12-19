package monitor

import (
	"sync"

	"github.com/go-co-op/gocron/v2"

	"fritz-monitor/internal/fritz"
)

type State struct {
	fritz.Status
	Error   string         `json:"error"`
	History []fritz.Status `json:"-"`
}

// Published snapshots are immutable. Each reader gets a chronological copy.
type Monitor struct {
	scheduler   gocron.Scheduler
	mu          sync.RWMutex
	samples     [100]fritz.Status
	next, count int
	message     string
}

func (m *Monitor) Record(s fritz.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.samples[m.next] = s
	m.next = (m.next + 1) % len(m.samples)
	m.count = min(m.count+1, len(m.samples))
	m.message = ""
}

func (m *Monitor) ReportError(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.message = message
}

func (m *Monitor) Status() State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := State{Error: m.message, History: make([]fritz.Status, m.count)}
	if m.count == 0 {
		if s.Error == "" {
			s.Error = "Connecting to router…"
		}
		return s
	}
	start := (m.next + len(m.samples) - m.count) % len(m.samples)
	n := copy(s.History, m.samples[start:])
	copy(s.History[n:], m.samples[:m.next])
	s.Status = s.History[m.count-1]
	return s
}
