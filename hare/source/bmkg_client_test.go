package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(srv *httptest.Server) *BMKGClient {
	c := NewBMKGClient()
	c.BaseURL = srv.URL
	c.Interval = 50 * time.Millisecond
	return c
}

// TestFetch tests success, not-found, and server error.
func TestFetch(t *testing.T) {
	sample, err := os.ReadFile("testdata/bmkg_sample.json")
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("adm4") {
			case "31.71.01.1001":
				w.Write(sample)
			case "boom":
				w.WriteHeader(http.StatusBadGateway)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
	defer srv.Close()

	c := newTestClient(srv)
	ctx := context.Background()

	resp, err := c.Fetch(ctx, "31.71.01.1001")
	require.NoError(t, err)
	assert.Equal(t, "31.71.01.1001", resp.Location.ADM4)

	_, err = c.Fetch(ctx, "00.00.00.0000")
	assert.ErrorIs(t, err, ErrNotFound)

	_, err = c.Fetch(ctx, "boom")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)
}

// TestFetchRateLimit tests that requests are spaced by Interval.
func TestFetchRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
	defer srv.Close()

	c := newTestClient(srv)
	start := time.Now()
	for i := 0; i < 3; i++ {
		c.Fetch(context.Background(), "x")
	}
	assert.GreaterOrEqual(t, time.Since(start),
		100*time.Millisecond)
}

// TestWindMS tests km/h to m/s conversion.
func TestWindMS(t *testing.T) {
	v := 36.0
	e := BMKGEntry{WindKMH: &v}
	assert.InDelta(t, 10.0, *e.WindMS(), 0.001)

	var none BMKGEntry
	assert.Nil(t, none.WindMS())
}
