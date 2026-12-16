package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHistory tests the monthly summary of NASA days.
func TestHistory(t *testing.T) {
	s, ctx := newTestStore(t)
	city, err := s.UpsertRegion(ctx, Region{
		Code: "12.12", Name: "Toba", Level: LevelCity})
	require.NoError(t, err)

	day := func(m time.Month, d int) time.Time {
		return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC)
	}
	require.NoError(t, s.SaveObservations(ctx, []Observation{
		{RegionID: city, Source: "nasa", ObservedAt: day(9, 30),
			TempC: ptr(99)},
		{RegionID: city, Source: "nasa", ObservedAt: day(10, 1),
			TempC: ptr(20), RainMM: ptr(5)},
		{RegionID: city, Source: "nasa", ObservedAt: day(10, 2),
			TempC: ptr(22)},
		{RegionID: city, Source: "nasa", ObservedAt: day(11, 1),
			TempC: ptr(24), RainMM: ptr(1)},
		{RegionID: city, Source: "bmkg", ObservedAt: day(11, 2),
			TempC: ptr(99)},
	}))

	got, err := s.History(ctx, "12.12", day(10, 1))
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "2026-10", got[0].Month)
	assert.InDelta(t, 21, *got[0].TempC, 0.01)
	assert.InDelta(t, 5, *got[0].RainMM, 0.01)
	assert.Equal(t, 2, got[0].Days)
	assert.Equal(t, 1, got[0].RainDays)
	assert.Equal(t, "2026-11", got[1].Month)
}
