package store

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"
)

// ErrNoData means a city has no recent reading.
var ErrNoData = errors.New("store: no recent data")

// Worst to best is the order of conditionRank. A condition that is
// not listed counts as unknownRank.
var conditionRank = map[string]int{
	"Cerah": 1, "Cerah Berawan": 2, "Berawan": 3,
	"Udara Kabur": 4, "Kabut/Asap": 5, "Hujan Ringan": 6,
	"Hujan Sedang": 7, "Petir": 8, "Hujan Lebat": 9,
	"Hujan Petir": 10,
}

const unknownRank = 5

func rankOf(c string) int {
	if r, ok := conditionRank[c]; ok {
		return r
	}
	return unknownRank
}

// worse returns the harsher of two conditions; an empty one loses.
func worse(a, b string) string {
	if a == "" || (b != "" && rankOf(b) > rankOf(a)) {
		return b
	}
	return a
}

// older returns the earlier of two times; a zero one loses.
func older(a, b time.Time) time.Time {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

// mean averages the values that are known; nil when none is.
func mean(vals []*float64) *float64 {
	var sum float64
	n := 0
	for _, v := range vals {
		if v != nil {
			sum += *v
			n++
		}
	}
	if n == 0 {
		return nil
	}
	m := sum / float64(n)
	return &m
}

// Window says which readings count as current: the slot nearest to
// Now, if it is within slotReach, from data fetched in the last
// Fresh.
type Window struct {
	Now   time.Time
	Fresh time.Duration
}

// slotReach is how far from now a forecast slot may lie and still
// stand for the present. BMKG slots are three hours apart.
const slotReach = 3 * time.Hour

// reading is the current BMKG slot of one place that reports
// weather: a point, or a city that has no points of its own. The
// embedded Latest describes that place.
type reading struct {
	province Region
	city     Region
	Latest
}

// notSuperseded drops a slot o that a later crawl of the same place
// has moved past. BMKG may shift its slot hours between forecasts, so
// old rows are not all overwritten.
const notSuperseded = `NOT EXISTS (
	SELECT 1 FROM observations n
	WHERE n.region_id = o.region_id AND n.source_id = o.source_id
		AND n.fetched_at > o.fetched_at
		AND n.observed_at <= o.observed_at)`

const readingSQL = `
	WITH latest AS (
		SELECT DISTINCT ON (o.region_id)
			o.region_id, o.observed_at, o.fetched_at, o.temp_c,
			o.humidity,
			o.wind_ms, o.rain_mm, COALESCE(o.condition, '') AS cond,
			COALESCE(o.village, '') AS village,
			COALESCE(o.district, '') AS district
		FROM observations o
		JOIN sources s ON s.id = o.source_id
		WHERE s.name = 'bmkg' AND o.fetched_at >= $1
			AND o.observed_at BETWEEN $2 AND $3
			AND ` + notSuperseded + `
		ORDER BY o.region_id,
			abs(extract(epoch FROM o.observed_at - $4::timestamptz)),
			o.observed_at
	)
	SELECT p.id, p.code, p.name, p.level, p.lat, p.lon,
		c.id, c.code, c.name, c.level, c.parent_id, c.lat, c.lon,
		r.id, r.code, r.name, r.level, r.parent_id, r.lat, r.lon,
		l.observed_at, l.fetched_at, l.temp_c, l.humidity,
		l.wind_ms, l.rain_mm, l.cond, l.village, l.district
	FROM latest l
	JOIN regions r ON r.id = l.region_id
	JOIN regions c ON c.id = CASE WHEN r.level = 'point'
		THEN r.parent_id ELSE r.id END
	JOIN regions p ON p.id = c.parent_id
	WHERE c.level = 'city'
		AND ($5 = '' OR p.code = $5)
		AND ($6 = '' OR c.code = $6)
		AND (r.level = 'point' OR NOT EXISTS (
			SELECT 1 FROM regions x
			WHERE x.parent_id = r.id AND x.level = 'point'))`

func scanReading(rows *sql.Rows) (r reading, err error) {
	p, c, x := &r.province, &r.city, &r.Region
	err = rows.Scan(
		&p.ID, &p.Code, &p.Name, &p.Level, &p.Lat, &p.Lon,
		&c.ID, &c.Code, &c.Name, &c.Level, &c.ParentID,
		&c.Lat, &c.Lon,
		&x.ID, &x.Code, &x.Name, &x.Level, &x.ParentID,
		&x.Lat, &x.Lon,
		&r.ObservedAt, &r.FetchedAt, &r.TempC, &r.Humidity,
		&r.WindMS, &r.RainMM,
		&r.Condition, &r.Village, &r.District)
	r.Source = "bmkg"
	return r, err
}

// readings returns the current reading of every place, optionally
// of one province or one city (by code).
func (s *Store) readings(
	ctx context.Context, w Window, province, city string,
) ([]reading, error) {
	now := w.Now.UTC()
	rows, err := s.db.QueryContext(
		ctx, readingSQL, now.Add(-w.Fresh),
		now.Add(-slotReach), now.Add(slotReach), now,
		province, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []reading
	for rows.Next() {
		r, err := scanReading(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// cityAgg is the weather of one city, averaged over its places.
type cityAgg struct {
	province Region
	Latest
}

// merge averages the readings of one city: the mean of each number,
// and the harshest condition.
func merge(rs []reading) cityAgg {
	a := cityAgg{province: rs[0].province}
	a.Region = rs[0].city
	a.Source = "bmkg"
	a.Points = len(rs)
	var t, h, w, r []*float64
	for _, x := range rs {
		t = append(t, x.TempC)
		h = append(h, x.Humidity)
		w = append(w, x.WindMS)
		r = append(r, x.RainMM)
		if x.ObservedAt.After(a.ObservedAt) {
			a.ObservedAt = x.ObservedAt
		}
		a.FetchedAt = older(a.FetchedAt, x.FetchedAt)
		a.Condition = worse(a.Condition, x.Condition)
	}
	a.TempC, a.Humidity = mean(t), mean(h)
	a.WindMS, a.RainMM = mean(w), mean(r)
	if len(rs) == 1 {
		a.Village, a.District = rs[0].Village, rs[0].District
	}
	return a
}

// byCity groups readings per city, ordered by city code.
func byCity(rs []reading) []cityAgg {
	groups := map[string][]reading{}
	for _, r := range rs {
		groups[r.city.Code] = append(groups[r.city.Code], r)
	}
	codes := make([]string, 0, len(groups))
	for c := range groups {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	out := make([]cityAgg, 0, len(codes))
	for _, c := range codes {
		out = append(out, merge(groups[c]))
	}
	return out
}

// CityDetail returns one city, averaged over its points, and the
// points themselves. A city without points has none listed.
func (s *Store) CityDetail(
	ctx context.Context, code string, w Window,
) (Latest, []Latest, error) {
	rs, err := s.readings(ctx, w, "", code)
	if err != nil {
		return Latest{}, nil, err
	}
	if len(rs) == 0 {
		return Latest{}, nil, ErrNoData
	}
	var points []Latest
	for _, r := range rs {
		if r.Region.Level == LevelPoint {
			points = append(points, r.Latest)
		}
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i].Region.Code < points[j].Region.Code
	})
	return merge(rs).Latest, points, nil
}

func sortedKeys(m map[string]Region) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
