package crawler

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

const seedCSV = `code,name,level,parent,adm4
31,DKI Jakarta,province,,
31.71,Jakarta Pusat,city,31,31.71.01.1001
31.73,Jakarta Barat,city,31,31.73.01.1001
`

const respJSON = `{"lokasi":{"adm4":"31.71.01.1001","desa":"Gambir",
 "kecamatan":"Gambir","lat":-6.17,"lon":106.81},
"data":[{"cuaca":[[
{"utc_datetime":"2026-12-10 06:00:00","t":30,"hu":70,
 "ws":36,"tp":0.5,"weather_desc":"Hujan"},
{"utc_datetime":"2026-12-10 09:00:00","t":28,"hu":80,
 "ws":18,"tp":0,"weather_desc":"Berawan"}
]]}]}`

type fakeRegions struct {
	got []store.Region
}

func (f *fakeRegions) UpsertRegion(
	_ context.Context, r store.Region,
) (int, error) {
	f.got = append(f.got, r)
	return len(f.got), nil
}

type fakeSource map[string]string

func (f fakeSource) Fetch(
	_ context.Context, adm4 string,
) (*source.BMKGResponse, error) {
	body, ok := f[adm4]
	if !ok {
		return nil, source.ErrNotFound
	}
	return source.ParseBMKG(strings.NewReader(body))
}

type fakeSaver struct {
	got []store.Observation
	loc map[int][2]float64
}

func (f *fakeSaver) SetLocation(
	_ context.Context, id int, lat, lon float64,
) error {
	if f.loc == nil {
		f.loc = make(map[int][2]float64)
	}
	f.loc[id] = [2]float64{lat, lon}
	return nil
}

func (f *fakeSaver) SaveObservation(
	_ context.Context, o store.Observation,
) error {
	f.got = append(f.got, o)
	return nil
}

func (f *fakeSaver) SaveObservations(
	_ context.Context, obs []store.Observation,
) error {
	f.got = append(f.got, obs...)
	return nil
}

// TestSeed tests CSV loading and parent linking.
func TestSeed(t *testing.T) {
	rows, err := LoadSeed(strings.NewReader(seedCSV))
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t, "31.71.01.1001", rows[1].ADM4)

	f := &fakeRegions{}
	cities, err := Seed(context.Background(), f, rows)
	require.NoError(t, err)
	require.Len(t, cities, 2)

	// province is stored first (ID 1); cities point to it
	assert.Equal(t, store.LevelProvince, f.got[0].Level)
	require.NotNil(t, f.got[1].ParentID)
	assert.Equal(t, 1, *f.got[1].ParentID)
	assert.Equal(t, 2, cities[0].RegionID)

	rows[1].Parent = "99"
	_, err = Seed(context.Background(), &fakeRegions{}, rows)
	assert.Error(t, err)
}

// TestRun tests that every slot is kept, unit conversion, and error
// handling.
func TestRun(t *testing.T) {
	saver := &fakeSaver{}
	c := &Crawler{
		Source: fakeSource{"31.71.01.1001": respJSON},
		Store:  saver,
		Cities: []City{
			{RegionID: 7, Code: "31.71", ADM4: "31.71.01.1001"},
			{RegionID: 8, Code: "31.73", ADM4: "31.73.01.1001"},
		},
		Now: func() time.Time {
			return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
		},
	}

	err := c.Run(context.Background())

	// second city is unknown to the fake source
	assert.ErrorIs(t, err, source.ErrNotFound)
	assert.Contains(t, err.Error(), "31.73")

	// first city still saved, with both of its forecast slots
	require.Len(t, saver.got, 2)
	assert.Equal(t, 6, saver.got[0].ObservedAt.Hour())
	o := saver.got[1]
	assert.Equal(t, 7, o.RegionID)
	assert.Equal(t, "bmkg", o.Source)
	assert.Equal(t, "Berawan", o.Condition)
	assert.Equal(t, "Gambir", o.Village)
	assert.Equal(t, "Gambir", o.District)
	assert.InDelta(t, 5.0, *o.WindMS, 0.001)
	assert.Equal(t, 9, o.ObservedAt.Hour())
	assert.Equal(t, c.Now(), o.FetchedAt)
	assert.Equal(t, [2]float64{-6.17, 106.81}, saver.loc[7])
}

// flakySource fails the first fails[adm4] requests of a village.
type flakySource struct {
	fails map[string]int
	calls map[string]int
}

func (f *flakySource) Fetch(
	ctx context.Context, adm4 string,
) (*source.BMKGResponse, error) {
	f.calls[adm4]++
	if f.calls[adm4] <= f.fails[adm4] {
		return nil, context.DeadlineExceeded
	}
	return fakeSource{"a": respJSON, "b": respJSON}.Fetch(ctx, adm4)
}

// TestRunRetry tests that only failed cities are asked again, at
// most Retries times, and unknown codes never.
func TestRunRetry(t *testing.T) {
	src := &flakySource{
		fails: map[string]int{"b": 1},
		calls: map[string]int{},
	}
	saver := &fakeSaver{}
	c := &Crawler{
		Source: src,
		Store:  saver,
		Cities: []City{
			{RegionID: 1, Code: "A", ADM4: "a"},
			{RegionID: 2, Code: "B", ADM4: "b"},
		},
		Retries: 2,
	}

	require.NoError(t, c.Run(context.Background()))
	assert.Equal(t, map[string]int{"a": 1, "b": 2}, src.calls)
	assert.Len(t, saver.got, 4)

	// b keeps failing; x is unknown to BMKG
	src.fails["b"], src.calls = 10, map[string]int{}
	c.Cities = append(c.Cities, City{RegionID: 3, Code: "X", ADM4: "x"})
	err := c.Run(context.Background())
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.ErrorIs(t, err, source.ErrNotFound)
	assert.Equal(t,
		map[string]int{"a": 1, "b": 3, "x": 1}, src.calls)

	// stopping hare ends the wait before a retry
	ctx, cancel := context.WithTimeout(
		context.Background(), 50*time.Millisecond)
	defer cancel()
	src.calls, c.Pause = map[string]int{}, time.Hour
	assert.Error(t, c.Run(ctx))
	assert.Equal(t, 1, src.calls["b"])
}

// TestCityLocation tests that a city takes the coordinates of the
// point in its representative village, and of no other point.
func TestCityLocation(t *testing.T) {
	rows, err := LoadSeed(strings.NewReader(seedCSV +
		"31.71.01.1001,A,point,31.71,31.71.01.1001\n" +
		"31.71.02.1001,B,point,31.71,31.71.02.1001\n"))
	require.NoError(t, err)

	cities, err := Seed(context.Background(), &fakeRegions{}, rows)
	require.NoError(t, err)
	require.Len(t, cities, 3) // two points, one city without any
	assert.Equal(t, 2, cities[0].CityID)
	assert.Zero(t, cities[1].CityID)
	assert.Zero(t, cities[2].CityID)

	saver := &fakeSaver{}
	c := &Crawler{
		Source: fakeSource{
			"31.71.01.1001": respJSON, "31.71.02.1001": respJSON,
		},
		Store:  saver,
		Cities: cities[:2],
	}
	require.NoError(t, c.Run(context.Background()))
	want := [2]float64{-6.17, 106.81}
	assert.Equal(t, map[int][2]float64{
		2: want, cities[0].RegionID: want, cities[1].RegionID: want,
	}, saver.loc)
}

// assertVillages checks that the representative village of a city is
// one of its points, so that the city gets coordinates.
func assertVillages(t *testing.T, rows []SeedRow) {
	villages := make(map[string]bool)
	for _, r := range rows {
		if r.Level == store.LevelPoint {
			villages[r.Parent+" "+r.ADM4] = true
		}
	}
	for _, r := range rows {
		if r.Level == store.LevelCity {
			assert.True(t, villages[r.Code+" "+r.ADM4],
				"representative point of %s", r.Code)
		}
	}
}

// TestRealSeed tests the committed seed file for consistency.
func TestRealSeed(t *testing.T) {
	f, err := os.Open("../source/seed_regions.csv")
	require.NoError(t, err)
	defer f.Close()

	rows, err := LoadSeed(f)
	require.NoError(t, err)

	provs := make(map[string]bool)
	cities := make(map[string]bool)
	for _, r := range rows {
		switch r.Level {
		case store.LevelProvince:
			provs[r.Code] = true
		case store.LevelCity:
			cities[r.Code] = true
			assert.True(t, strings.HasPrefix(r.ADM4, r.Code+"."),
				"adm4 of %s", r.Code)
		}
	}
	assert.Len(t, provs, 38)
	assert.Greater(t, len(cities), 500)
	for _, r := range rows {
		if r.Level == store.LevelCity {
			assert.True(t, provs[r.Parent], "parent of %s", r.Code)
		}
	}

	assertVillages(t, rows)

	// every city has exactly three points, each in its own city
	points := make(map[string]int)
	seen := make(map[string]bool)
	for _, r := range rows {
		if r.Level != store.LevelPoint {
			continue
		}
		points[r.Parent]++
		assert.True(t, cities[r.Parent], "city of %s", r.Code)
		assert.True(t, strings.HasPrefix(r.ADM4, r.Parent+"."),
			"adm4 of %s", r.Code)
		assert.Equal(t, r.Code, r.ADM4)
		assert.False(t, seen[r.Code], "duplicate %s", r.Code)
		seen[r.Code] = true
	}
	for c := range cities {
		assert.Equal(t, 3, points[c], "points of %s", c)
	}
}
