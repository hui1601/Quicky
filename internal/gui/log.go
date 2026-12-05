package gui

import (
	"sync"
	"time"
)

// EventLog is a bounded FIFO log. The zero value is not usable; use NewEventLog.
type EventLog struct {
	mu       sync.Mutex
	capacity int
	items    []LogEntry
}

// NewEventLog creates a log holding at most capacity entries.
func NewEventLog(capacity int) *EventLog {
	if capacity < 1 {
		capacity = 1
	}
	return &EventLog{capacity: capacity, items: make([]LogEntry, 0, capacity)}
}

// Add appends an entry, dropping the oldest when full. A zero Time is filled
// with the current UTC timestamp.
func (l *EventLog) Add(e LogEntry) {
	if e.Time == "" {
		e.Time = nowStamp()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.items) == l.capacity {
		copy(l.items, l.items[1:])
		l.items[len(l.items)-1] = e
		return
	}
	l.items = append(l.items, e)
}

// Snapshot returns a copy of the log, oldest first.
func (l *EventLog) Snapshot() []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]LogEntry, len(l.items))
	copy(out, l.items)
	return out
}

// Len reports the current number of entries.
func (l *EventLog) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.items)
}

func nowStamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
