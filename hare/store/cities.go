package store

import "context"

// CitiesLatest returns the weather of each city in the province with
// the given code, ordered by city code. A city with points is the
// average of them.
func (s *Store) CitiesLatest(
	ctx context.Context, province string, w Window,
) ([]Latest, error) {
	rs, err := s.readings(ctx, w, province, "")
	if err != nil {
		return nil, err
	}
	var out []Latest
	for _, c := range byCity(rs) {
		out = append(out, c.Latest)
	}
	return out, nil
}
