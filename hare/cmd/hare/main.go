// command hare provides main CLI.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.bfi.io/bfitech/hare"
	"go.bfi.io/bfitech/hare/api"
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
	listen := flag.String("listen", "",
		"Serve the API on this address, e.g. 127.0.0.1:8080. "+
			"Without it, crawl once.")
	every := flag.Duration("every", 0,
		"Crawl repeatedly at this interval, e.g. 6h. "+
			"Zero crawls once.")
	origin := flag.String("origin", "http://localhost:5173",
		"Frontend origin allowed by CORS.")
	secure := flag.Bool("secure-cookie", false,
		"Mark the session cookie Secure. Use it behind HTTPS.")
	flag.Parse()

	if *showVersion {
		fmt.Printf("hare version: %s, revision: %s\n",
			hare.Version, hare.Revision)
		os.Exit(0)
	}

	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *dsn, *seed, *listen, *every,
		webOpts{*origin, *secure}); err != nil {
		slog.Error("hare failed", "err", err)
		os.Exit(1)
	}
}

// run opens the store, then either serves the API or crawls once.
func run(
	ctx context.Context, dsn, seedPath, listen string,
	every time.Duration, web webOpts,
) error {
	if dsn == "" {
		return errors.New("no DSN: set -dsn or $ARASHI_DSN")
	}
	st, err := store.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}

	if listen == "" {
		return crawl(ctx, st, seedPath, every)
	}
	if every > 0 {
		go func() {
			err := crawl(ctx, st, seedPath, every)
			if err != nil {
				slog.Error("crawler stopped", "err", err)
			}
		}()
	}
	return serve(ctx, st, listen, web)
}

// crawl seeds regions and crawls BMKG, once or every interval.
func crawl(
	ctx context.Context, st *store.Store, seedPath string,
	every time.Duration,
) error {
	f, err := os.Open(seedPath)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := crawler.LoadSeed(f)
	if err != nil {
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
	for {
		slog.Info("crawl start")
		err := c.Run(ctx)
		slog.Info("crawl done")
		if every <= 0 {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(every):
		}
	}
}

// webOpts configures how the API is exposed.
type webOpts struct {
	origin       string
	secureCookie bool
}

// purgeLoop drops expired sessions now and then.
func purgeLoop(ctx context.Context, st *store.Store) {
	for {
		n, err := st.PurgeSessions(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			slog.Warn("purge sessions", "err", err)
		} else if n > 0 {
			slog.Info("purged sessions", "n", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// serve runs the REST API until ctx is cancelled.
func serve(
	ctx context.Context, st *store.Store, addr string, web webOpts,
) error {
	a := api.New(st, st)
	a.Origin = web.origin
	a.SecureCookie = web.secureCookie
	go purgeLoop(ctx, st)
	srv := &http.Server{
		Addr:              addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("serving", "addr", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	grace, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(grace)
}
