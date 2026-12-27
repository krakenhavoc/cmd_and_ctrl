// guestSeat.ts — what the pages outside the table may offer a guest seat
// (#8942, ADR 0112 §3's 2026-12-27 note): Link Discord, the one way a
// guest keeps their game, and whether signing out loses something.
//
// A guest is never offered a plain sign-in: it replaces the browser's
// session, and the seat is gone. Linking attaches the account to the
// seat they hold (GET /auth/discord/link), in any game state.

import { discordLinkHref, type GameMeta } from "./api";
import { canLinkDiscord, signedInUserID } from "./myGames";
import { isPracticeGame } from "./practiceTable";
import type { Session } from "./session";

/**
 * The guest's own table as the server describes it. undefined: not known
 * (not read yet, or the read failed). null: the server has no such table.
 */
export type GuestTable = GameMeta | null | undefined;

/** The table a guest seat (a player with no account) is at, or null. */
export function guestSeatGame(s: Session | null | undefined): string | null {
  if (!s || s.principal.role !== "player" || signedInUserID(s) !== null) return null;
  return s.gameID || null;
}

/**
 * The Link Discord address for this guest's seat, or null where the
 * server would refuse it: no Discord sign-in here, no guest seat, a
 * practice table, an archived or closed table, a table the server no
 * longer has, a bot's or an agent's seat, or a seat already linked.
 */
export function guestLinkHref(
  s: Session | null | undefined,
  discordEnabled: boolean,
  table: GuestTable,
): string | null {
  const gameID = guestSeatGame(s);
  if (!s || gameID === null || !table || table.id !== gameID || table.archived_at) return null;
  const playerID = s.playerID ?? s.principal.player_id;
  const seat = (table.players ?? []).find((p) => p.player_id === playerID);
  if (!seat || seat.is_agent || seat.discord_id) return null;
  const ok = canLinkDiscord({
    role: s.principal.role,
    discordEnabled,
    isBotSeat: Boolean(seat.is_bot),
    practice: Boolean(table.practice) || isPracticeGame(gameID),
  });
  return ok ? discordLinkHref(gameID) : null;
}

/**
 * Whether signing out loses a guest's seat for good, so it asks first.
 * Not for a practice game, a table that is closed or gone, or a draft
 * match in play, whose seat the draft's page hands out again. An unknown
 * table asks: a needless question costs less than a lost game.
 */
export function signOutLosesSeat(s: Session | null | undefined, table: GuestTable): boolean {
  const gameID = guestSeatGame(s);
  if (gameID === null || isPracticeGame(gameID) || table === null) return false;
  if (table === undefined) return true;
  if (table.practice || table.archived_at) return false;
  return !(table.draft_id && table.state !== "ended");
}
