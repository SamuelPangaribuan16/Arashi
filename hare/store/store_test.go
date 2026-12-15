package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestStore connects to ARASHI_TEST_DSN and resets tables. Tests are
// skipped when it is unset, e.g. inside the CI container without a DB.
func newTestStore(t *testing.T) (*Store, context.Context) {
	dsn := os.Getenv("ARASHI_TEST_DSN")
	if dsn == "" {
		t.Skip("ARASHI_TEST_DSN not set")
	}
	ctx := context.Background()
	s, err := Open(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })

	_, err = s.db.ExecContext(ctx,
		`DROP TABLE IF EXISTS sessions, users,
			observations, regions, sources CASCADE`)
	require.NoError(t, err)
	require.NoError(t, s.Migrate(ctx))
	return s, ctx
}

func ptr(f float64) *float64 { return &f }

// TestMigrateIdempotent tests that Migrate can run twice.
func TestMigrateIdempotent(t *testing.T) {
	s, ctx := newTestStore(t)
	assert.NoError(t, s.Migrate(ctx))
}

// TestRegions tests region upsert and listing.
func TestRegions(t *testing.T) {
	s, ctx := newTestStore(t)

	pid, err := s.UpsertRegion(ctx, Region{
		Code: "31", Name: "DKI Jakarta", Level: LevelProvince})
	require.NoError(t, err)

	cid, err := s.UpsertRegion(ctx, Region{
		Code: "31.71", Name: "Jakarta Pusat", Level: LevelCity,
		ParentID: &pid, Lat: ptr(-6.18), Lon: ptr(106.83)})
	require.NoError(t, err)
	assert.NotEqual(t, pid, cid)

	// same code updates, not duplicates
	again, err := s.UpsertRegion(ctx, Region{
		Code: "31", Name: "Daerah Khusus Jakarta",
		Level: LevelProvince})
	require.NoError(t, err)
	assert.Equal(t, pid, again)

	_, err = s.UpsertRegion(ctx, Region{
		Code: "x", Name: "x", Level: "bad"})
	assert.Error(t, err)

	provs, err := s.ListRegions(ctx, LevelProvince)
	require.NoError(t, err)
	require.Len(t, provs, 1)
	assert.Equal(t, "Daerah Khusus Jakarta", provs[0].Name)

	all, err := s.ListRegions(ctx, "")
	require.NoError(t, err)
	assert.Len(t, all, 2)
}

// TestObservations tests idempotent save and latest-per-region query.
func TestObservations(t *testing.T) {
	s, ctx := newTestStore(t)

	cid, err := s.UpsertRegion(ctx, Region{
		Code: "31.71", Name: "Jakarta Pusat", Level: LevelCity})
	require.NoError(t, err)

	t0 := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	require.NoError(t, s.SaveObservation(ctx, Observation{
		RegionID: cid, Source: "bmkg", ObservedAt: t0,
		TempC: ptr(30), Condition: "Cerah"}))
	// re-crawl same slot with corrected value
	require.NoError(t, s.SaveObservation(ctx, Observation{
		RegionID: cid, Source: "bmkg", ObservedAt: t0,
		TempC: ptr(31), Condition: "Cerah",
		Raw: []byte(`{"t":31}`)}))
	require.NoError(t, s.SaveObservation(ctx, Observation{
		RegionID: cid, Source: "bmkg",
		ObservedAt: t0.Add(3 * time.Hour),
		TempC:      ptr(33), Condition: "Berawan",
		Village: "Menteng", District: "Menteng"}))

	assert.Error(t, s.SaveObservation(ctx, Observation{RegionID: cid}))

	var n int
	require.NoError(t, s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM observations`).Scan(&n))
	assert.Equal(t, 2, n)

	latest, err := s.LatestByLevel(ctx, LevelCity)
	require.NoError(t, err)
	require.Len(t, latest, 1)
	assert.Equal(t, "Berawan", latest[0].Condition)
	assert.InDelta(t, 33, *latest[0].TempC, 0.01)
	assert.Equal(t, "bmkg", latest[0].Source)
	assert.Equal(t, "Menteng", latest[0].Village)
	assert.Equal(t, "Menteng", latest[0].District)

	none, err := s.LatestByLevel(ctx, LevelProvince)
	require.NoError(t, err)
	assert.Empty(t, none)
}

// TestNASAKeptApart tests that NASA rows never show as BMKG data, and
// that seeding again keeps coordinates.
func TestNASAKeptApart(t *testing.T) {
	s, ctx := newTestStore(t)
	prov := Region{Code: "31", Name: "DKI", Level: LevelProvince}
	pid, err := s.UpsertRegion(ctx, prov)
	require.NoError(t, err)
	city := Region{Code: "31.71", Name: "Jakpus",
		Level: LevelCity, ParentID: &pid}
	cid, err := s.UpsertRegion(ctx, city)
	require.NoError(t, err)

	require.NoError(t, s.SetLocation(ctx, cid, -6.17, 106.81))
	_, err = s.UpsertRegion(ctx, city)
	require.NoError(t, err)
	rs, err := s.ListRegions(ctx, LevelCity)
	require.NoError(t, err)
	require.NotNil(t, rs[0].Lat)
	assert.InDelta(t, -6.17, *rs[0].Lat, 0.0001)

	t0 := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	for _, o := range []Observation{
		{Source: "bmkg", ObservedAt: t0, TempC: ptr(30)},
		{Source: "nasa", ObservedAt: t0.Add(time.Hour),
			TempC: ptr(10)},
	} {
		o.RegionID = cid
		require.NoError(t, s.SaveObservation(ctx, o))
	}

	all, err := s.LatestByLevel(ctx, LevelCity)
	require.NoError(t, err)
	cs, err := s.CitiesLatest(ctx, "31", Window{t0, time.Hour})
	require.NoError(t, err)
	ps, err := s.ProvinceLatest(ctx, Window{t0, time.Hour})
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Len(t, cs, 1)
	require.Len(t, ps, 1)
	assert.Equal(t, "bmkg", all[0].Source)
	assert.Equal(t, "bmkg", cs[0].Source)
	assert.InDelta(t, 30, *ps[0].TempC, 0.01)
}

// TestSourceSequence tests that saving again for a known source takes
// no new source id, and that Migrate rewinds a used up sequence.
func TestSourceSequence(t *testing.T) {
	s, ctx := newTestStore(t)
	cid, err := s.UpsertRegion(ctx, Region{
		Code: "31.71", Name: "Jakarta Pusat", Level: LevelCity})
	require.NoError(t, err)
	o := Observation{
		RegionID: cid, Source: "bmkg", ObservedAt: time.Now()}
	last := func() (n int) {
		require.NoError(t, s.db.QueryRowContext(ctx,
			`SELECT last_value FROM sources_id_seq`).Scan(&n))
		return n
	}

	require.NoError(t, s.SaveObservation(ctx, o))
	first := last()
	require.NoError(t, s.SaveObservation(ctx, o))
	assert.Equal(t, first, last())

	_, err = s.db.ExecContext(ctx,
		`SELECT setval('sources_id_seq', 32767)`)
	require.NoError(t, err)
	require.NoError(t, s.SaveObservation(ctx, o))
	require.NoError(t, s.Migrate(ctx))
	o.Source = "nasa"
	assert.NoError(t, s.SaveObservation(ctx, o))
}
