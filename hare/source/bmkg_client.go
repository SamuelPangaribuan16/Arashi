package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// DefaultBMKGURL is the public forecast endpoint.
const DefaultBMKGURL = "https://api.bmkg.go.id" +
	"/publik/prakiraan-cuaca"

// UserAgent identifies this crawler to BMKG.
const UserAgent = "arashi/0.1"

// ErrNotFound means BMKG has no forecast for the region code.
var ErrNotFound = errors.New("bmkg: region not found")

// BMKGClient fetches forecasts, at most one request per Interval.
type BMKGClient struct {
	BaseURL  string
	HTTP     *http.Client
	Interval time.Duration

	mu   sync.Mutex
	last time.Time
}

// NewBMKGClient returns a client limited to 50 requests per minute;
// BMKG allows 60 per minute per IP.
func NewBMKGClient() *BMKGClient {
	return &BMKGClient{
		BaseURL:  DefaultBMKGURL,
		HTTP:     &http.Client{Timeout: 20 * time.Second},
		Interval: 1200 * time.Millisecond,
	}
}

// wait reserves the next request slot and blocks until it arrives.
func (c *BMKGClient) wait(ctx context.Context) error {
	c.mu.Lock()
	next := c.last.Add(c.Interval)
	if now := time.Now(); next.Before(now) {
		next = now
	}
	c.last = next
	c.mu.Unlock()

	select {
	case <-time.After(time.Until(next)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Fetch gets the forecast of one adm4 (village) code.
func (c *BMKGClient) Fetch(
	ctx context.Context, adm4 string,
) (*BMKGResponse, error) {
	if err := c.wait(ctx); err != nil {
		return nil, err
	}

	u := c.BaseURL + "?adm4=" + url.QueryEscape(adm4)
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bmkg: %w", err)
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case res.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("bmkg: status %d", res.StatusCode)
	}
	return ParseBMKG(io.LimitReader(res.Body, 1<<20))
}

// WindMS returns wind speed in m/s; BMKG reports km/h.
func (e BMKGEntry) WindMS() *float64 {
	if e.WindKMH == nil {
		return nil
	}
	ms := *e.WindKMH / 3.6
	return &ms
}
