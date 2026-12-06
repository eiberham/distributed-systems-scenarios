package limiter

import (
	"sync"
	"time"
)

type Window struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	startedAt time.Time
	count     int
}

func NewWindow(limit int, window time.Duration) *Window {
	return &Window{
		limit:     limit,
		window:    window,
		startedAt: time.Now(),
	}
}

func (l *Window) Allow() (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	elapsed := time.Since(l.startedAt)
	if elapsed >= l.window {
		l.startedAt = time.Now()
		l.count = 0
		elapsed = 0
	}

	if l.count < l.limit {
		l.count++
		return true, 0
	}

	return false, l.window - elapsed
}
