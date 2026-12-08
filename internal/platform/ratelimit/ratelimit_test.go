package ratelimit

import (
	"testing"
	"time"
)

func TestAllowWithinWindow(t *testing.T) {
	limiter := New(2, time.Minute)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	if !limiter.allowAt("alice", now) {
		t.Fatal("first request should be allowed")
	}
	if !limiter.allowAt("alice", now) {
		t.Fatal("second request should be allowed")
	}
	if limiter.allowAt("alice", now) {
		t.Fatal("third request should be rejected")
	}
	if !limiter.allowAt("bob", now) {
		t.Fatal("a different key should have its own budget")
	}
}

func TestWindowResets(t *testing.T) {
	limiter := New(1, time.Minute)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	if !limiter.allowAt("alice", now) {
		t.Fatal("first request should be allowed")
	}
	if limiter.allowAt("alice", now.Add(59*time.Second)) {
		t.Fatal("request before the window ends should be rejected")
	}
	if !limiter.allowAt("alice", now.Add(time.Minute)) {
		t.Fatal("request after the window should be allowed")
	}
}
