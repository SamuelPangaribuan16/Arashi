package api

import (
	"net/http"
	"time"

	"go.bfi.io/bfitech/hare/store"
)

// forecastDays is how far ahead BMKG forecasts: about three days.
const forecastDays = 3

// SlotPointItem is one point's say about a slot.
type SlotPointItem struct {
	Code      string   `json:"code"`
	TempC     *float64 `json:"temp_c"`
	RainMM    *float64 `json:"rain_mm"`
	Condition string   `json:"condition"`
}

// SlotItem is one forecast time of a city.
type SlotItem struct {
	Time      time.Time       `json:"time"`
	Condition string          `json:"condition"`
	Points    []SlotPointItem `json:"points"`
	Weather
}

// DayItem summarises one day, counted in WIB.
type DayItem struct {
	Date      string   `json:"date"`
	TempMin   *float64 `json:"temp_min"`
	TempMax   *float64 `json:"temp_max"`
	RainMM    *float64 `json:"rain_mm"`
	Condition string   `json:"condition"`
	Slots     int      `json:"slots"`
}

// Forecast is a city's coming days.
type Forecast struct {
	Slots []SlotItem `json:"slots"`
	Days  []DayItem  `json:"days"`
}

func slotItem(s store.Slot) SlotItem {
	it := SlotItem{
		Time: s.At.UTC(), Condition: s.Condition,
		Points: make([]SlotPointItem, 0, len(s.Points)),
		Weather: weather(
			s.TempC, s.Humidity, s.WindMS, s.RainMM),
	}
	for _, p := range s.Points {
		it.Points = append(it.Points, SlotPointItem{
			p.Code, round1(p.TempC), round1(p.RainMM), p.Condition})
	}
	return it
}

func dayItem(d store.Day) DayItem {
	return DayItem{
		d.Date, round1(d.TempMin), round1(d.TempMax),
		round1(d.RainMM), d.Condition, d.Slots,
	}
}

// forecast answers with the coming days of one city.
func (s *Server) forecast(w http.ResponseWriter, r *http.Request) {
	slots, err := s.Store.Forecast(r.Context(), r.PathValue("code"),
		s.window(), forecastDays*24*time.Hour)
	if err != nil {
		fail(w, err)
		return
	}
	if len(slots) == 0 {
		writeError(w, http.StatusNotFound, "tidak ada data")
		return
	}
	f := Forecast{Slots: make([]SlotItem, 0, len(slots))}
	for _, sl := range slots {
		f.Slots = append(f.Slots, slotItem(sl))
	}
	for _, d := range store.Days(slots) {
		f.Days = append(f.Days, dayItem(d))
	}
	writeJSON(w, http.StatusOK, envelope{Attribution, f})
}
