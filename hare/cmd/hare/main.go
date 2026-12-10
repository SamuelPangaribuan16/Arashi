// command hare provides main CLI.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go.bfi.io/bfitech/hare"
	"go.bfi.io/bfitech/hare/crawler"
	"go.bfi.io/bfitech/hare/source"
	"go.bfi.io/bfitech/hare/store"
)

func main() {
	showVersion := flag.Bool("v", false, "Show version and exit.")
	dsn := flag.String("dsn", os.Getenv("ARASHI_DSN"),
		"PostgreSQL DSN. Defaults to $ARASHI_DSN.")
	seed := flag.String("seed", "source/seed_regions.csv",
		"Region seed CSV.")
	flag.Parse()

	if *showVersion {
		fmt.Printf("hare version: %s, revision: %s\n",
			hare.Version, hare.Revision)
		os.Exit(0)
	}

	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *dsn, *seed); err != nil {
		slog.Error("hare failed", "err", err)
		os.Exit(1)
	}
}

// run seeds regions and crawls BMKG once.
func run(ctx context.Context, dsn, seedPath string) error {
	if dsn == "" {
		return errors.New("no DSN: set -dsn or $ARASHI_DSN")
	}

	f, err := os.Open(seedPath)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := crawler.LoadSeed(f)
	if err != nil {
		return err
	}

	st, err := store.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}

	cities, err := crawler.Seed(ctx, st, rows)
	if err != nil {
		return err
	}
	slog.Info("seeded", "cities", len(cities))

	c := &crawler.Crawler{
		Source: source.NewBMKGClient(),
		Store:  st,
		Cities: cities,
	}
	slog.Info("crawl start")
	err = c.Run(ctx)
	slog.Info("crawl done")
	return err
}
