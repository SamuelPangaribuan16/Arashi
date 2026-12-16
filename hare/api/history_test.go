package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"go.bfi.io/bfitech/hare/store"
)

// TestHistory tests the monthly history of a city.
func TestHistory(t *testing.T) {
	f := fakeReader{months: []store.Month{{
		Month: "2026-10", TempC: f64(26.44), Days: 31,
	}}}

	rec := do(f, http.MethodGet, "/api/v1/cities/12.12/history")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"month":"2026-10"`)
	assert.Contains(t, rec.Body.String(), `"temp_c":26.4`)
	assert.Contains(t, rec.Body.String(), "NASA POWER")

	rec = do(fakeReader{}, http.MethodGet,
		"/api/v1/cities/12.12/history")
	assert.Contains(t, rec.Body.String(), `"data":[]`)

	rec = do(fakeReader{err: assert.AnError}, http.MethodGet,
		"/api/v1/cities/12.12/history")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
