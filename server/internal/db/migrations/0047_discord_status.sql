-- Migration 0047: the Discord status switch (ADR 0213 §7 and §10, slice
-- 6 of #3313).
--
--   social_prefs.discord_status
--                    1 when the person turned on "Show my Discord status":
--                    the bot then forwards their status in the CMD &
--                    CTRL Discord server (online, idle, do not disturb or
--                    offline) and the name of a game they are Playing,
--                    and the people their presence setting allows see it.
--                    0 (the default) forwards nothing about them. The
--                    status itself is held in the server's memory for at
--                    most 15 minutes and is never written down.
--
-- The column is the person's, and goes with the rest of their
-- social_prefs row when the account is deleted.
--
-- Additive: one defaulted column, no backfill. Rolling back: an older
-- binary refuses this schema (ErrSchemaTooNew). The column can be
-- dropped by hand; see docs/environments.md.

ALTER TABLE social_prefs ADD COLUMN discord_status INTEGER NOT NULL DEFAULT 0
    CHECK (discord_status IN (0, 1));
