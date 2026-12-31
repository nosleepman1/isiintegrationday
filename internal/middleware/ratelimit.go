package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	maxTrackedVisitors = 10000
	evictThreshold     = 2000
)

// RateLimiter provides a bounded per-IP fixed-window rate limiter resistant to header spoofing.
type RateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	visitors map[string]*visitor
}

type visitor struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:    limit,
		window:   window,
		visitors: make(map[string]*visitor),
	}
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		now := time.Now()

		rl.mu.Lock()
		if len(rl.visitors) > evictThreshold {
			for k, existing := range rl.visitors {
				if now.After(existing.resetAt) {
					delete(rl.visitors, k)
				}
			}
		}
		v, ok := rl.visitors[ip]
		if !ok || now.After(v.resetAt) {
			if !ok && len(rl.visitors) >= maxTrackedVisitors {
				// Prevent unbounded memory growth under distributed flood.
				rl.visitors = make(map[string]*visitor)
			}
			v = &visitor{count: 0, resetAt: now.Add(rl.window)}
			rl.visitors[ip] = v
		}
		v.count++
		allowed := v.count <= rl.limit
		rl.mu.Unlock()

		if !allowed {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Retry-After", "60")
			http.Error(w, `{"success":false,"error":"Trop de requêtes, veuillez patienter une minute"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP extracts the real client address without trusting spoofable leftmost X-Forwarded-For values.
func clientIP(r *http.Request) string {
	remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteHost = r.RemoteAddr
	}
	parsedRemote := net.ParseIP(remoteHost)
	isTrustedProxy := parsedRemote != nil && (parsedRemote.IsLoopback() || parsedRemote.IsPrivate())

	if isTrustedProxy {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			// Caddy appends the immediate peer at the rightmost position, preventing client spoofing.
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				candidate := strings.TrimSpace(parts[i])
				if candidate == "" {
					continue
				}
				if ip := net.ParseIP(candidate); ip != nil && !ip.IsLoopback() && !ip.IsPrivate() {
					return candidate
				}
			}
			last := strings.TrimSpace(parts[len(parts)-1])
			if last != "" {
				return last
			}
		}
	}
	return remoteHost
}

// LoginGuard protects admin accounts from distributed password brute-forcing regardless of IP rotation.
type LoginGuard struct {
	mu          sync.Mutex
	maxFailures int
	lockWindow  time.Duration
	attempts    map[string]*loginAttempt
}

type loginAttempt struct {
	failures    int
	lockedUntil time.Time
	lastSeen    time.Time
}

func NewLoginGuard(maxFailures int, lockWindow time.Duration) *LoginGuard {
	return &LoginGuard{
		maxFailures: maxFailures,
		lockWindow:  lockWindow,
		attempts:    make(map[string]*loginAttempt),
	}
}

func (g *LoginGuard) IsLocked(email string) bool {
	key := strings.ToLower(strings.TrimSpace(email))
	if key == "" {
		return false
	}
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	a, ok := g.attempts[key]
	if !ok {
		return false
	}
	if !a.lockedUntil.IsZero() && now.Before(a.lockedUntil) {
		return true
	}
	if now.After(a.lastSeen.Add(g.lockWindow)) {
		delete(g.attempts, key)
	}
	return false
}

func (g *LoginGuard) RecordFailure(email string) {
	key := strings.ToLower(strings.TrimSpace(email))
	if key == "" {
		return
	}
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.attempts) > 5000 {
		for k, v := range g.attempts {
			if now.After(v.lastSeen.Add(g.lockWindow)) {
				delete(g.attempts, k)
			}
		}
	}
	a, ok := g.attempts[key]
	if !ok || now.After(a.lastSeen.Add(g.lockWindow)) {
		a = &loginAttempt{}
		g.attempts[key] = a
	}
	a.failures++
	a.lastSeen = now
	if a.failures >= g.maxFailures {
		a.lockedUntil = now.Add(g.lockWindow)
	}
}

func (g *LoginGuard) Reset(email string) {
	key := strings.ToLower(strings.TrimSpace(email))
	g.mu.Lock()
	delete(g.attempts, key)
	g.mu.Unlock()
}
