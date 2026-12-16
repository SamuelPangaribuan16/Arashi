package store

import (
	"context"
	"time"
)

// Aggregate is the mean of the latest weather of each city in a
// province. Cities without a recent observation are left out.
type Aggregate struct {
	Region     Region
	Cities     int       // cities that contributed
	ObservedAt time.Time // newest among those cities
	FetchedAt  time.Time // oldest crawl among those cities
	TempC      *float64
	Humidity   *float64
	WindMS     *float64
	RainMM     *float64
}

func average(prov Region, cs []cityAgg) Aggregate {
	a := Aggregate{Region: prov, Cities: len(cs)}
	var t, h, w, r []*float64
	for _, c := range cs {
		t = append(t, c.TempC)
		h = append(h, c.Humidity)
		w = append(w, c.WindMS)
		r = append(r, c.RainMM)
		if c.ObservedAt.After(a.ObservedAt) {
			a.ObservedAt = c.ObservedAt
		}
		a.FetchedAt = older(a.FetchedAt, c.FetchedAt)
	}
	a.TempC, a.Humidity = mean(t), mean(h)
	a.WindMS, a.RainMM = mean(w), mean(r)
	return a
}

// ProvinceLatest returns one Aggregate per province that has at least
// one current city, ordered by region code. A
// province is the plain average of its cities, which are in turn the
// average of their points.
func (s *Store) ProvinceLatest(
	ctx context.Context, w Window,
) ([]Aggregate, error) {
	rs, err := s.readings(ctx, w, "", "")
	if err != nil {
		return nil, err
	}
	groups := map[string][]cityAgg{}
	provs := map[string]Region{}
	for _, c := range byCity(rs) {
		code := c.province.Code
		groups[code] = append(groups[code], c)
		provs[code] = c.province
	}
	out := make([]Aggregate, 0, len(groups))
	for _, code := range sortedKeys(provs) {
		out = append(out, average(provs[code], groups[code]))
	}
	return out, nil
}
