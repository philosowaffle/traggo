package device

import (
	"errors"
	"sync"
	"time"
)

var errTooManyAttempts = errors.New("too many failed login attempts, try again later")

type attempts struct {
	count int
	start time.Time
}

// LoginLimiter throttles failed logins per username using a fixed window in memory.
type LoginLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	entries map[string]*attempts
}

// NewLoginLimiter creates a limiter allowing max login attempts per username in window.
// A max of 0 or less disables throttling.
func NewLoginLimiter(max int, window time.Duration) *LoginLimiter {
	return &LoginLimiter{
		max:     max,
		window:  window,
		entries: make(map[string]*attempts),
	}
}

// Reserve consumes one login attempt for username. It returns errTooManyAttempts when the window is exhausted.
func (l *LoginLimiter) Reserve(username string) error {
	if l == nil || l.max <= 0 {
		return nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := timeNow()
	if l.entries == nil {
		l.entries = make(map[string]*attempts)
	}
	for key, entry := range l.entries {
		if !now.Before(entry.start.Add(l.window)) {
			delete(l.entries, key)
		}
	}

	entry, ok := l.entries[username]
	if !ok {
		entry = &attempts{start: now}
		l.entries[username] = entry
	}
	if entry.count >= l.max {
		return errTooManyAttempts
	}
	entry.count++
	return nil
}

// Reset clears the failed attempts for username after a successful login.
func (l *LoginLimiter) Reset(username string) {
	if l == nil {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, username)
}
