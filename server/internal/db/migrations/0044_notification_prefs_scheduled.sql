-- Migration 0044: the fourth DM notification switch, Scheduled games
-- (ADR 0215 §9, slice 6 of #3321).
--
--   notification_prefs.scheduled  1 when the person asked for a Discord
--     direct message about the scheduled tables they reserved: a seat,
--     off the waitlist, doors open, moved, cancelled. Off by default, as
--     the other three. Kept and deleted with the row.
--
-- Additive: one column with a default, no backfill.

ALTER TABLE notification_prefs ADD COLUMN scheduled INTEGER NOT NULL DEFAULT 0 CHECK (scheduled IN (0, 1));
