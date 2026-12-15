package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProvinceLatest tests per-province averaging of city readings.
func TestProvinceLatest(t *testing.T) {
	s, ctx := newTestStore(t)

	pid, err := s.UpsertRegion(ctx, Region{
		Code: "31", Name: "DKI Jakarta", Level: LevelProvince})
	require.NoError(t, err)
	// province without observed cities must not appear
	_, err = s.UpsertRegion(ctx, Region{
		Code: "32", Name: "Jawa Barat", Level: LevelProvince})
	require.NoError(t, err)

	t0 := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	save := func(code string, at time.Time, temp float64) {
		id, err := s.UpsertRegion(ctx, Region{
			Code: code, Name: code, Level: LevelCity,
			ParentID: &pid})
		require.NoError(t, err)
		require.NoError(t, s.SaveObservation(ctx, Observation{
			RegionID: id, Source: "bmkg", ObservedAt: at,
			TempC: ptr(temp), Humidity: ptr(70)}))
	}
	// 31.71 has an old and a new reading; only the new one counts
	save("31.71", t0.Add(-3*time.Hour), 20)
	save("31.71", t0, 30)
	save("31.73", t0, 34)
	// stale city is excluded by since
	save("31.74", t0.Add(-24*time.Hour), 99)

	got, err := s.ProvinceLatest(ctx, Window{t0, 6 * time.Hour})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "31", got[0].Region.Code)
	assert.Equal(t, 2, got[0].Cities)
	assert.InDelta(t, 32, *got[0].TempC, 0.01)
	assert.InDelta(t, 70, *got[0].Humidity, 0.01)
	assert.Nil(t, got[0].WindMS)
	assert.True(t, got[0].ObservedAt.Equal(t0))
}
