-- Migration 0040: a scheduled table's Discord Scheduled Event moves to
-- its table at doors-open (ADR 0215 §4, slice 4 of #3321).
--
--   games.discord_event_id  the Discord Scheduled Event a scheduled
--     table's plan made, copied onto the table when its doors open, so
--     the game's end can complete the event after the plan's row is
--     swept. NULL for every other table, and once the event is
--     completed or cancelled. An id in the community server; it names
--     no one.
--
-- scheduled_tables.discord_event_id has been there since 0034 and is
-- filled from this slice on.

ALTER TABLE games ADD COLUMN discord_event_id TEXT;
