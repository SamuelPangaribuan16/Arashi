// Package crawler wires weather sources to the store.
package crawler

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

// SeedRow is one line of seed_regions.csv.
type SeedRow struct {
	Code   string
	Name   string
	Level  string
	Parent string // province code; empty for provinces
	ADM4   string // representative village; cities only
}

// LoadSeed reads seed rows from CSV. The first line is a header.
func LoadSeed(r io.Reader) ([]SeedRow, error) {
	recs, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	var out []SeedRow
	for i, rec := range recs {
		if i == 0 {
			continue
		}
		if len(rec) != 5 {
			return nil, fmt.Errorf(
				"seed: line %d: want 5 fields", i+1)
		}
		out = append(out, SeedRow{
			rec[0], rec[1], rec[2], rec[3], rec[4],
		})
	}
	return out, nil
}

// RegionStore is the part of store.Store that seeding needs.
type RegionStore interface {
	UpsertRegion(context.Context, store.Region) (int, error)
}

// City is a crawl target: a stored region plus its BMKG village code.
type City struct {
	RegionID int
	Code     string
	ADM4     string
	// CityID is set on the point in the representative village of a
	// city: the city takes its coordinates from it.
	CityID int
}

// Seed upserts provinces first, then cities under them, then the
// points under the cities. It returns what to crawl: the points of
// each city, or the city itself when it has none.
func Seed(
	ctx context.Context, st RegionStore, rows []SeedRow,
) ([]City, error) {
	provs, err := seedLevel(ctx, st, rows, store.LevelProvince, nil)
	if err != nil {
		return nil, err
	}
	cities, err := seedLevel(ctx, st, rows, store.LevelCity, provs)
	if err != nil {
		return nil, err
	}
	points, err := seedLevel(ctx, st, rows, store.LevelPoint, cities)
	if err != nil {
		return nil, err
	}

	var out []City
	for _, r := range rows {
		if r.Level != store.LevelCity {
			continue
		}
		id := cities[r.Code][0].RegionID
		ps := points[r.Code]
		if len(ps) == 0 {
			ps = []City{{RegionID: id, Code: r.Code, ADM4: r.ADM4}}
		}
		for _, p := range ps {
			if p.RegionID != id && p.ADM4 == r.ADM4 {
				p.CityID = id
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// seedLevel upserts the rows of one level under their parents, and
// returns them by parent code. Rows of the top level have no parent.
func seedLevel(
	ctx context.Context, st RegionStore, rows []SeedRow,
	level string, parents map[string][]City,
) (map[string][]City, error) {
	out := make(map[string][]City)
	for _, r := range rows {
		if r.Level != level {
			continue
		}
		var pid *int
		if level != store.LevelProvince {
			ps, ok := parents[r.Parent]
			if !ok {
				return nil, fmt.Errorf(
					"seed: %s: unknown parent %q", r.Code, r.Parent)
			}
			pid = &ps[0].RegionID
		}
		id, err := st.UpsertRegion(ctx, store.Region{
			Code: r.Code, Name: r.Name, Level: r.Level,
			ParentID: pid,
		})
		if err != nil {
			return nil, err
		}
		key := r.Code
		if level == store.LevelPoint {
			key = r.Parent
		}
		out[key] = append(out[key], City{
			RegionID: id, Code: r.Code, ADM4: r.ADM4})
	}
	return out, nil
}

// Fetcher gets a forecast by BMKG village code.
type Fetcher interface {
	Fetch(
		ctx context.Context, adm4 string,
	) (*source.BMKGResponse, error)
}

// Saver stores observations.
type Saver interface {
	SaveObservation(ctx context.Context, o store.Observation) error
}

// Writer stores what a BMKG crawl learns about a city.
type Writer interface {
	SaveObservations(
		ctx context.Context, obs []store.Observation,
	) error
	SetLocation(ctx context.Context, id int, lat, lon float64) error
}

// Crawler crawls every city once per Run.
type Crawler struct {
	Source  Fetcher
	Store   Writer
	Cities  []City
	Retries int              // extra rounds for failed cities
	Pause   time.Duration    // wait before each extra round
	Now     func() time.Time // defaults to time.Now
}

func (c *Crawler) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Run crawls all cities once, then retries the failed ones up to
// Retries times. A city that still fails is logged and skipped; the
// returned error joins all remaining failures.
func (c *Crawler) Run(ctx context.Context) error {
	todo := c.Cities
	var errs []error
	for try := 0; ; try++ {
		var failed []City
		var lost []error
		failed, lost, errs = c.round(ctx, todo, errs)
		if len(failed) == 0 || try >= c.Retries || !c.pause(ctx) {
			return errors.Join(append(errs, lost...)...)
		}
		slog.Info("crawl retry",
			"try", try+1, "cities", len(failed))
		todo = failed
	}
}

// round crawls the cities once. It returns those worth another try
// with their errors, and adds the errors of the hopeless ones to
// final.
func (c *Crawler) round(
	ctx context.Context, cities []City, final []error,
) (failed []City, lost, errs []error) {
	for _, city := range cities {
		err := c.one(ctx, city)
		if err == nil {
			continue
		}
		slog.Warn("crawl failed", "city", city.Code, "err", err)
		wrapped := fmt.Errorf("%s: %w", city.Code, err)
		// An unknown code stays unknown, so it is not retried.
		if errors.Is(err, source.ErrNotFound) {
			final = append(final, wrapped)
		} else {
			failed = append(failed, city)
			lost = append(lost, wrapped)
		}
		if ctx.Err() != nil {
			break
		}
	}
	return failed, lost, final
}

// pause waits before a retry. It reports false when ctx is done.
func (c *Crawler) pause(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case <-time.After(c.Pause):
		return true
	case <-ctx.Done():
		return false
	}
}

func (c *Crawler) one(ctx context.Context, city City) error {
	resp, err := c.Source.Fetch(ctx, city.ADM4)
	if err != nil {
		return err
	}
	obs := observations(resp, city.RegionID, c.now())
	if len(obs) == 0 {
		return errors.New("no usable forecast slot")
	}
	if err := c.locate(ctx, city, resp); err != nil {
		return err
	}
	return c.Store.SaveObservations(ctx, obs)
}

// locate stores where the village is, as BMKG tells it, on the
// crawled region and on the city it stands for. NASA is asked for
// the coordinates of the city.
func (c *Crawler) locate(
	ctx context.Context, city City, resp *source.BMKGResponse,
) error {
	l := resp.Location
	if l.Lat == 0 && l.Lon == 0 {
		return nil
	}
	for _, id := range []int{city.RegionID, city.CityID} {
		if id == 0 {
			continue
		}
		err := c.Store.SetLocation(ctx, id, l.Lat, l.Lon)
		if err != nil {
			return err
		}
	}
	return nil
}

// observations turns every forecast slot of a response into an
// observation of the region, all fetched at the same time.
func observations(
	resp *source.BMKGResponse, id int, fetched time.Time,
) []store.Observation {
	var out []store.Observation
	for _, e := range resp.Entries() {
		at, err := e.Time()
		if err != nil {
			continue
		}
		out = append(out, store.Observation{
			RegionID:   id,
			Source:     "bmkg",
			ObservedAt: at,
			TempC:      e.TempC,
			Humidity:   e.Humidity,
			WindMS:     e.WindMS(),
			RainMM:     e.RainMM,
			Condition:  e.Desc,
			Village:    resp.Location.Village,
			District:   resp.Location.District,
			FetchedAt:  fetched,
		})
	}
	return out
}
