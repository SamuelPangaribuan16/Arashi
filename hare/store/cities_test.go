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
			TempC: ptr(o.temp)}))
	}

	got, err := s.CitiesLatest(ctx, "31", t0.Add(-6*time.Hour))
	require.NoError(t, err)
	require.Len(t, got, 2)
	// ordered by code; newest reading wins
	assert.Equal(t, "31.71", got[0].Region.Code)
	assert.InDelta(t, 30, *got[0].TempC, 0.01)
	assert.Equal(t, "31.73", got[1].Region.Code)

	none, err := s.CitiesLatest(ctx, "99", t0.Add(-6*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, none)
}
