// Package source fetches weather data from external providers.
package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// BMKGLocation is the "lokasi" block of a BMKG response.
type BMKGLocation struct {
	ADM2     string  `json:"adm2"`
	ADM4     string  `json:"adm4"`
	Province string  `json:"provinsi"`
	City     string  `json:"kotkab"`
	District string  `json:"kecamatan"`
	Village  string  `json:"desa"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

// BMKGEntry is one 3-hourly forecast slot. Numbers are pointers
// because BMKG may send null.
type BMKGEntry struct {
	UTC      string   `json:"utc_datetime"`
	TempC    *float64 `json:"t"`
	Humidity *float64 `json:"hu"`
	WindKMH  *float64 `json:"ws"`
	RainMM   *float64 `json:"tp"`
	Desc     string   `json:"weather_desc"`
}

// BMKGResponse is the top-level prakiraan-cuaca response.
type BMKGResponse struct {
	Location BMKGLocation `json:"lokasi"`
	Data     []struct {
		Days [][]BMKGEntry `json:"cuaca"`
	} `json:"data"`
}

// ParseBMKG decodes a response body.
func ParseBMKG(r io.Reader) (*BMKGResponse, error) {
	var resp BMKGResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		return nil, fmt.Errorf("bmkg: decode: %w", err)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("bmkg: empty data")
	}
	return &resp, nil
}

// Entries flattens all days into one chronological slice.
func (r *BMKGResponse) Entries() []BMKGEntry {
	var out []BMKGEntry
	for _, day := range r.Data[0].Days {
		out = append(out, day...)
	}
	return out
}

// Time returns the slot time in UTC.
func (e BMKGEntry) Time() (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", e.UTC)
}
