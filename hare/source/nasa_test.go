package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const nasaJSON = `{"header":{"fill_value":-999.0},
"properties":{"parameter":{
"T2M":{"20261202":29.3,"20261201":28.7,"20261203":-999.0},
"RH2M":{"20261201":76.5,"20261202":-999.0,"20261203":-999.0},
"WS10M":{"20261201":2.4,"20261202":1.6,"20261203":-999.0}}}}`

// TestParseNASA tests ordering and the fill value.
func TestParseNASA(t *testing.T) {
	days, err := ParseNASA(strings.NewReader(nasaJSON))
	require.NoError(t, err)
	require.Len(t, days, 2) // the empty day is dropped
	assert.Equal(t, 1, days[0].Date.Day())
	assert.InDelta(t, 28.7, *days[0].TempC, 0.001)
	assert.Nil(t, days[1].Humidity)

	for _, bad := range []string{"x", `{}`} {
		_, err = ParseNASA(strings.NewReader(bad))
		assert.Error(t, err)
	}
}

// TestNASADaily tests the request and error status.
func TestNASADaily(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			assert.Equal(t, "-6.1800", q.Get("latitude"))
			assert.Equal(t, "106.8300", q.Get("longitude"))
			assert.Equal(t, "20261201", q.Get("start"))
			assert.Equal(t, "20261203", q.Get("end"))
			w.WriteHeader(status)
			_, _ = w.Write([]byte(nasaJSON))
		}))
	defer srv.Close()

	c := NewNASAClient()
	c.BaseURL, c.Interval = srv.URL, 0
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	get := func() ([]NASADay, error) {
		return c.Daily(context.Background(),
			-6.18, 106.83, start, start.AddDate(0, 0, 2))
	}

	days, err := get()
	require.NoError(t, err)
	assert.Len(t, days, 2)

	status = http.StatusTooManyRequests
	_, err = get()
	assert.ErrorContains(t, err, "429")
}
