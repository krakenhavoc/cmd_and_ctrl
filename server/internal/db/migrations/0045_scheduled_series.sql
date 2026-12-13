-- Migration 0045: recurring scheduled tables and their regulars (ADR 0215
-- §10, slice 8 of #3321).
--
--   scheduled_series  one row per weekly or every-other-week series:
--     id, host_user_id  the series and its host
--     name, weekday, local_time, zone  the table's name, and when it
--       starts in the host's zone: weekday 0 (Sunday) to 6, local_time
--       "HH:MM", an IANA zone, so "Fridays at 19:30 New York" stays 19:30
--       across a daylight-saving change
--     every_weeks  1 or 2
--     players, length_minutes, options  what each occurrence is made with
--     created_at  Unix milliseconds
--     The row is deleted when the host ends the series, with its
--     regulars, and with the host's account.
--
--   series_regulars  a standing RSVP ("Every week"): put in at the front
--     of each new occurrence's list until it is withdrawn, its holder
--     misses two occurrences in a row, or the series ends.
--     missed  the no-shows in a row
--
--   scheduled_tables.series_id  the series an occurrence belongs to.
--
-- Additive: two new tables and a column, no backfill.

CREATE TABLE scheduled_series (
    id             TEXT PRIMARY KEY,
    host_user_id   TEXT NOT NULL REFERENCES users(id),
    name           TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    weekday        INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    local_time     TEXT NOT NULL,
    zone           TEXT NOT NULL,
    every_weeks    INTEGER NOT NULL CHECK (every_weeks IN (1, 2)),
    players        INTEGER NOT NULL CHECK (players BETWEEN 2 AND 4),
    length_minutes INTEGER NOT NULL CHECK (length_minutes IN (120, 180, 240)),
    options        TEXT NOT NULL DEFAULT '{}',
    created_at     INTEGER NOT NULL
);
CREATE INDEX scheduled_series_host ON scheduled_series(host_user_id);

CREATE TABLE series_regulars (
    series_id  TEXT NOT NULL REFERENCES scheduled_series(id) ON DELETE CASCADE,
    user_id    TEXT NOT NULL REFERENCES users(id),
    missed     INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (series_id, user_id)
);
CREATE INDEX series_regulars_user ON series_regulars(user_id);

ALTER TABLE scheduled_tables ADD COLUMN series_id TEXT;
