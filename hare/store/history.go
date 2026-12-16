package store

import (
	"context"
	"time"
)

// Month summarises the NASA days of one city in one UTC month.
type Month struct {
	Month    string // 2026-12
	TempC    *float64
	Humidity *float64
	WindMS   *float64
	RainMM   *float64 // total over the days that have rain
	Days     int
	RainDays int
}

const historySQL = `
	SELECT to_char(o.observed_at AT TIME ZONE 'UTC', 'YYYY-MM') AS m,
		avg(o.temp_c), avg(o.humidity), avg(o.wind_ms),
		sum(o.rain_mm), count(*), count(o.rain_mm)
	FROM observations o
	JOIN sources s ON s.id = o.source_id
	JOIN regions r ON r.id = o.region_id
	WHERE s.name = 'nasa' AND r.code = $1 AND o.observed_at >= $2
	GROUP BY m
	ORDER BY m`

// History returns the months of a city from since, oldest first.
func (s *Store) History(
	ctx context.Context, city string, since time.Time,
) ([]Month, error) {
	rows, err := s.db.QueryContext(ctx, historySQL, city, since.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Month
	for rows.Next() {
		var m Month
		if err := rows.Scan(&m.Month, &m.TempC, &m.Humidity,
			&m.WindMS, &m.RainMM, &m.Days, &m.RainDays); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
