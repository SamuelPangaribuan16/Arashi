package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// DefaultNASAURL is the NASA POWER daily point endpoint. It needs no
// account or key.
const DefaultNASAURL = "https://power.larc.nasa.gov" +
	"/api/temporal/daily/point"

const nasaDate = "20060102"

// NASADay is one UTC day at a point; nil when NASA has no value.
type NASADay struct {
	Date     time.Time
	TempC    *float64 // T2M
	Humidity *float64 // RH2M, percent
	WindMS   *float64 // WS10M
	RainMM   *float64 // PRECTOTCORR, mm in the day
}

type nasaResponse struct {
	Header struct {
		Fill *float64 `json:"fill_value"`
	} `json:"header"`
	Properties struct {
		Parameter map[string]map[string]float64 `json:"parameter"`
	} `json:"properties"`
}

// value is one parameter on one day; nil when missing or filled.
func (r *nasaResponse) value(name, day string) *float64 {
	fill := -999.0
	if r.Header.Fill != nil {
		fill = *r.Header.Fill
	}
	v, ok := r.Properties.Parameter[name][day]
	if !ok || v == fill {
		return nil
	}
	return &v
}

// ParseNASA decodes a response body into days, oldest first. Days
// without any value, such as the most recent ones, are left out.
func ParseNASA(r io.Reader) ([]NASADay, error) {
	var resp nasaResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		return nil, fmt.Errorf("nasa: decode: %w", err)
	}
	p := resp.Properties.Parameter
	if len(p) == 0 {
		return nil, errors.New("nasa: empty data")
	}
	var out []NASADay
	for day := range p["T2M"] {
		d := NASADay{
			TempC:    resp.value("T2M", day),
			Humidity: resp.value("RH2M", day),
			WindMS:   resp.value("WS10M", day),
			RainMM:   resp.value("PRECTOTCORR", day),
		}
		if d.TempC == nil && d.Humidity == nil && d.WindMS == nil &&
			d.RainMM == nil {
			continue
		}
		t, err := time.Parse(nasaDate, day)
		if err != nil {
			return nil, fmt.Errorf("nasa: date %q: %w", day, err)
		}
		d.Date = t
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Date.Before(out[j].Date)
	})
	return out, nil
}

// NASAClient fetches daily values, at most one request per Interval.
type NASAClient struct {
	BaseURL  string
	HTTP     *http.Client
	Interval time.Duration

	gate throttle
}

// NewNASAClient returns a client limited to one request per second.
func NewNASAClient() *NASAClient {
	return &NASAClient{
		BaseURL:  DefaultNASAURL,
		HTTP:     &http.Client{Timeout: 60 * time.Second},
		Interval: time.Second,
	}
}

// Daily gets the days from start to end, inclusive, at a point.
func (c *NASAClient) Daily(
	ctx context.Context, lat, lon float64, start, end time.Time,
) ([]NASADay, error) {
	if err := c.gate.wait(ctx, c.Interval); err != nil {
		return nil, err
	}

	num := func(f float64) string {
		return strconv.FormatFloat(f, 'f', 4, 64)
	}
	q := url.Values{
		"parameters":    {"T2M,RH2M,WS10M,PRECTOTCORR"},
		"community":     {"RE"},
		"latitude":      {num(lat)},
		"longitude":     {num(lon)},
		"start":         {start.UTC().Format(nasaDate)},
		"end":           {end.UTC().Format(nasaDate)},
		"format":        {"JSON"},
		"time-standard": {"UTC"},
	}
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, c.BaseURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nasa: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nasa: status %d", res.StatusCode)
	}
	return ParseNASA(io.LimitReader(res.Body, 1<<20))
}
