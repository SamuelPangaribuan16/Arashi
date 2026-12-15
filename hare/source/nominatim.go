package source

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultNominatimURL is the public OpenStreetMap place search.
const DefaultNominatimURL = "https://nominatim.openstreetmap.org/search"

// maxCached bounds the memory of the answer cache.
const maxCached = 500

// Place is a named spot on the map.
type Place struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Kind string  `json:"kind"`
}

type cached struct {
	at     time.Time
	places []Place
}

// NominatimClient looks places up by name, at most one request per
// Interval for everyone, and remembers answers for TTL. The public
// service asks for exactly this: one request a second, and no
// repeated questions.
type NominatimClient struct {
	BaseURL  string
	HTTP     *http.Client
	Interval time.Duration
	TTL      time.Duration

	gate  throttle
	mu    sync.Mutex
	cache map[string]cached
}

// NewNominatimClient returns a client with the public limits.
func NewNominatimClient() *NominatimClient {
	return &NominatimClient{
		BaseURL:  DefaultNominatimURL,
		HTTP:     &http.Client{Timeout: 10 * time.Second},
		Interval: 1100 * time.Millisecond,
		TTL:      time.Hour,
		cache:    map[string]cached{},
	}
}

func (c *NominatimClient) recall(key string) ([]Place, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hit, ok := c.cache[key]
	if !ok || time.Since(hit.at) > c.TTL {
		return nil, false
	}
	return hit.places, true
}

func (c *NominatimClient) remember(key string, ps []Place) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= maxCached {
		c.cache = map[string]cached{}
	}
	c.cache[key] = cached{time.Now(), ps}
}

// Search returns up to five places in Indonesia that match name.
func (c *NominatimClient) Search(
	ctx context.Context, name string,
) ([]Place, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	if ps, ok := c.recall(key); ok {
		return ps, nil
	}
	if err := c.gate.wait(ctx, c.Interval); err != nil {
		return nil, err
	}
	q := url.Values{
		"q": {key}, "format": {"jsonv2"}, "limit": {"5"},
		"countrycodes": {"id"}, "accept-language": {"id"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.BaseURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nominatim: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nominatim: status %d", res.StatusCode)
	}
	ps, err := parsePlaces(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	c.remember(key, ps)
	return ps, nil
}

// parsePlaces decodes a Nominatim answer; it sends numbers as text.
func parsePlaces(r io.Reader) ([]Place, error) {
	var raw []struct {
		Lat  string `json:"lat"`
		Lon  string `json:"lon"`
		Name string `json:"display_name"`
		Type string `json:"type"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("nominatim: decode: %w", err)
	}
	out := make([]Place, 0, len(raw))
	for _, p := range raw {
		lat, err1 := strconv.ParseFloat(p.Lat, 64)
		lon, err2 := strconv.ParseFloat(p.Lon, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		out = append(out, Place{p.Name, lat, lon, p.Type})
	}
	return out, nil
}
