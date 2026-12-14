package store

import (
	"context"
	"sort"
	"time"
)

// CitiesLatest returns the newest observation, at or after since, of
// each city in the province with the given code, ordered by city code.
func (s *Store) CitiesLatest(
	ctx context.Context, province string, since time.Time,
) ([]Latest, error) {
	rows, err := s.db.QueryContext(ctx, `
                SELECT DISTINCT ON (c.id)
                        c.id, c.code, c.name, c.level, c.parent_id,
                        c.lat, c.lon, s.name, o.observed_at,
                        o.temp_c, o.humidity, o.wind_ms, o.rain_mm,
                        COALESCE(o.condition, ''),
                        COALESCE(o.village, ''),
                        COALESCE(o.district, '')
                FROM observations o
                JOIN regions c ON c.id = o.region_id
                JOIN regions p ON p.id = c.parent_id
                JOIN sources s ON s.id = o.source_id
                WHERE p.code = $1 AND p.level = 'province'
                        AND c.level = 'city' AND o.observed_at >= $2
                        AND s.name = 'bmkg'
                ORDER BY c.id, o.observed_at DESC`,
		province, since.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Latest
	for rows.Next() {
		var l Latest
		if err := rows.Scan(
			&l.Region.ID, &l.Region.Code, &l.Region.Name,
			&l.Region.Level, &l.Region.ParentID,
			&l.Region.Lat, &l.Region.Lon,
			&l.Source, &l.ObservedAt,
			&l.TempC, &l.Humidity, &l.WindMS, &l.RainMM,
			&l.Condition, &l.Village, &l.District,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Region.Code < out[j].Region.Code
	})
	return out, nil
}
