CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE IF NOT EXISTS profiles (
    id              UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    username        CITEXT UNIQUE,
    avatar_url      TEXT,
    mmr_rating      INTEGER NOT NULL DEFAULT 1500,
    mmr_deviation   INTEGER NOT NULL DEFAULT 350,
    mmr_volatility  REAL NOT NULL DEFAULT 0.06,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
