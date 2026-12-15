package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const nominatimSample = `[
 {"lat":"2.3361","lon":"99.1","display_name":"Laguboti, Toba, Sumut",
  "type":"administrative"},
 {"lat":"x","lon":"1","display_name":"broken","type":"road"}]`

// TestSearchPlaces tests parsing, the Indonesian filter, the user
// agent, and the answer cache.
func TestSearchPlaces(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			q := r.URL.Query()
			assert.Equal(t, "laguboti", q.Get("q"))
			assert.Equal(t, "id", q.Get("countrycodes"))
			assert.Equal(t, UserAgent, r.UserAgent())
			w.Write([]byte(nominatimSample))
		}))
	defer srv.Close()

	c := NewNominatimClient()
	c.BaseURL = srv.URL
	c.Interval = 10 * time.Millisecond
	ctx := context.Background()

	ps, err := c.Search(ctx, "  Laguboti ")
	require.NoError(t, err)
	require.Len(t, ps, 1, "the broken place is dropped")
	assert.InDelta(t, 2.3361, ps[0].Lat, 1e-6)
	assert.Equal(t, "Laguboti, Toba, Sumut", ps[0].Name)

	_, err = c.Search(ctx, "LAGUBOTI")
	require.NoError(t, err)
	assert.EqualValues(t, 1, calls.Load(), "second answer is cached")
}

// TestSearchErrors tests a failing service and the cache limit.
func TestSearchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
	defer srv.Close()
	c := NewNominatimClient()
	c.BaseURL = srv.URL
	c.Interval = time.Millisecond
	_, err := c.Search(context.Background(), "x")
	assert.ErrorContains(t, err, "429")

	for i := 0; i < maxCached+1; i++ {
		c.remember(time.Duration(i).String(), nil)
	}
	assert.LessOrEqual(t, len(c.cache), maxCached)

	_, err = parsePlaces(httptest.NewRecorder().Body)
	assert.Error(t, err)
}
