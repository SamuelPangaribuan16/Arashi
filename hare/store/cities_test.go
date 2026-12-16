package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCitiesLatest tests listing cities of one province.
func TestCitiesLatest(t *testing.T) {
	s, ctx := newTestStore(t)

	mk := func(code, level string, parent *int) int {
		id, err := s.UpsertRegion(ctx, Region{
			Code: code, Name: code, Level: level,
			ParentID: parent})
		require.NoError(t, err)
		return id
	}
	jkt := mk("31", LevelProvince, nil)
	jbr := mk("32", LevelProvince, nil)
	barat := mk("31.73", LevelCity, &jkt)
	pusat := mk("31.71", LevelCity, &jkt)
	bandung := mk("32.73", LevelCity, &jbr)

	t0 := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	fetched := time.Now() // one crawl
	for _, o := range []struct {
		id   int
		at   time.Time
		temp float64
	}{
		{barat, t0, 31},
		{pusat, t0, 30},
		{pusat, t0.Add(-time.Hour), 10},
		{bandung, t0, 23},
	} {
		require.NoError(t, s.SaveObservation(ctx, Observation{
			RegionID: o.id, Source: "bmkg", ObservedAt: o.at,
			TempC: ptr(o.temp), FetchedAt: fetched}))
	}

	got, err := s.CitiesLatest(ctx, "31", Window{t0, 6 * time.Hour})
	require.NoError(t, err)
	require.Len(t, got, 2)
	// ordered by code; newest reading wins
	assert.Equal(t, "31.71", got[0].Region.Code)
	assert.InDelta(t, 30, *got[0].TempC, 0.01)
	assert.Equal(t, "31.73", got[1].Region.Code)

	none, err := s.CitiesLatest(ctx, "99", Window{t0, 6 * time.Hour})
	require.NoError(t, err)
	assert.Empty(t, none)
}

// TestCityPoints tests that a city is the average of its points.
func TestCityPoints(t *testing.T) {
	s, ctx := newTestStore(t)
	mk := func(code, level string, parent *int) int {
		id, err := s.UpsertRegion(ctx, Region{
			Code: code, Name: code, Level: level,
			ParentID: parent, Lat: ptr(1), Lon: ptr(2)})
		require.NoError(t, err)
		return id
	}
	prov := mk("12", LevelProvince, nil)
	toba := mk("12.12", LevelCity, &prov)
	solo := mk("12.13", LevelCity, &prov)
	t0 := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	save := func(id int, temp float64, cond string) {
		require.NoError(t, s.SaveObservation(ctx, Observation{
			RegionID: id, Source: "bmkg", ObservedAt: t0,
			TempC: ptr(temp), Condition: cond,
			Village: "v" + cond}))
	}
	// an old reading on the city itself must not count
	save(toba, 99, "Cerah")
	for i, o := range []struct {
		temp float64
		cond string
	}{{24, "Berawan"}, {28, "Hujan Lebat"}, {26, "Petir"}} {
		id := mk("12.12.0"+string(rune('1'+i))+".2001",
			LevelPoint, &toba)
		save(id, o.temp, o.cond)
	}
	save(solo, 30, "Cerah") // a city without points counts itself

	since := Window{t0, 6 * time.Hour}
	got, err := s.CitiesLatest(ctx, "12", since)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, 3, got[0].Points)
	assert.InDelta(t, 26, *got[0].TempC, 0.01)
	assert.Equal(t, "Hujan Lebat", got[0].Condition, "worst wins")
	assert.Empty(t, got[0].Village)
	assert.Equal(t, 1, got[1].Points)
	assert.Equal(t, "vCerah", got[1].Village)

	provs, err := s.ProvinceLatest(ctx, since)
	require.NoError(t, err)
	require.Len(t, provs, 1)
	assert.Equal(t, 2, provs[0].Cities)
	// mean of the city means: (26 + 30) / 2
	assert.InDelta(t, 28, *provs[0].TempC, 0.01)

	city, pts, err := s.CityDetail(ctx, "12.12", since)
	require.NoError(t, err)
	assert.Equal(t, 3, city.Points)
	require.Len(t, pts, 3)
	assert.Equal(t, "12.12.01.2001", pts[0].Region.Code)
	assert.Equal(t, "vBerawan", pts[0].Village)
	require.NotNil(t, pts[0].Region.Lat)

	_, _, err = s.CityDetail(ctx, "12.99", since)
	assert.ErrorIs(t, err, ErrNoData)
	_, _, err = s.CityDetail(
		ctx, "12.12", Window{t0.Add(24 * time.Hour), 48 * time.Hour})
	assert.ErrorIs(t, err, ErrNoData)
}

// TestWorse tests the order of weather conditions.
func TestWorse(t *testing.T) {
	assert.Equal(t, "Hujan Lebat", worse("Petir", "Hujan Lebat"))
	assert.Equal(t, "Hujan Lebat", worse("Hujan Lebat", "Petir"))
	assert.Equal(t, "Hujan Petir", worse("Hujan Lebat", "Hujan Petir"))
	assert.Equal(t, "Cerah", worse("", "Cerah"))
	assert.Equal(t, "Cerah", worse("Cerah", ""))
	// unknown sits in the middle
	assert.Equal(t, "Aneh", worse("Berawan", "Aneh"))
	assert.Equal(t, "Aneh", worse("Aneh", "Cerah"))
}

// TestCurrentSlot tests that the slot nearest to now stands for the
// present, and that stale data does not.
func TestCurrentSlot(t *testing.T) {
	s, ctx := newTestStore(t)
	prov, err := s.UpsertRegion(ctx, Region{
		Code: "12", Name: "Sumut", Level: LevelProvince})
	require.NoError(t, err)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity,
		ParentID: &prov})
	require.NoError(t, err)

	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	var obs []Observation
	for i := 0; i < 8; i++ { // a day of 3-hourly slots
		obs = append(obs, Observation{
			RegionID: city, Source: "bmkg", Condition: "Cerah",
			ObservedAt: t0.Add(time.Duration(i) * 3 * time.Hour),
			TempC:      ptr(float64(20 + i)), FetchedAt: t0})
	}
	require.NoError(t, s.SaveObservations(ctx, obs))

	// 10:00 is nearest to the 09:00 slot, not to the last one
	w := Window{t0.Add(time.Hour), 6 * time.Hour}
	got, err := s.CitiesLatest(ctx, "12", w)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.InDelta(t, 20, *got[0].TempC, 0.01)
	assert.True(t, got[0].ObservedAt.Equal(t0))

	// 11:00 is nearer to 12:00
	w.Now = t0.Add(2 * time.Hour)
	got, err = s.CitiesLatest(ctx, "12", w)
	require.NoError(t, err)
	assert.InDelta(t, 21, *got[0].TempC, 0.01)

	// fetched too long ago: the forecast no longer counts
	w.Now = t0.Add(7 * time.Hour)
	none, err := s.CitiesLatest(ctx, "12", w)
	require.NoError(t, err)
	assert.Empty(t, none)

	// past the last slot by more than the reach
	w = Window{t0.Add(30 * time.Hour), 48 * time.Hour}
	none, err = s.CitiesLatest(ctx, "12", w)
	require.NoError(t, err)
	assert.Empty(t, none)
}

// TestForecast tests slots with points, and the daily summary.
func TestForecast(t *testing.T) {
	s, ctx := newTestStore(t)
	prov, err := s.UpsertRegion(ctx, Region{
		Code: "12", Name: "Sumut", Level: LevelProvince})
	require.NoError(t, err)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity,
		ParentID: &prov})
	require.NoError(t, err)
	var pts []int
	for _, c := range []string{"12.12.01.2001", "12.12.02.2001"} {
		id, err := s.UpsertRegion(ctx, Region{
			Code: c, Name: c, Level: LevelPoint, ParentID: &city})
		require.NoError(t, err)
		pts = append(pts, id)
	}

	// 15:00 UTC is 22:00 WIB; the day turns over at 17:00 UTC
	t0 := time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC)
	var obs []Observation
	for i := 0; i < 4; i++ {
		at := t0.Add(time.Duration(i) * 3 * time.Hour)
		for j, id := range pts {
			obs = append(obs, Observation{
				RegionID: id, Source: "bmkg", ObservedAt: at,
				TempC:     ptr(float64(20 + 2*i + 2*j)),
				RainMM:    ptr(1),
				Condition: []string{"Berawan", "Hujan Lebat"}[j],
				FetchedAt: t0})
		}
	}
	// the city's own old reading is not a slot of its points
	obs = append(obs, Observation{
		RegionID: city, Source: "bmkg", ObservedAt: t0,
		TempC: ptr(99), FetchedAt: t0})
	require.NoError(t, s.SaveObservations(ctx, obs))

	w := Window{t0, 6 * time.Hour}
	slots, err := s.Forecast(ctx, "12.12", w, 72*time.Hour)
	require.NoError(t, err)
	require.Len(t, slots, 4)
	assert.InDelta(t, 21, *slots[0].TempC, 0.01)
	assert.InDelta(t, 1, *slots[0].RainMM, 0.01) // mean of points
	assert.Equal(t, "Hujan Lebat", slots[0].Condition)
	require.Len(t, slots[0].Points, 2)
	assert.Equal(t, "12.12.01.2001", slots[0].Points[0].Code)

	days := Days(slots)
	require.Len(t, days, 2)
	assert.Equal(t, "2026-12-15", days[0].Date)
	assert.Equal(t, 1, days[0].Slots)
	assert.Equal(t, "2026-12-16", days[1].Date)
	assert.Equal(t, 3, days[1].Slots)
	assert.InDelta(t, 23, *days[1].TempMin, 0.01)
	assert.InDelta(t, 27, *days[1].TempMax, 0.01)
	assert.InDelta(t, 3, *days[1].RainMM, 0.01)

	// only slots from now on
	w.Now = t0.Add(3 * time.Hour)
	slots, err = s.Forecast(ctx, "12.12", w, 72*time.Hour)
	require.NoError(t, err)
	assert.Len(t, slots, 3)

	// a shorter reach, and unknown cities
	slots, err = s.Forecast(ctx, "12.12", w, 3*time.Hour)
	require.NoError(t, err)
	assert.Len(t, slots, 2)
	slots, err = s.Forecast(ctx, "99.99", w, 72*time.Hour)
	require.NoError(t, err)
	assert.Empty(t, slots)
}

// TestNearestPoint tests the closest place with current data.
func TestNearestPoint(t *testing.T) {
	s, ctx := newTestStore(t)
	prov, err := s.UpsertRegion(ctx, Region{
		Code: "12", Name: "Sumut", Level: LevelProvince})
	require.NoError(t, err)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity,
		ParentID: &prov})
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	var obs []Observation
	for _, p := range []struct {
		code     string
		lat, lon float64
	}{
		{"12.12.01.2001", 2.33, 99.10},
		{"12.12.02.2001", 2.60, 99.40},
	} {
		id, err := s.UpsertRegion(ctx, Region{
			Code: p.code, Name: p.code, Level: LevelPoint,
			ParentID: &city, Lat: ptr(p.lat), Lon: ptr(p.lon)})
		require.NoError(t, err)
		obs = append(obs, Observation{
			RegionID: id, Source: "bmkg", ObservedAt: t0,
			TempC: ptr(25), FetchedAt: t0})
	}
	require.NoError(t, s.SaveObservations(ctx, obs))

	w := Window{t0, 6 * time.Hour}
	n, err := s.NearestPoint(ctx, 2.58, 99.38, w)
	require.NoError(t, err)
	assert.Equal(t, "12.12.02.2001", n.Place.Region.Code)
	assert.Equal(t, "12.12", n.City.Code)
	assert.Equal(t, "12", n.Province.Code)
	assert.Less(t, n.KM, 5.0)

	n, err = s.NearestPoint(ctx, 2.0, 99.0, w)
	require.NoError(t, err)
	assert.Equal(t, "12.12.01.2001", n.Place.Region.Code)

	// without current data there is nothing to point at
	w.Now = t0.Add(48 * time.Hour)
	_, err = s.NearestPoint(ctx, 2.0, 99.0, w)
	assert.ErrorIs(t, err, ErrNoData)
}

// TestDistanceKM tests the great-circle distance.
func TestDistanceKM(t *testing.T) {
	// one degree of latitude is about 111 km
	assert.InDelta(t, 111.2, distanceKM(0, 100, 1, 100), 0.5)
	assert.InDelta(t, 0, distanceKM(2, 99, 2, 99), 1e-9)
	// Jakarta to Surabaya is roughly 660 km
	assert.InDelta(t, 660, distanceKM(-6.2, 106.8, -7.25, 112.75), 15)
}

// TestOldDataStillShown tests that data from an earlier crawl is
// served until it is too old, and says when it was fetched.
func TestOldDataStillShown(t *testing.T) {
	s, ctx := newTestStore(t)
	prov, err := s.UpsertRegion(ctx, Region{
		Code: "12", Name: "Sumut", Level: LevelProvince})
	require.NoError(t, err)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity,
		ParentID: &prov})
	require.NoError(t, err)

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	ages := map[string]time.Duration{
		"12.12.01.2001": 30 * time.Hour,
		"12.12.02.2001": 2 * time.Hour,
	}
	for code, age := range ages {
		id, err := s.UpsertRegion(ctx, Region{
			Code: code, Name: code, Level: LevelPoint,
			ParentID: &city})
		require.NoError(t, err)
		require.NoError(t, s.SaveObservation(ctx, Observation{
			RegionID: id, Source: "bmkg", Condition: "Cerah",
			ObservedAt: now, TempC: ptr(25),
			FetchedAt: now.Add(-age)}))
	}

	// both crawls are inside the window: the older one is reported
	got, err := s.CitiesLatest(ctx, "12", Window{now, 48 * time.Hour})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 2, got[0].Points)
	assert.True(t, got[0].FetchedAt.Equal(now.Add(-30*time.Hour)))

	// the province reports the oldest crawl too
	provs, err := s.ProvinceLatest(ctx, Window{now, 48 * time.Hour})
	require.NoError(t, err)
	require.Len(t, provs, 1)
	assert.True(t, provs[0].FetchedAt.Equal(now.Add(-30*time.Hour)))

	// a shorter window drops the old point
	got, err = s.CitiesLatest(ctx, "12", Window{now, 12 * time.Hour})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 1, got[0].Points)
	assert.True(t, got[0].FetchedAt.Equal(now.Add(-2*time.Hour)))

	// nothing is left once every crawl is too old
	none, err := s.CitiesLatest(ctx, "12", Window{now, time.Hour})
	require.NoError(t, err)
	assert.Empty(t, none)
}

// TestShiftedSlots tests that a later crawl with other slot hours
// replaces the earlier forecast, without touching what came before it.
func TestShiftedSlots(t *testing.T) {
	s, ctx := newTestStore(t)
	prov, err := s.UpsertRegion(ctx, Region{
		Code: "12", Name: "Sumut", Level: LevelProvince})
	require.NoError(t, err)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity,
		ParentID: &prov})
	require.NoError(t, err)

	t0 := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	save := func(fetched time.Time, temp float64, hours ...int) {
		var obs []Observation
		for _, h := range hours {
			obs = append(obs, Observation{
				RegionID: city, Source: "bmkg",
				ObservedAt: t0.Add(time.Duration(h) * time.Hour),
				TempC:      ptr(temp), FetchedAt: fetched})
		}
		require.NoError(t, s.SaveObservations(ctx, obs))
	}
	save(t0.Add(-15*time.Hour), 20, 1, 4, 7, 10)
	save(t0.Add(3*time.Hour), 30, 3, 6, 9)

	// 07:20 is nearest to the old 07:00 slot
	w := Window{t0.Add(7*time.Hour + 20*time.Minute), 48 * time.Hour}
	got, err := s.CitiesLatest(ctx, "12", w)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.InDelta(t, 30, *got[0].TempC, 0.01)

	w.Now = t0.Add(2 * time.Hour)
	slots, err := s.Forecast(ctx, "12.12", w, 24*time.Hour)
	require.NoError(t, err)
	var hours []int
	for _, x := range slots {
		hours = append(hours, x.At.Hour())
	}
	// 01:00 came before the later crawl began, so it stays
	assert.Equal(t, []int{1, 3, 6, 9}, hours)
}
