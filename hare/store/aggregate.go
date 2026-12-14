package store

import (
	"context"
	"time"
)

// Aggregate is the mean of the latest observation of each city in a
// province. Cities without a recent observation are left out.
type Aggregate struct {
	Region     Region
	Cities     int       // cities that contributed
	ObservedAt time.Time // newest among those cities
	TempC      *float64
	Humidity   *float64
	WindMS     *float64
	RainMM     *float64
}

// ProvinceLatest returns one Aggregate per province that has at least
// one city observed at or after since, ordered by region code.
func (s *Store) ProvinceLatest(
	ctx context.Context, since time.Time,
) ([]Aggregate, error) {
	rows, err := s.db.QueryContext(ctx, `
                WITH latest AS (
                        SELECT DISTINCT ON (o.region_id)
                                o.region_id, o.observed_at, o.temp_c,
                                o.humidity, o.wind_ms, o.rain_mm
                        FROM observations o
                        JOIN sources s ON s.id = o.source_id
                        WHERE o.observed_at >= $1
                                AND s.name = 'bmkg'
                        ORDER BY o.region_id, o.observed_at DESC
                )
                SELECT p.id, p.code, p.name, p.level, p.lat, p.lon,
                        count(*), max(l.observed_at),
                        avg(l.temp_c), avg(l.humidity),
                        avg(l.wind_ms), avg(l.rain_mm)
                FROM regions p
                JOIN regions c ON c.parent_id = p.id
                        AND c.level = 'city'
                JOIN latest l ON l.region_id = c.id
                WHERE p.level = 'province'
                GROUP BY p.id
                ORDER BY p.code`, since.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Aggregate
	for rows.Next() {
		var a Aggregate
		if err := rows.Scan(
			&a.Region.ID, &a.Region.Code, &a.Region.Name,
			&a.Region.Level, &a.Region.Lat, &a.Region.Lon,
			&a.Cities, &a.ObservedAt,
			&a.TempC, &a.Humidity, &a.WindMS, &a.RainMM,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
