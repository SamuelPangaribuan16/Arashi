package crawler

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

type fakeDaily struct{}

func (fakeDaily) Daily(
	_ context.Context, lat, _ float64, start, _ time.Time,
) ([]source.NASADay, error) {
	if lat > 0 {
		return nil, errors.New("boom")
	}
	t := 28.5
	return []source.NASADay{{Date: start, TempC: &t}}, nil
}

type fakeDailyStore struct {
	fakeSaver
	regions []store.Region
}

func (f *fakeDailyStore) ListRegions(
	_ context.Context, _ string,
) ([]store.Region, error) {
	return f.regions, nil
}

// TestNASARun tests skipping, saving and error collection.
func TestNASARun(t *testing.T) {
	south, north, lon := -6.0, 5.0, 106.0
	st := &fakeDailyStore{regions: []store.Region{
		{ID: 1, Code: "31.71", Lat: &south, Lon: &lon},
		{ID: 2, Code: "31.72"}, // no coordinates yet
		{ID: 3, Code: "11.71", Lat: &north, Lon: &lon},
	}}
	n := &NASA{
		Source: fakeDaily{}, Store: st, Days: 14,
		Now: func() time.Time {
			return time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
		},
	}

	err := n.Run(context.Background())

	assert.ErrorContains(t, err, "11.71")
	require.Len(t, st.got, 1)
	o := st.got[0]
	assert.Equal(t, 1, o.RegionID)
	assert.Equal(t, "nasa", o.Source)
	assert.Equal(t, 1, o.ObservedAt.Day())
}
