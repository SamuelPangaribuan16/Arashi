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
	detail store.Latest
	points []store.Latest
	slots  []store.Slot
	near   store.Nearest
	months []store.Month
	err    error
}

func (f fakeReader) History(
	_ context.Context, _ string, _ time.Time,
) ([]store.Month, error) {
	return f.months, f.err
}

func (f fakeReader) CityDetail(
	_ context.Context, _ string, _ store.Window,
) (store.Latest, []store.Latest, error) {
	return f.detail, f.points, f.err
}

func (f fakeReader) NearestPoint(
	_ context.Context, _, _ float64, _ store.Window,
) (store.Nearest, error) {
	return f.near, f.err
}

func (f fakeReader) Forecast(
	_ context.Context, _ string, _ store.Window, _ time.Duration,
) ([]store.Slot, error) {
	return f.slots, f.err
}

func (f fakeReader) ProvinceLatest(
	_ context.Context, _ store.Window,
) ([]store.Aggregate, error) {
	return f.provs, f.err
}

func (f fakeReader) CitiesLatest(
	_ context.Context, province string, _ store.Window,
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

// TestPoints tests a city with its forecast points.
func TestPoints(t *testing.T) {
	f := fakeReader{
		detail: store.Latest{
			Region: store.Region{Code: "12.12", Name: "Toba"},
			TempC:  f64(26.04), Points: 2, Condition: "Hujan Ringan",
		},
		points: []store.Latest{{
			Region: store.Region{
				Code: "12.12.01.2001", Name: "Desa"},
			TempC:   f64(25),
			Village: "Laguboti", District: "Laguboti",
			Condition: "Berawan",
		}, {
			Region: store.Region{
				Code: "12.12.02.2001", Name: "Lain"},
			TempC: f64(27.1),
		}},
	}
	rec := do(f, http.MethodGet, "/api/v1/cities/12.12/points")
	require.Equal(t, http.StatusOK, rec.Code)

	var got struct {
		Attribution string
		Data        CityDetail
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, Attribution, got.Attribution)
	assert.Equal(t, 2, got.Data.City.Points)
	assert.Equal(t, "Hujan Ringan", got.Data.City.Condition)
	assert.InDelta(t, 26.0, *got.Data.City.TempC, 0.001)
	require.Len(t, got.Data.Points, 2)
	assert.Equal(t, "Laguboti", got.Data.Points[0].Village)
	// without a village name the region name stands in
	assert.Equal(t, "Lain", got.Data.Points[1].Village)

	none := fakeReader{err: store.ErrNoData}
	rec = do(none, http.MethodGet, "/api/v1/cities/99.99/points")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// TestForecast tests the coming days of a city.
func TestForecast(t *testing.T) {
	at := time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC)
	f := fakeReader{slots: []store.Slot{
		{At: at, TempC: f64(27.04), RainMM: f64(2),
			Condition: "Hujan Ringan", Points: []store.SlotPoint{
				{Code: "a", TempC: f64(26), Condition: "Berawan"},
				{Code: "b", TempC: f64(28.1),
					Condition: "Hujan Ringan"},
			}},
		{At: at.Add(3 * time.Hour), TempC: f64(30),
			Condition: "Cerah"},
	}}
	rec := do(f, http.MethodGet, "/api/v1/cities/12.12/forecast")
	require.Equal(t, http.StatusOK, rec.Code)

	var got struct {
		Attribution string
		Data        Forecast
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, Attribution, got.Attribution)
	require.Len(t, got.Data.Slots, 2)
	assert.InDelta(t, 27.0, *got.Data.Slots[0].TempC, 0.001)
	assert.Len(t, got.Data.Slots[0].Points, 2)
	// 17:00 and 20:00 UTC are 00:00 and 03:00 the next day in WIB
	require.Len(t, got.Data.Days, 1)
	assert.Equal(t, "2026-12-16", got.Data.Days[0].Date)
	assert.Equal(t, "Hujan Ringan", got.Data.Days[0].Condition)
	assert.InDelta(t, 27.0, *got.Data.Days[0].TempMin, 0.1)
	assert.InDelta(t, 30.0, *got.Data.Days[0].TempMax, 0.1)

	none := do(fakeReader{}, http.MethodGet,
		"/api/v1/cities/99.99/forecast")
	assert.Equal(t, http.StatusNotFound, none.Code)
	bad := do(fakeReader{err: store.ErrNoData}, http.MethodGet,
		"/api/v1/cities/12.12/forecast")
	assert.Equal(t, http.StatusInternalServerError, bad.Code)
}
