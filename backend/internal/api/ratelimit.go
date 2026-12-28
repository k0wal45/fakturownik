package api

import (
	"sync"
	"time"
)

// loginLimiter ogranicza nieudane próby logowania z jednego adresu IP.
type loginLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	entries map[string]*limitEntry
}

type limitEntry struct {
	failures int
	start    time.Time
}

func newLoginLimiter(max int, window time.Duration, now func() time.Time) *loginLimiter {
	return &loginLimiter{max: max, window: window, now: now, entries: map[string]*limitEntry{}}
}

// blocked zwraca czas do odblokowania, jeśli limit dla ip jest wyczerpany.
func (l *loginLimiter) blocked(ip string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[ip]
	if !ok {
		return 0, false
	}
	left := e.start.Add(l.window).Sub(l.now())
	if left <= 0 {
		delete(l.entries, ip)
		return 0, false
	}
	return left, e.failures >= l.max
}

func (l *loginLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// sprzątanie starych wpisów, żeby mapa nie rosła bez końca
	if len(l.entries) > 10000 {
		for k, e := range l.entries {
			if now.Sub(e.start) > l.window {
				delete(l.entries, k)
			}
		}
	}
	e, ok := l.entries[ip]
	if !ok || now.Sub(e.start) > l.window {
		l.entries[ip] = &limitEntry{failures: 1, start: now}
		return
	}
	e.failures++
}

func (l *loginLimiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, ip)
}
