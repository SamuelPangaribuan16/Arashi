package source

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestParseBMKG tests decoding of a real BMKG response.
func TestParseBMKG(t *testing.T) {
	f, err := os.Open("testdata/bmkg_sample.json")
	require.NoError(t, err)
	defer f.Close()

	resp, err := ParseBMKG(f)
	require.NoError(t, err)
	assert.Equal(t, "31.71.01.1001", resp.Location.ADM4)
	assert.Equal(t, "DKI Jakarta", resp.Location.Province)

	entries := resp.Entries()
	require.NotEmpty(t, entries)
	assert.NotNil(t, entries[0].TempC)

	tm, err := entries[0].Time()
	require.NoError(t, err)
	assert.False(t, tm.IsZero())
}
