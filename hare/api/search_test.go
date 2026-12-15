package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

type fakeSearch struct {
	places []source.Place
	err    error
	asked  string
}

func (f *fakeSearch) Search(
	_ context.Context, name string,
) ([]source.Place, error) {
	f.asked = name
	return f.places, f.err
}

func doWith(
	srv *Server, path string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: goodToken})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// TestSearch tests place search, its checks, and its failures.
func TestSearch(t *testing.T) {
	fs := &fakeSearch{places: []source.Place{
		{Name: "Laguboti, Toba", Lat: 2.33, Lon: 99.1}}}
	srv := New(fakeReader{}, newFakeAccounts())
	srv.Search = fs

	rec := doWith(srv, "/api/v1/search?q=%20laguboti%20")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "laguboti", fs.asked)
	var got struct {
		Attribution string
		Data        []source.Place
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, SearchAttribution, got.Attribution)
	require.Len(t, got.Data, 1)
	assert.Equal(t, "Laguboti, Toba", got.Data[0].Name)

	for _, q := range []string{"", "a"} {
		rec = doWith(srv, "/api/v1/search?q="+q)
		assert.Equal(t, http.StatusBadRequest, rec.Code, q)
	}

	fs.places = nil
	rec = doWith(srv, "/api/v1/search?q=zzz")
	assert.JSONEq(t, `{"attribution":"`+SearchAttribution+
		`","data":[]}`, rec.Body.String())

	fs.err = errors.New("down")
	rec = doWith(srv, "/api/v1/search?q=zzz")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	srv.Search = nil
	rec = doWith(srv, "/api/v1/search?q=zzz")
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

// TestSearchLimit tests the per-visitor limit on searches.
func TestSearchLimit(t *testing.T) {
	srv := New(fakeReader{}, newFakeAccounts())
	srv.Search = &fakeSearch{}
	var last int
	for i := 0; i < 21; i++ {
		last = doWith(srv, "/api/v1/search?q=abc").Code
	}
	assert.Equal(t, http.StatusTooManyRequests, last)
}

// TestNearest tests the closest point, and the spots it refuses.
func TestNearest(t *testing.T) {
	lat, lon := 2.4, 99.0
	f := fakeReader{near: store.Nearest{
		Place: store.Latest{
			Region: store.Region{
				Code: "12.12.01.2001", Lat: &lat, Lon: &lon},
			Village: "Laguboti", TempC: f64(24)},
		City:     store.Region{Code: "12.12", Name: "Toba"},
		Province: store.Region{Code: "12", Name: "Sumatera Utara"},
		KM:       3.449,
	}}
	rec := do(f, http.MethodGet, "/api/v1/nearest?lat=2.33&lon=99.1")
	require.Equal(t, http.StatusOK, rec.Code)
	var got struct{ Data NearestItem }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, "Laguboti", got.Data.Point.Village)
	assert.Equal(t, "12", got.Data.Province.Code)
	assert.Equal(t, "12.12", got.Data.City.Code)
	assert.InDelta(t, 3.4, got.Data.DistanceKM, 1e-9)

	for _, q := range []string{
		"lat=x&lon=99", "lat=2", "lat=48.8&lon=2.3", "lat=2&lon=200",
	} {
		rec = do(f, http.MethodGet, "/api/v1/nearest?"+q)
		assert.Equal(t, http.StatusBadRequest, rec.Code, q)
	}

	none := fakeReader{err: store.ErrNoData}
	rec = do(none, http.MethodGet, "/api/v1/nearest?lat=2&lon=99")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
