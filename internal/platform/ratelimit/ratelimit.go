// Package ratelimit provides a small fixed-window limiter for auth endpoints.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows at most limit events per window per key.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	start  time.Time
	counts map[string]int
}

// New returns a limiter. A non-positive limit rejects everything.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:  limit,
		window: window,
		now:    time.Now,
		counts: make(map[string]int),
	}
}

// Allow reports whether key may perform another event now.
func (l *Limiter) Allow(key string) bool {
	return l.allowAt(key, l.now())
}

func (l *Limiter) allowAt(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.start.IsZero() {
		l.start = now
	}
	if now.Sub(l.start) >= l.window {
		l.start = now
		l.counts = make(map[string]int)
	}

	if l.counts[key] >= l.limit {
		return false
	}
	l.counts[key]++
	return true
}
