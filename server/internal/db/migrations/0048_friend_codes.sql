-- Migration 0048: a person's friend link (ADR 0213 §2 and §10, slice 7
-- of #3313).
--
--   friend_codes  one row per person who made a friend link: the SHA-256
--                 of the link's token (never the token itself, which is
--                 shown once when it is made) and when they made it.
--                 Anyone the person gives the link to can send them a
--                 friend request without having shared a table. Kept
--                 until the person makes a new link (which replaces the
--                 row) or turns it off, or deletes their account.
--
-- Additive: one new table, no backfill. Rolling back: an older binary
-- refuses this schema (ErrSchemaTooNew). The table can be dropped by
-- hand; see docs/environments.md.

CREATE TABLE friend_codes (
    user_id    TEXT PRIMARY KEY REFERENCES users(id),
    code_hash  TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
);
