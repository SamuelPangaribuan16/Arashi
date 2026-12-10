package api

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// maxTracked bounds the memory of the limiter; when exceeded the
// oldest knowledge is simply dropped.
const maxTracked = 10000

// limiter allows at most limit hits per key in a sliding window.
type limiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{
		hits:   map[string][]time.Time{},
		limit:  limit,
		window: window,
	}
}

// allow records a hit and reports whether it is within the limit.
func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.hits) > maxTracked {
		l.hits = map[string][]time.Time{}
	}
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.limit {
		l.hits[key] = recent
		return false
	}
	l.hits[key] = append(recent, now)
	return true
}

// clientKey identifies the caller by IP. Behind a reverse proxy this
// is the proxy's address, so the limit is then shared.
func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
