-- Migration 0050: a scheduled table remembers its last move (ADR 0215's
-- amendment of 2026-12-27, #8877).
--
--   scheduled_tables.moved_at    when the start was last changed, NULL for
--                                a plan that never moved, or that moved
--                                straight back to the start it had before.
--   scheduled_tables.moved_from  the start it had before that change, NULL
--                                with moved_at.
--
-- The site compares moved_at with when a person reserved, or when a seat
-- was saved for them, to say "Time changed" to the people who said yes to
-- the old time. Both are facts about the table: whether anyone has seen
-- the note is not stored. They go with the plan.
--
-- Both are Unix MILLISECONDS (UTC), matching 0002.
--
-- Additive: two nullable columns, no backfill, so a plan moved before
-- this migration has no note. Rolling back: an older binary refuses this
-- schema (ErrSchemaTooNew). The columns can be dropped by hand; see
-- docs/environments.md.

ALTER TABLE scheduled_tables ADD COLUMN moved_at INTEGER;
ALTER TABLE scheduled_tables ADD COLUMN moved_from INTEGER;
