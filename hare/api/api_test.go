package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/store"
)

type fakeReader struct {
	provs  []store.Aggregate
	cities map[string][]store.Latest
	err    error
}

func (f fakeReader) ProvinceLatest(
	_ context.Context, _ time.Time,
) ([]store.Aggregate, error) {
	return f.provs, f.err
}

func (f fakeReader) CitiesLatest(
	_ context.Context, province string, _ time.Time,
) ([]store.Latest, error) {
	return f.cities[province], f.err
}

func f64(v float64) *float64 { return &v }

func do(f fakeReader, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: goodToken})
	rec := httptest.NewRecorder()
	New(f, newFakeAccounts()).Handler().ServeHTTP(rec, req)
	return rec
}

// TestHealth tests the liveness endpoint.
func TestHealth(t *testing.T) {
	rec := do(fakeReader{}, http.MethodGet, "/healthz")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"status":"ok"`)
}

// TestProvinces tests the national map data.
func TestProvinces(t *testing.T) {
	t0 := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	f := fakeReader{provs: []store.Aggregate{{
		Region: store.Region{Code: "31", Name: "DKI Jakarta"},
		Cities: 2, ObservedAt: t0, TempC: f64(32),
	}}}

	rec := do(f, http.MethodGet, "/api/v1/provinces")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "http://localhost:5173",
		rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, rec.Header().Get("Content-Type"),
		"application/json")

	var body struct {
		Attribution string         `json:"attribution"`
		Data        []ProvinceItem `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Contains(t, body.Attribution, "BMKG")
	require.Len(t, body.Data, 1)
	assert.Equal(t, "31", body.Data[0].Code)
	assert.Equal(t, 2, body.Data[0].Cities)
	assert.InDelta(t, 32, *body.Data[0].TempC, 0.01)
	assert.Nil(t, body.Data[0].Humidity)
}

// TestEmptyIsList tests that no data gives [] and not null.
func TestEmptyIsList(t *testing.T) {
	rec := do(fakeReader{}, http.MethodGet, "/api/v1/provinces")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"data":[]`)
}

// TestCities tests cities of one province.
func TestCities(t *testing.T) {
	f := fakeReader{cities: map[string][]store.Latest{
		"31": {{
			Region: store.Region{
				Code: "31.71", Name: "Jakarta Pusat"},
			Condition: "Hujan Ringan",
			TempC:     f64(30),
		}},
	}}

	rec := do(f, http.MethodGet, "/api/v1/provinces/31/cities")
	assert.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Data []CityItem `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data, 1)
	assert.Equal(t, "Jakarta Pusat", body.Data[0].Name)
	assert.Equal(t, "Hujan Ringan", body.Data[0].Condition)

	rec = do(f, http.MethodGet, "/api/v1/provinces/99/cities")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"data":[]`)
}

// TestErrorHidesDetails tests that internals are not leaked.
func TestErrorHidesDetails(t *testing.T) {
	f := fakeReader{err: errors.New("password=secret")}
	rec := do(f, http.MethodGet, "/api/v1/provinces")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "secret")
}

// TestMethodNotAllowed tests that only GET is routed.
func TestMethodNotAllowed(t *testing.T) {
	rec := do(fakeReader{}, http.MethodPost, "/api/v1/provinces")
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

// TestRoundingAndUTC tests float noise removal and UTC output.
func TestRoundingAndUTC(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	t0 := time.Date(2026, 12, 10, 14, 0, 0, 0, wib)
	f := fakeReader{provs: []store.Aggregate{{
		Region: store.Region{Code: "31", Name: "DKI Jakarta"},
		Cities: 3, ObservedAt: t0,
		TempC:  f64(30.333333333333332),
		WindMS: f64(1.2999999523162842),
	}}}

	rec := do(f, http.MethodGet, "/api/v1/provinces")
	assert.Contains(t, rec.Body.String(), `"temp_c":30.3,`)
	assert.Contains(t, rec.Body.String(), `"wind_ms":1.3,`)
	assert.Contains(t, rec.Body.String(),
		`"observed_at":"2026-12-10T07:00:00Z"`)
}

// TestCancelledIsNotAnError tests that a request the browser dropped
// is logged as information only.
func TestCancelledIsNotAnError(t *testing.T) {
	var out bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	defer slog.SetDefault(old)

	f := fakeReader{err: fmt.Errorf("db: %w", context.Canceled)}
	do(f, http.MethodGet, "/api/v1/provinces")

	assert.Contains(t, out.String(), "level=INFO")
	assert.NotContains(t, out.String(), "level=ERROR")
}
