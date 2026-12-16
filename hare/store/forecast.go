package store

import (
	"context"
	"sort"
	"time"
)

// wib is Jakarta time, which BMKG days are counted in.
var wib = time.FixedZone("WIB", 7*60*60)

// SlotPoint is what one forecast point says about a slot.
type SlotPoint struct {
	Code      string
	TempC     *float64
	RainMM    *float64
	Condition string
}

// Slot is one forecast time of a city: the average over its points,
// and the points themselves.
type Slot struct {
	At        time.Time
	TempC     *float64
	Humidity  *float64
	WindMS    *float64
	RainMM    *float64
	Condition string // the harshest of the points
	Points    []SlotPoint
}

// Day summarises the slots of one day in WIB.
type Day struct {
	Date      string // 2026-12-15
	TempMin   *float64
	TempMax   *float64
	RainMM    *float64 // total over the day's slots
	Condition string   // the harshest slot
	Slots     int
}

// forecastSQL lists the slots of one city: of its points, or of the
// city itself when it has none.
const forecastSQL = `
	SELECT r.code, o.observed_at, o.temp_c, o.humidity, o.wind_ms,
		o.rain_mm, COALESCE(o.condition, '')
	FROM observations o
	JOIN sources s ON s.id = o.source_id
	JOIN regions r ON r.id = o.region_id
	JOIN regions c ON c.id = CASE WHEN r.level = 'point'
		THEN r.parent_id ELSE r.id END
	WHERE s.name = 'bmkg' AND c.level = 'city' AND c.code = $1
		AND o.fetched_at >= $2
		AND o.observed_at BETWEEN $3 AND $4
		AND ` + notSuperseded + `
		AND (r.level = 'point' OR NOT EXISTS (
			SELECT 1 FROM regions x
			WHERE x.parent_id = r.id AND x.level = 'point'))
	ORDER BY o.observed_at, r.code`

type slotRow struct {
	at       time.Time
	code     string
	temp     *float64
	humidity *float64
	wind     *float64
	rain     *float64
	cond     string
}

// Forecast returns the slots of a city from the one now in effect to
// ahead of now, oldest first. It is empty when there is no recent
// data.
func (s *Store) Forecast(
	ctx context.Context, city string, w Window, ahead time.Duration,
) ([]Slot, error) {
	now := w.Now.UTC()
	rows, err := s.db.QueryContext(ctx, forecastSQL, city,
		now.Add(-w.Fresh), now.Add(-slotReach/2), now.Add(ahead))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rs []slotRow
	for rows.Next() {
		var r slotRow
		err := rows.Scan(&r.code, &r.at, &r.temp, &r.humidity,
			&r.wind, &r.rain, &r.cond)
		if err != nil {
			return nil, err
		}
		rs = append(rs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return slotsOf(rs), nil
}

// slotsOf groups rows, ordered by time, into slots.
func slotsOf(rs []slotRow) []Slot {
	var out []Slot
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && rs[j].at.Equal(rs[i].at) {
			j++
		}
		out = append(out, slotOf(rs[i:j]))
		i = j
	}
	return out
}

func slotOf(rs []slotRow) Slot {
	s := Slot{At: rs[0].at.UTC()}
	var t, h, w, r []*float64
	for _, x := range rs {
		t = append(t, x.temp)
		h = append(h, x.humidity)
		w = append(w, x.wind)
		r = append(r, x.rain)
		s.Condition = worse(s.Condition, x.cond)
		s.Points = append(s.Points, SlotPoint{
			x.code, x.temp, x.rain, x.cond})
	}
	s.TempC, s.Humidity = mean(t), mean(h)
	s.WindMS, s.RainMM = mean(w), mean(r)
	return s
}

// Days summarises slots per WIB day, in date order.
func Days(slots []Slot) []Day {
	byDate := map[string]*Day{}
	var dates []string
	for _, s := range slots {
		date := s.At.In(wib).Format("2006-01-02")
		d, ok := byDate[date]
		if !ok {
			d = &Day{Date: date}
			byDate[date] = d
			dates = append(dates, date)
		}
		d.add(s)
	}
	sort.Strings(dates)
	out := make([]Day, 0, len(dates))
	for _, date := range dates {
		out = append(out, *byDate[date])
	}
	return out
}

func (d *Day) add(s Slot) {
	d.Slots++
	d.Condition = worse(d.Condition, s.Condition)
	if s.TempC != nil {
		if d.TempMin == nil || *s.TempC < *d.TempMin {
			v := *s.TempC
			d.TempMin = &v
		}
		if d.TempMax == nil || *s.TempC > *d.TempMax {
			v := *s.TempC
			d.TempMax = &v
		}
	}
	if s.RainMM != nil {
		sum := *s.RainMM
		if d.RainMM != nil {
			sum += *d.RainMM
		}
		d.RainMM = &sum
	}
}
