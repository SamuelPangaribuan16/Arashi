package crawler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

// DailyFetcher gets daily values at a point.
type DailyFetcher interface {
	Daily(
		ctx context.Context, lat, lon float64,
		start, end time.Time,
	) ([]source.NASADay, error)
}

// DailyStore lists regions and stores observations.
type DailyStore interface {
	SaveObservations(
		ctx context.Context, obs []store.Observation,
	) error
	ListRegions(
		ctx context.Context, level string,
	) ([]store.Region, error)
}

// NASA crawls the last Days days of every city with coordinates.
type NASA struct {
	Source DailyFetcher
	Store  DailyStore
	Days   int
	Now    func() time.Time // defaults to time.Now
}

// Run crawls all cities once. Cities get their coordinates from the
// BMKG crawl; those without are skipped. A failing city is logged and
// skipped; the returned error joins all failures.
func (n *NASA) Run(ctx context.Context) error {
	cities, err := n.Store.ListRegions(ctx, store.LevelCity)
	if err != nil {
		return err
	}
	now := time.Now
	if n.Now != nil {
		now = n.Now
	}
	end := now().UTC()
	start := end.AddDate(0, 0, -n.Days)

	var errs []error
	skipped := 0
	for i, city := range cities {
		progress(i, len(cities))
		if city.Lat == nil || city.Lon == nil {
			skipped++
			continue
		}
		err := n.one(ctx, city, start, end)
		if err == nil {
			continue
		}
		slog.Warn("nasa crawl failed",
			"city", city.Code, "err", err)
		errs = append(errs, fmt.Errorf("%s: %w", city.Code, err))
		if ctx.Err() != nil {
			break
		}
	}
	if skipped > 0 {
		slog.Warn("nasa: cities without coordinates", "n", skipped)
	}
	return errors.Join(errs...)
}

// progress logs every so often; a long history crawl is silent
// otherwise.
func progress(done, total int) {
	if done > 0 && done%50 == 0 {
		slog.Info("nasa progress", "done", done, "of", total)
	}
}

func (n *NASA) one(
	ctx context.Context, city store.Region, start, end time.Time,
) error {
	days, err := n.Source.Daily(
		ctx, *city.Lat, *city.Lon, start, end)
	if err != nil {
		return err
	}
	obs := make([]store.Observation, 0, len(days))
	for _, d := range days {
		obs = append(obs, store.Observation{
			RegionID:   city.ID,
			Source:     "nasa",
			ObservedAt: d.Date,
			TempC:      d.TempC,
			Humidity:   d.Humidity,
			WindMS:     d.WindMS,
			RainMM:     d.RainMM,
		})
	}
	return n.Store.SaveObservations(ctx, obs)
}
