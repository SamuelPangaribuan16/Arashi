package source

import (
	"context"
	"sync"
	"time"
)

// throttle spaces requests at least an interval apart.
type throttle struct {
	mu   sync.Mutex
	last time.Time
}

// wait reserves the next request slot and blocks until it arrives.
func (t *throttle) wait(
	ctx context.Context, interval time.Duration,
) error {
	t.mu.Lock()
	next := t.last.Add(interval)
	if now := time.Now(); next.Before(now) {
		next = now
	}
	t.last = next
	t.mu.Unlock()

	select {
	case <-time.After(time.Until(next)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
