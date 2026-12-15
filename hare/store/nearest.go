package store

import (
	"context"
	"math"
)

// Nearest is the forecast point closest to a spot.
type Nearest struct {
	Place    Latest
	City     Region
	Province Region
	KM       float64
}

// earthKM is the mean radius of the earth.
const earthKM = 6371.0

// distanceKM is the great-circle distance between two spots.
func distanceKM(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthKM * math.Asin(math.Sqrt(a))
}

// NearestPoint returns the place with current data that lies closest
// to the spot. A place with no coordinates cannot be chosen.
func (s *Store) NearestPoint(
	ctx context.Context, lat, lon float64, w Window,
) (Nearest, error) {
	rs, err := s.readings(ctx, w, "", "")
	if err != nil {
		return Nearest{}, err
	}
	var best Nearest
	found := false
	for _, r := range rs {
		if r.Region.Lat == nil || r.Region.Lon == nil {
			continue
		}
		km := distanceKM(lat, lon, *r.Region.Lat, *r.Region.Lon)
		if !found || km < best.KM {
			best = Nearest{r.Latest, r.city, r.province, km}
			found = true
		}
	}
	if !found {
		return Nearest{}, ErrNoData
	}
	return best, nil
}
