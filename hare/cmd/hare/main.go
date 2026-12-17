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
	"strings"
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
	nasaDays := flag.Int("nasa-days", 14,
		"Days of NASA POWER data to fetch, once a day at most. "+
			"Zero disables.")
	history := flag.Int("nasa-history", 0,
		"Fetch this many years of NASA POWER history, then exit.")
	origin := flag.String("origin", "http://localhost:5173",
		"Frontend origin allowed by CORS.")
	secure := flag.Bool("secure-cookie", false,
		"Mark the session cookie Secure. Use it behind HTTPS.")
	admin := flag.String("make-admin", "",
		"Make this registered user an admin, then exit.")
	flag.Parse()

	if *showVersion {
		fmt.Printf("hare version: %s, revision: %s\n",
			hare.Version, hare.Revision)
		os.Exit(0)
	}

	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *admin != "" {
		if err := makeAdmin(ctx, *dsn, *admin); err != nil {
			slog.Error("make admin failed", "err", err)
			os.Exit(1)
		}
		slog.Info("admin set", "username", *admin)
		return
	}

	if *history > 0 {
		if err := backfill(ctx, *dsn, *history); err != nil {
			slog.Error("nasa history failed", "err", err)
			os.Exit(1)
		}
		return
	}

	if err := run(ctx, *dsn, *listen,
		crawlOpts{*seed, *every, *nasaDays},
		webOpts{*origin, *secure}); err != nil {
		slog.Error("hare failed", "err", err)
		os.Exit(1)
	}
}

// openStore connects and brings the schema up to date.
func openStore(
	ctx context.Context, dsn string,
) (*store.Store, error) {
	if dsn == "" {
		return nil, errors.New("no DSN: set -dsn or $ARASHI_DSN")
	}
	st, err := store.Open(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := st.Migrate(ctx); err != nil {
		st.Close()
		return nil, err
	}
	return st, nil
}

// makeAdmin is how the first admin appears: only someone with access
// to the server and database can run it.
func makeAdmin(ctx context.Context, dsn, username string) error {
	st, err := openStore(ctx, dsn)
	if err != nil {
		return err
	}
	defer st.Close()
	name := strings.ToLower(strings.TrimSpace(username))
	return st.SetRole(ctx, name, store.RoleAdmin)
}

// backfill stores the NASA days of the last years, from the first of
// the month, for every city that already has coordinates.
func backfill(ctx context.Context, dsn string, years int) error {
	st, err := openStore(ctx, dsn)
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Now().UTC()
	first := time.Date(now.Year()-years, now.Month(), 1,
		0, 0, 0, 0, time.UTC)
	n := &crawler.NASA{
		Source: source.NewNASAClient(),
		Store:  st,
		Days:   int(now.Sub(first).Hours() / 24),
	}
	slog.Info("nasa history start", "from", first.Format("2006-01-02"))
	err = n.Run(ctx)
	slog.Info("nasa history done")
	return err
}

// run opens the store, then either serves the API or crawls once.
func run(
	ctx context.Context, dsn, listen string,
	job crawlOpts, web webOpts,
) error {
	st, err := openStore(ctx, dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	if listen == "" {
		return crawl(ctx, st, job)
	}
	if job.every > 0 {
		go func() {
			err := crawl(ctx, st, job)
			if err != nil {
				slog.Error("crawler stopped", "err", err)
			}
		}()
	}
	return serve(ctx, st, listen, web)
}

// crawlOpts configures what is crawled and how often.
type crawlOpts struct {
	seed     string
	every    time.Duration
	nasaDays int
}

// nasaDue reports whether to crawl NASA now: it is enabled, hare is
// not being stopped, and the last run was a day ago or more.
func nasaDue(
	ctx context.Context, job crawlOpts, last time.Time,
) bool {
	return job.nasaDays > 0 && ctx.Err() == nil &&
		time.Since(last) >= 24*time.Hour
}

// crawl seeds regions and crawls BMKG, once or every interval, then
// NASA if a day has passed since its last run.
func crawl(
	ctx context.Context, st *store.Store, job crawlOpts,
) error {
	f, err := os.Open(job.seed)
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
		Source:  source.NewBMKGClient(),
		Store:   st,
		Cities:  cities,
		Retries: 2,
		Pause:   time.Minute,
	}
	n := &crawler.NASA{
		Source: source.NewNASAClient(),
		Store:  st,
		Days:   job.nasaDays,
	}
	var lastNASA time.Time
	for {
		slog.Info("crawl start")
		err := c.Run(ctx)
		slog.Info("crawl done")
		if nasaDue(ctx, job, lastNASA) {
			lastNASA = time.Now()
			slog.Info("nasa crawl start")
			err = errors.Join(err, n.Run(ctx))
			slog.Info("nasa crawl done")
		}
		if job.every <= 0 {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(job.every):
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
	a.Search = source.NewNominatimClient()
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
