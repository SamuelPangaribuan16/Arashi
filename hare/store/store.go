// Package store persists regions and weather observations in
// PostgreSQL.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx" driver
)

//go:embed schema.sql
var schema string

// Region levels.
const (
	LevelProvince = "province"
	LevelCity     = "city"
	LevelPoint    = "point" // a village that stands for a city
)

// Region is an administrative area.
type Region struct {
	ID       int
	Code     string
	Name     string
	Level    string
	ParentID *int
	Lat      *float64
	Lon      *float64
}

// Observation is one weather reading for a region from one source.
type Observation struct {
	RegionID   int
	Source     string
	ObservedAt time.Time
	TempC      *float64
	Humidity   *float64
	WindMS     *float64
	RainMM     *float64
	Condition  string
	Village    string    // desa/kelurahan the reading is for
	District   string    // its kecamatan
	Raw        []byte    // JSON, optional
	FetchedAt  time.Time // zero means now
}

// Store wraps a PostgreSQL connection pool.
type Store struct {
	db *sql.DB
}

// Open connects to PostgreSQL using a DSN such as
// postgres://user:pass@localhost:5432/arashi.
func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close releases the connection pool.
func (s *Store) Close() error {
	return s.db.Close()
}

// Migrate creates the schema if it does not exist yet.
func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schema)
	return err
}

// UpsertRegion inserts a region or updates it by code, and returns
// its ID.
func (s *Store) UpsertRegion(
	ctx context.Context, r Region,
) (int, error) {
	switch r.Level {
	case LevelProvince, LevelCity, LevelPoint:
	default:
		return 0, fmt.Errorf("invalid region level %q", r.Level)
	}
	var id int
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO regions (code, name, level, parent_id, lat, lon)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (code) DO UPDATE SET
			name = EXCLUDED.name,
			level = EXCLUDED.level,
			parent_id = EXCLUDED.parent_id,
			lat = COALESCE(EXCLUDED.lat, regions.lat),
			lon = COALESCE(EXCLUDED.lon, regions.lon)
		RETURNING id`,
		r.Code, r.Name, r.Level, r.ParentID, r.Lat, r.Lon,
	).Scan(&id)
	return id, err
}

// SetLocation stores the coordinates of a region.
func (s *Store) SetLocation(
	ctx context.Context, id int, lat, lon float64,
) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE regions SET lat = $2, lon = $3 WHERE id = $1`,
		id, lat, lon)
	return err
}

// ListRegions returns regions of a level, ordered by code. An empty
// level returns all regions.
func (s *Store) ListRegions(
	ctx context.Context, level string,
) ([]Region, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, code, name, level, parent_id, lat, lon
		FROM regions
		WHERE $1 = '' OR level = $1
		ORDER BY code`, level)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Region
	for rows.Next() {
		var r Region
		if err := rows.Scan(&r.ID, &r.Code, &r.Name, &r.Level,
			&r.ParentID, &r.Lat, &r.Lon); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// sourceID returns the id of a source, creating it on first use. It
// looks before inserting: an upsert takes a new sequence value on
// every call, even on conflict, and sources.id is only a SMALLINT.
func sourceID(
	ctx context.Context, tx *sql.Tx, name string,
) (id int, err error) {
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM sources WHERE name = $1`, name).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO sources (name) VALUES ($1)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, name).Scan(&id)
	return id, err
}

// SaveObservation stores one observation; see SaveObservations.
func (s *Store) SaveObservation(
	ctx context.Context, o Observation,
) error {
	return s.SaveObservations(ctx, []Observation{o})
}

// SaveObservations stores observations in one transaction. A source
// is created on demand. A repeated (region, source, time) overwrites
// the earlier values, so re-crawling is idempotent.
func (s *Store) SaveObservations(
	ctx context.Context, obs []Observation,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	ids := map[string]int{}
	for _, o := range obs {
		if o.Source == "" {
			return errors.New("observation source is empty")
		}
		sid, ok := ids[o.Source]
		if !ok {
			sid, err = sourceID(ctx, tx, o.Source)
			if err != nil {
				return err
			}
			ids[o.Source] = sid
		}
		if err := insertObservation(ctx, tx, sid, o); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func insertObservation(
	ctx context.Context, tx *sql.Tx, sid int, o Observation,
) error {
	var raw any
	if len(o.Raw) > 0 {
		raw = string(o.Raw)
	}
	var fetched any
	if !o.FetchedAt.IsZero() {
		fetched = o.FetchedAt.UTC()
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO observations (region_id, source_id, observed_at,
			temp_c, humidity, wind_ms, rain_mm, condition, raw,
			village, district, fetched_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb,
			NULLIF($10, ''), NULLIF($11, ''),
			COALESCE($12::timestamptz, now()))
		ON CONFLICT (region_id, source_id, observed_at) DO UPDATE SET
			temp_c = EXCLUDED.temp_c,
			humidity = EXCLUDED.humidity,
			wind_ms = EXCLUDED.wind_ms,
			rain_mm = EXCLUDED.rain_mm,
			condition = EXCLUDED.condition,
			raw = EXCLUDED.raw,
			village = EXCLUDED.village,
			district = EXCLUDED.district,
			fetched_at = EXCLUDED.fetched_at`,
		o.RegionID, sid, o.ObservedAt.UTC(),
		o.TempC, o.Humidity, o.WindMS, o.RainMM, o.Condition, raw,
		o.Village, o.District, fetched,
	)
	return err
}

// Latest is the newest observation of a region, joined with region
// info.
type Latest struct {
	Region     Region
	Source     string
	ObservedAt time.Time
	FetchedAt  time.Time // when the crawl got it; oldest if averaged
	TempC      *float64
	Humidity   *float64
	WindMS     *float64
	RainMM     *float64
	Condition  string
	Village    string // empty when unknown
	District   string
	Points     int // readings averaged; 1 for a single place
}

// LatestByLevel returns the newest BMKG reading per region of a level,
// for map display. Regions without observations are omitted.
func (s *Store) LatestByLevel(
	ctx context.Context, level string,
) ([]Latest, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ON (r.id)
			r.id, r.code, r.name, r.level, r.parent_id, r.lat, r.lon,
			s.name, o.observed_at,
			o.temp_c, o.humidity, o.wind_ms, o.rain_mm,
			COALESCE(o.condition, ''),
			COALESCE(o.village, ''), COALESCE(o.district, '')
		FROM observations o
		JOIN regions r ON r.id = o.region_id
		JOIN sources s ON s.id = o.source_id
		WHERE r.level = $1 AND s.name = 'bmkg'
		ORDER BY r.id, o.observed_at DESC`, level)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Latest
	for rows.Next() {
		var l Latest
		if err := rows.Scan(
			&l.Region.ID, &l.Region.Code, &l.Region.Name,
			&l.Region.Level, &l.Region.ParentID,
			&l.Region.Lat, &l.Region.Lon,
			&l.Source, &l.ObservedAt,
			&l.TempC, &l.Humidity, &l.WindMS, &l.RainMM,
			&l.Condition, &l.Village, &l.District,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
