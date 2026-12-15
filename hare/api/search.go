package api

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

// SearchAttribution must be shown with place search results.
const SearchAttribution = "© OpenStreetMap contributors"

// Searcher looks places up by name.
type Searcher interface {
	Search(ctx context.Context, name string) ([]source.Place, error)
}

// Indonesia, with a margin: the spots we accept.
const (
	minLat, maxLat = -12.0, 7.5
	minLon, maxLon = 94.0, 142.0
	minQuery       = 2
	maxQuery       = 100
)

// NearestItem is the forecast point closest to a spot.
type NearestItem struct {
	Point      PointItem `json:"point"`
	City       RegionRef `json:"city"`
	Province   RegionRef `json:"province"`
	DistanceKM float64   `json:"distance_km"`
}

// RegionRef names a region.
type RegionRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// search looks a place up by name, for logged-in users only.
func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	if s.Search == nil {
		writeError(w, http.StatusServiceUnavailable,
			"pencarian tempat tidak tersedia")
		return
	}
	if !s.find.allow(clientKey(r), s.now()) {
		writeError(w, http.StatusTooManyRequests,
			"terlalu banyak pencarian, coba lagi sebentar")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if n := len([]rune(q)); n < minQuery || n > maxQuery {
		writeError(w, http.StatusBadRequest,
			"tulis 2 sampai 100 karakter")
		return
	}
	ps, err := s.Search.Search(r.Context(), q)
	if err != nil {
		fail(w, err)
		return
	}
	if ps == nil {
		ps = []source.Place{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"attribution": SearchAttribution, "data": ps,
	})
}

// spot reads lat and lon, and answers when they are not acceptable.
func spot(
	w http.ResponseWriter, r *http.Request,
) (lat, lon float64, ok bool) {
	q := r.URL.Query()
	lat, err1 := strconv.ParseFloat(q.Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(q.Get("lon"), 64)
	if err1 != nil || err2 != nil {
		writeError(w, http.StatusBadRequest,
			"lat dan lon harus angka")
		return 0, 0, false
	}
	if lat < minLat || lat > maxLat || lon < minLon || lon > maxLon {
		writeError(w, http.StatusBadRequest,
			"koordinat di luar wilayah Indonesia")
		return 0, 0, false
	}
	return lat, lon, true
}

// nearest finds the forecast point closest to a spot.
func (s *Server) nearest(w http.ResponseWriter, r *http.Request) {
	lat, lon, ok := spot(w, r)
	if !ok {
		return
	}
	n, err := s.Store.NearestPoint(r.Context(), lat, lon, s.window())
	if errors.Is(err, store.ErrNoData) {
		writeError(w, http.StatusNotFound, "tidak ada data")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{Attribution, NearestItem{
		Point:      pointItem(n.Place),
		City:       RegionRef{n.City.Code, n.City.Name},
		Province:   RegionRef{n.Province.Code, n.Province.Name},
		DistanceKM: math.Round(n.KM*10) / 10,
	}})
}
