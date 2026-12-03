package auth

import (
	"strings"
	"sync"
	"time"
)

const (
	signInMaxFailures = 5
	signInWindow      = time.Minute
)

type failureWindow struct {
	start time.Time
	count int
}

// signInLimiter counts failed sign-ins per email and IP in memory (ADR 0001).
type signInLimiter struct {
	mu       sync.Mutex
	now      func() time.Time
	failures map[string]failureWindow
}

func newSignInLimiter(now func() time.Time) *signInLimiter {
	return &signInLimiter{now: now, failures: map[string]failureWindow{}}
}

func limiterKey(email, ip string) string {
	return strings.ToLower(strings.TrimSpace(email)) + "|" + ip
}

func (l *signInLimiter) blocked(email, ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.current(limiterKey(email, ip))
	return ok && w.count >= signInMaxFailures
}

func (l *signInLimiter) fail(email, ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := limiterKey(email, ip)
	w, ok := l.current(key)
	if !ok {
		w = failureWindow{start: l.now()}
	}
	w.count++
	l.failures[key] = w
}

func (l *signInLimiter) reset(email, ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, limiterKey(email, ip))
}

func (l *signInLimiter) current(key string) (failureWindow, bool) {
	w, ok := l.failures[key]
	if ok && !l.now().Before(w.start.Add(signInWindow)) {
		delete(l.failures, key)
		return failureWindow{}, false
	}
	return w, ok
}
