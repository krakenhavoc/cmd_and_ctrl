-- Migration 0046: friends join or watch, and the fourth DM switch (ADR
-- 0213 §8 and §10, slice 5 of #3313).
--
--   games.friends_join   1 when the host has turned on "Friends of the
--                        players can join": a friend of someone seated
--                        may take an empty seat from that person's
--                        presence while the table is in the lobby. 0
--                        (the default) leaves the table invite-only.
--   games.friends_watch  1 when the host has turned on "Friends of the
--                        players can watch": a friend of someone seated
--                        may watch from that person's presence. 0 (the
--                        default) answers with Ask to watch instead.
--   notification_prefs.friends
--                        the fourth Discord DM switch, "Friend requests
--                        and invites" (ADR 0162 §5 gains it): 1 sends a
--                        DM, while the person is away, when someone asks
--                        to be their friend, invites them to a table, or
--                        asks to join or watch them. Off by default.
--
-- The two games columns are the table's settings and name nobody. The
-- notification switch is the person's, and goes with the rest of their
-- notification_prefs row when the account is deleted.
--
-- Additive: three defaulted columns, no backfill. Rolling back: an
-- older binary refuses this schema (ErrSchemaTooNew). The columns can
-- be dropped by hand; see docs/environments.md.

ALTER TABLE games ADD COLUMN friends_join INTEGER NOT NULL DEFAULT 0
    CHECK (friends_join IN (0, 1));
ALTER TABLE games ADD COLUMN friends_watch INTEGER NOT NULL DEFAULT 0
    CHECK (friends_watch IN (0, 1));
ALTER TABLE notification_prefs ADD COLUMN friends INTEGER NOT NULL DEFAULT 0
    CHECK (friends IN (0, 1));
