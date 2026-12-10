-- Arashi schema. Idempotent: safe to run on every start.

CREATE TABLE IF NOT EXISTS sources (
	id   SMALLSERIAL PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS regions (
	id        SERIAL PRIMARY KEY,
	code      TEXT NOT NULL UNIQUE,          -- BMKG adm code, e.g. 31, 31.71
	name      TEXT NOT NULL,
	level     TEXT NOT NULL CHECK (level IN ('province', 'city')),
	parent_id INTEGER REFERENCES regions (id),
	lat       DOUBLE PRECISION,
	lon       DOUBLE PRECISION
);

CREATE INDEX IF NOT EXISTS regions_level_idx ON regions (level);
CREATE INDEX IF NOT EXISTS regions_parent_idx ON regions (parent_id);

CREATE TABLE IF NOT EXISTS observations (
	id          BIGSERIAL PRIMARY KEY,
	region_id   INTEGER NOT NULL REFERENCES regions (id),
	source_id   SMALLINT NOT NULL REFERENCES sources (id),
	observed_at TIMESTAMPTZ NOT NULL,
	temp_c      REAL,
	humidity    REAL,                        -- percent
	wind_ms     REAL,
	rain_mm     REAL,
	condition   TEXT,
	raw         JSONB,
	UNIQUE (region_id, source_id, observed_at)
);

CREATE INDEX IF NOT EXISTS observations_latest_idx
	ON observations (region_id, observed_at DESC);
