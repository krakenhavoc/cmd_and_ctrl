-- Migration 0049: seats a host saves for friends on a scheduled table
-- (ADR 0215 slice 9 and owner decision 16, with ADR 0213 §8; #3321).
--
--   scheduled_saved  one row per seat a host saved for a friend on a plan
--                    still waiting for its doors: the plan, the friend's
--                    account and when the seat was saved. A saved seat
--                    counts as taken, ahead of every reservation made
--                    after it. The friend confirms it with Reserve (the
--                    row goes and a reservation takes its place, dated
--                    when the seat was saved) or declines it with Leave
--                    (the row goes and the seat passes down the list).
--                    The host can take it back. At doors-open every row
--                    left on the plan goes, unanswered. Deleting the plan
--                    deletes its rows by cascade; deleting either
--                    person's account deletes the plan or the row, and a
--                    block or an unfriend between the two drops it.
--
-- It holds no Discord id and no free text. Every *_at column is Unix
-- MILLISECONDS (UTC), matching 0002.
--
-- Additive: one new table, no backfill. Rolling back: an older binary
-- refuses this schema (ErrSchemaTooNew). The table can be dropped by
-- hand; see docs/environments.md.

CREATE TABLE scheduled_saved (
    schedule_id TEXT NOT NULL REFERENCES scheduled_tables(id) ON DELETE CASCADE,
    user_id     TEXT NOT NULL REFERENCES users(id),
    created_at  INTEGER NOT NULL,
    PRIMARY KEY (schedule_id, user_id)
);
CREATE INDEX scheduled_saved_user ON scheduled_saved(user_id);
