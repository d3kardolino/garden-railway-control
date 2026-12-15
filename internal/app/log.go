package app

import (
	"sync"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// LogEntry is one line of the bus debug page.
type LogEntry struct {
	Seq          int64             `json:"seq"`
	Time         time.Time         `json:"time"`
	Dir          bus.Direction     `json:"dir"`
	Hex          string            `json:"hex"`
	Kind         station.EventKind `json:"kind"`
	Text         string            `json:"text"`
	FromHandheld bool              `json:"fromHandheld"`
	LocoAddr     int               `json:"locoAddr,omitempty"`
}

// LogRing is a bounded in-memory bus log. Troubleshooting needs the recent
// past, not the whole evening, and nothing here should grow without bound.
type LogRing struct {
	mu      sync.Mutex
	entries []LogEntry
	size    int
	next    int64
}

// NewLogRing creates a ring holding size entries.
func NewLogRing(size int) *LogRing {
	if size <= 0 {
		size = 2000
	}
	return &LogRing{size: size}
}

// Append records an entry and returns it with its sequence number filled in.
func (r *LogRing) Append(e LogEntry) LogEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	e.Seq = r.next
	r.entries = append(r.entries, e)
	if len(r.entries) > r.size {
		r.entries = r.entries[len(r.entries)-r.size:]
	}
	return e
}

// Tail returns the last n entries, oldest first.
func (r *LogRing) Tail(n int) []LogEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || n > len(r.entries) {
		n = len(r.entries)
	}
	out := make([]LogEntry, n)
	copy(out, r.entries[len(r.entries)-n:])
	return out
}

// Clear empties the log.
func (r *LogRing) Clear() {
	r.mu.Lock()
	r.entries = nil
	r.mu.Unlock()
}
