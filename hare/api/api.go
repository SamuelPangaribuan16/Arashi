// Package api serves weather data to the frontend over REST.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"time"

	"go.bfi.io/bfitech/hare/store"
)

// Attribution is required by BMKG wherever its data is shown.
const Attribution = "Sumber data: BMKG " +
	"(Badan Meteorologi, Klimatologi, dan Geofisika)"

// Reader is the part of store.Store that the API needs.
type Reader interface {
	ProvinceLatest(
		ctx context.Context, w store.Window,
	) ([]store.Aggregate, error)
	CitiesLatest(
		ctx context.Context, province string, w store.Window,
	) ([]store.Latest, error)
	CityDetail(
		ctx context.Context, city string, w store.Window,
	) (store.Latest, []store.Latest, error)
	Forecast(
		ctx context.Context, city string, w store.Window,
		ahead time.Duration,
	) ([]store.Slot, error)
	NearestPoint(
		ctx context.Context, lat, lon float64, w store.Window,
	) (store.Nearest, error)
	History(
		ctx context.Context, city string, since time.Time,
	) ([]store.Month, error)
}

// Server serves the REST API.
type Server struct {
	Store  Reader
	MaxAge time.Duration // ignore data fetched longer ago
	Origin string        // allowed CORS origin; empty disables
	Now    func() time.Time

	Search       Searcher // place search; nil turns it off
	Auth         Accounts // users and sessions
	SecureCookie bool     // mark the session cookie Secure (HTTPS)

	limit *limiter
	find  *limiter
}

// New returns a Server with development defaults. Weather data is
// served only to logged-in users, so accounts are required.
func New(st Reader, auth Accounts) *Server {
	return &Server{
		Store:  st,
		Auth:   auth,
		MaxAge: 48 * time.Hour,
		Origin: "http://localhost:5173",
		limit:  newLimiter(10, time.Minute),
		find:   newLimiter(20, time.Minute),
	}
}

// Weather holds the measurements; null when unknown.
type Weather struct {
	TempC    *float64 `json:"temp_c"`
	Humidity *float64 `json:"humidity"`
	WindMS   *float64 `json:"wind_ms"`
	RainMM   *float64 `json:"rain_mm"`
}

// ProvinceItem is one province on the national map.
type ProvinceItem struct {
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Cities     int       `json:"cities"`
	ObservedAt time.Time `json:"observed_at"`
	FetchedAt  time.Time `json:"fetched_at"` // oldest crawl behind it
	Weather
}

// CityItem is one city inside a province.
type CityItem struct {
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Condition  string    `json:"condition"`
	Village    string    `json:"village"`  // BMKG forecast point
	District   string    `json:"district"` // its kecamatan
	Points     int       `json:"points"`   // places averaged
	ObservedAt time.Time `json:"observed_at"`
	FetchedAt  time.Time `json:"fetched_at"` // oldest crawl behind it
	Weather
}

// PointItem is one forecast point (a village) of a city.
type PointItem struct {
	Code       string    `json:"code"`
	Village    string    `json:"village"`
	District   string    `json:"district"`
	Lat        *float64  `json:"lat"`
	Lon        *float64  `json:"lon"`
	Condition  string    `json:"condition"`
	ObservedAt time.Time `json:"observed_at"`
	Weather
}

// CityDetail is a city and its points.
type CityDetail struct {
	City   CityItem    `json:"city"`
	Points []PointItem `json:"points"`
}

// round1 rounds to one decimal. The database stores REAL, which
// otherwise leaks float noise such as 1.2999999523.
func round1(v *float64) *float64 {
	if v == nil {
		return nil
	}
	r := math.Round(*v*10) / 10
	return &r
}

func weather(t, h, w, r *float64) Weather {
	return Weather{round1(t), round1(h), round1(w), round1(r)}
}

type envelope struct {
	Attribution string `json:"attribution"`
	Data        any    `json:"data"`
}

// Handler returns the routed handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	mux.HandleFunc("GET /api/v1/auth/me", s.me)
	mux.HandleFunc("POST /api/v1/auth/password", s.password)
	mux.HandleFunc("GET /api/v1/admin/users", s.admin(s.users))
	mux.HandleFunc("POST /api/v1/admin/users/{id}/password",
		s.admin(s.resetPassword))
	mux.HandleFunc("DELETE /api/v1/admin/users/{id}",
		s.admin(s.deleteUser))
	mux.HandleFunc("GET /api/v1/provinces", s.protect(s.provinces))
	mux.HandleFunc("GET /api/v1/provinces/{code}/cities",
		s.protect(s.cities))
	mux.HandleFunc("GET /api/v1/cities/{code}/points",
		s.protect(s.points))
	mux.HandleFunc("GET /api/v1/cities/{code}/forecast",
		s.protect(s.forecast))
	mux.HandleFunc("GET /api/v1/cities/{code}/history",
		s.protect(s.history))
	mux.HandleFunc("GET /api/v1/search", s.protect(s.search))
	mux.HandleFunc("GET /api/v1/nearest", s.protect(s.nearest))
	return s.cors(mux)
}

// cors allows the frontend origin to send its session cookie, and
// answers preflight requests.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			if s.Origin != "" {
				h.Set("Access-Control-Allow-Origin", s.Origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Add("Vary", "Origin")
			}
			if s.Origin != "" && r.Method == http.MethodOptions {
				h.Set("Access-Control-Allow-Methods",
					"GET, POST, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// window is what counts as current right now.
func (s *Server) window() store.Window {
	return store.Window{Now: s.now(), Fresh: s.MaxAge}
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) provinces(w http.ResponseWriter, r *http.Request) {
	aggs, err := s.Store.ProvinceLatest(r.Context(), s.window())
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]ProvinceItem, 0, len(aggs))
	for _, a := range aggs {
		items = append(items, ProvinceItem{
			Code: a.Region.Code, Name: a.Region.Name,
			Cities: a.Cities, ObservedAt: a.ObservedAt.UTC(),
			FetchedAt: a.FetchedAt.UTC(),
			Weather: weather(
				a.TempC, a.Humidity, a.WindMS, a.RainMM),
		})
	}
	writeJSON(w, http.StatusOK, envelope{Attribution, items})
}

func (s *Server) cities(w http.ResponseWriter, r *http.Request) {
	ls, err := s.Store.CitiesLatest(
		r.Context(), r.PathValue("code"), s.window())
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]CityItem, 0, len(ls))
	for _, l := range ls {
		items = append(items, cityItem(l))
	}
	writeJSON(w, http.StatusOK, envelope{Attribution, items})
}

func cityItem(l store.Latest) CityItem {
	return CityItem{
		Code: l.Region.Code, Name: l.Region.Name,
		Condition: l.Condition, ObservedAt: l.ObservedAt.UTC(),
		FetchedAt: l.FetchedAt.UTC(),
		Village:   l.Village, District: l.District,
		Points: l.Points,
		Weather: weather(
			l.TempC, l.Humidity, l.WindMS, l.RainMM),
	}
}

func pointItem(l store.Latest) PointItem {
	village := l.Village
	if village == "" {
		village = l.Region.Name
	}
	return PointItem{
		Code: l.Region.Code, Village: village,
		District: l.District,
		Lat:      l.Region.Lat, Lon: l.Region.Lon,
		Condition:  l.Condition,
		ObservedAt: l.ObservedAt.UTC(),
		Weather: weather(
			l.TempC, l.Humidity, l.WindMS, l.RainMM),
	}
}

// points answers with one city and the forecast points behind it.
func (s *Server) points(w http.ResponseWriter, r *http.Request) {
	city, ps, err := s.Store.CityDetail(
		r.Context(), r.PathValue("code"), s.window())
	if errors.Is(err, store.ErrNoData) {
		writeError(w, http.StatusNotFound, "tidak ada data")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	d := CityDetail{
		City: cityItem(city), Points: make([]PointItem, 0, len(ps)),
	}
	for _, p := range ps {
		d.Points = append(d.Points, pointItem(p))
	}
	writeJSON(w, http.StatusOK, envelope{Attribution, d})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("api: write response", "err", err)
	}
}

// fail logs the real error but tells the client nothing about it.
// A request the client gave up on is not an error of ours.
func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		slog.Info("api: permintaan dibatalkan browser")
		return
	}
	slog.Error("api: request failed", "err", err)
	writeJSON(w, http.StatusInternalServerError,
		map[string]string{"error": "internal error"})
}
