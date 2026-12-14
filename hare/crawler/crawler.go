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
}

// Seed upserts provinces first, then cities under them, and returns
// the cities to crawl.
func Seed(
	ctx context.Context, st RegionStore, rows []SeedRow,
) ([]City, error) {
	ids := make(map[string]int)
	for _, r := range rows {
		if r.Level != store.LevelProvince {
			continue
		}
		id, err := st.UpsertRegion(ctx, store.Region{
			Code: r.Code, Name: r.Name, Level: r.Level,
		})
		if err != nil {
			return nil, err
		}
		ids[r.Code] = id
	}

	var cities []City
	for _, r := range rows {
		if r.Level != store.LevelCity {
			continue
		}
		pid, ok := ids[r.Parent]
		if !ok {
			return nil, fmt.Errorf(
				"seed: %s: unknown parent %q", r.Code, r.Parent)
		}
		id, err := st.UpsertRegion(ctx, store.Region{
			Code: r.Code, Name: r.Name, Level: r.Level,
			ParentID: &pid,
		})
		if err != nil {
			return nil, err
		}
		cities = append(cities, City{id, r.Code, r.ADM4})
	}
	return cities, nil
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
	Saver
	SetLocation(ctx context.Context, id int, lat, lon float64) error
}

// Crawler crawls every city once per Run.
type Crawler struct {
	Source Fetcher
	Store  Writer
	Cities []City
	Now    func() time.Time // defaults to time.Now
}

func (c *Crawler) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// nearest returns the forecast slot closest to now.
func nearest(
	es []source.BMKGEntry, now time.Time,
) (best source.BMKGEntry, at time.Time, ok bool) {
	var bestD time.Duration
	for _, e := range es {
		t, err := e.Time()
		if err != nil {
			continue
		}
		d := t.Sub(now)
		if d < 0 {
			d = -d
		}
		if !ok || d < bestD {
			best, at, bestD, ok = e, t, d, true
		}
	}
	return
}

// Run crawls all cities once. A failing city is logged and skipped;
// the returned error joins all failures.
func (c *Crawler) Run(ctx context.Context) error {
	var errs []error
	for _, city := range c.Cities {
		err := c.one(ctx, city)
		if err == nil {
			continue
		}
		slog.Warn("crawl failed", "city", city.Code, "err", err)
		errs = append(errs, fmt.Errorf("%s: %w", city.Code, err))
		if ctx.Err() != nil {
			break
		}
	}
	return errors.Join(errs...)
}

func (c *Crawler) one(ctx context.Context, city City) error {
	resp, err := c.Source.Fetch(ctx, city.ADM4)
	if err != nil {
		return err
	}
	e, at, ok := nearest(resp.Entries(), c.now())
	if !ok {
		return errors.New("no usable forecast slot")
	}
	// BMKG tells where the village is; NASA is asked for that point.
	if l := resp.Location; l.Lat != 0 || l.Lon != 0 {
		err := c.Store.SetLocation(ctx, city.RegionID, l.Lat, l.Lon)
		if err != nil {
			return err
		}
	}
	return c.Store.SaveObservation(ctx, store.Observation{
		RegionID:   city.RegionID,
		Source:     "bmkg",
		ObservedAt: at,
		TempC:      e.TempC,
		Humidity:   e.Humidity,
		WindMS:     e.WindMS(),
		RainMM:     e.RainMM,
		Condition:  e.Desc,
		Village:    resp.Location.Village,
		District:   resp.Location.District,
	})
}
