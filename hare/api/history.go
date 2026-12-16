package api

import (
	"net/http"
	"time"

	"go.bfi.io/bfitech/hare/store"
)

// HistoryAttribution must be shown with NASA data.
const HistoryAttribution = "Data riwayat: NASA POWER"

// historyYears is how far back the history reaches.
const historyYears = 3

// MonthItem is one month of a city's past weather.
type MonthItem struct {
	Month    string `json:"month"`
	Days     int    `json:"days"`
	RainDays int    `json:"rain_days"` // days behind rain_mm
	Weather
}

func monthItem(m store.Month) MonthItem {
	return MonthItem{
		m.Month, m.Days, m.RainDays,
		weather(m.TempC, m.Humidity, m.WindMS, m.RainMM),
	}
}

// history answers with the past months of one city.
func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	now := s.now().UTC()
	since := time.Date(now.Year()-historyYears, now.Month(), 1,
		0, 0, 0, 0, time.UTC)
	ms, err := s.Store.History(r.Context(), r.PathValue("code"), since)
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]MonthItem, 0, len(ms))
	for _, m := range ms {
		out = append(out, monthItem(m))
	}
	writeJSON(w, http.StatusOK, envelope{HistoryAttribution, out})
}
