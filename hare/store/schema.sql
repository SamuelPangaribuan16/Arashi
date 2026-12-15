-- Arashi schema. Idempotent: safe to run on every start.

CREATE TABLE IF NOT EXISTS sources (
	id   SMALLSERIAL PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

-- Older versions used up sequence values on every save. Rewind to the
-- highest id in use so that a new source can still be added.
SELECT setval('sources_id_seq', max(id)) FROM sources;

CREATE TABLE IF NOT EXISTS regions (
	id        SERIAL PRIMARY KEY,
	code      TEXT NOT NULL UNIQUE,          -- BMKG adm code, e.g. 31, 31.71
	name      TEXT NOT NULL,
	level     TEXT NOT NULL CHECK (level IN ('province', 'city')),
	parent_id INTEGER REFERENCES regions (id),
	lat       DOUBLE PRECISION,
	lon       DOUBLE PRECISION
);

-- A point is a village that stands for its city. Older databases
-- only allowed province and city.
ALTER TABLE regions DROP CONSTRAINT IF EXISTS regions_level_check;
ALTER TABLE regions ADD CONSTRAINT regions_level_check
	CHECK (level IN ('province', 'city', 'point'));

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

-- The village (desa/kelurahan) and district (kecamatan) a reading is
-- for. A city is represented by one village, so keep it per reading.
ALTER TABLE observations ADD COLUMN IF NOT EXISTS village TEXT;
ALTER TABLE observations ADD COLUMN IF NOT EXISTS district TEXT;

-- When the reading was fetched. A forecast reaches days ahead, so
-- the slot time alone cannot tell whether the crawler is still alive.
ALTER TABLE observations ADD COLUMN IF NOT EXISTS fetched_at
	TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE INDEX IF NOT EXISTS observations_latest_idx
	ON observations (region_id, observed_at DESC);

CREATE TABLE IF NOT EXISTS users (
	id            SERIAL PRIMARY KEY,
	username      TEXT NOT NULL UNIQUE CHECK (username = lower(username)),
	password_hash TEXT NOT NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Only a hash of the session token is stored, so a leaked database
-- does not hand out working sessions.
CREATE TABLE IF NOT EXISTS sessions (
	token_hash BYTEA PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sessions_expires_idx ON sessions (expires_at);

-- Admins manage other accounts. must_change is set after an admin
-- reset: the temporary password has to be replaced.
ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL
	DEFAULT 'user' CHECK (role IN ('user', 'admin'));
ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change BOOLEAN
	NOT NULL DEFAULT false;
