import { andList } from "./gameOutcome";
import { closedReasonLabel } from "./idleClose";
import { L } from "./labels";
import type { Session } from "./session";

// myGames.ts is the pure half of "My games" (ADR 0051 decision 4, S34
// sub-PR 4): the wire shape of GET /me/games, who counts as signed in,
// when the in-game "Link Discord" entry is offered, and the labels the
// MyGames route renders. No DOM and no fetch, so all of it is unit-
// tested in the node environment (myGames.test.ts).

// MySeat mirrors lobby.MySeat: another seat at the table.
export interface MySeat {
  seat: number;
  name: string;
  bot?: boolean;
  /** Held by one of your friends now (ADR 0213 §9). Absent otherwise. */
  friend?: boolean;
}

// MyGame mirrors lobby.MyGame, one entry of GET /me/games. Every time
// is Unix MILLISECONDS (the games table's unit), and a time that has
// not happened is null. `rejoin` is present only while the table is
// still open; it is the path to POST for a fresh seat session.
export interface MyGame {
  id: string;
  name: string;
  state: "lobby" | "active" | "ended";
  seat: number;
  winner_seat: number | null;
  /**
   * Every winning seat of a game several players won at once (a team's
   * win, #9022), whose winner_seat is null. Absent otherwise, and from an
   * older server.
   */
  winner_seats?: number[];
  /**
   * "win" or "draw" for an ended game with a recorded result; absent when
   * unknown. An idle-closed table the server has unloaded reads "ended"
   * without one.
   */
  outcome?: string;
  created_at: number;
  started_at: number | null;
  ended_at: number | null;
  archived_at: number | null;
  /**
   * Why the server closed the table for being idle (ADR 0211 owner
   * decision 4): "idle_lobby", "idle_game" or "idle_bots". Absent for an
   * open table and an admin's archive.
   */
  closed_reason?: string;
  others: MySeat[];
  rejoin?: string;
}

// The server spells "no user" as the nil uuid on a guest's principal
// (uuid.UUID has no omitempty), and leaves it out entirely on a
// deployment with no database. Both mean the same thing.
const NIL_UUID = "00000000-0000-0000-0000-000000000000";

// signedInUserID returns the session's user id when it belongs to a
// signed-in person: an identity session, or a player or spectator
// session minted from one (a signed-in spectator keeps their user, ADR
// 0110 §1 item 2, mirroring the server's signedInUser). Admin and guest
// sessions return null, and so does a missing session. This is the gate
// for every "My games" link.
export function signedInUserID(s: Session | null | undefined): string | null {
  if (!s) return null;
  const { role, user_id: id } = s.principal;
  if (!id || id === NIL_UUID) return null;
  if (role !== "identified" && role !== "player" && role !== "spectator") return null;
  return id;
}

// canJoinByCode reports whether this session may join a table by code
// as a signed-in person: a Discord sign-in that has not claimed a seat
// yet (with or without a user database behind it), or any session that
// carries a user (ADR 0110 §1 item 3). The server's POST /join seats
// such a session as its Discord identity, so a signed-in player at one
// table can paste the code for the next. A guest seat, a guest
// spectator and the admin token cannot (the server answers 409).
//
// It is no longer a routing exemption (ADR 0112 §1 item 1): every
// session on #/login goes to the Lobby, whose "Join a table" card asks
// this (lib/signedInHome.ts's joinBoxFor).
export function canJoinByCode(s: Session | null | undefined): boolean {
  if (!s) return false;
  return s.principal.role === "identified" || signedInUserID(s) !== null;
}

// canLinkDiscord decides whether the in-game menu offers "Link
// Discord": a seated human player on a server with Discord configured.
// A guest's seat is the case the feature exists for (ADR 0051: a guest
// at a live table can sign in and become that seat's user); a Discord
// seat may relink to another account. Admins, spectators and bot seats
// have no seat of their own to link. Neither has a practice table
// (#8941): leaving its page for Discord ends the game and its session,
// so there is no seat left to come back to.
export function canLinkDiscord(opts: {
  role: Session["principal"]["role"] | undefined;
  discordEnabled: boolean;
  isBotSeat: boolean;
  practice: boolean;
}): boolean {
  return opts.discordEnabled && opts.role === "player" && !opts.isBotSeat && !opts.practice;
}

// linkDiscordLabel is the menu entry's text: "Link Discord" for a guest
// seat, and a relink for a seat that already carries an account.
export function linkDiscordLabel(seatHasDiscord: boolean): string {
  return seatHasDiscord ? "Link a different Discord account" : L.linkDiscord;
}

export type MyGameTone = "lobby" | "live" | "won" | "ended" | "archived";

// hasResult: the game was played to an end the server recorded, a win or
// a draw. "ended" alone does not say so: a table archived in the middle of
// a game also reads "ended" once the server has let it go.
export function hasResult(g: MyGame): boolean {
  return g.state === "ended" && (g.winner_seat != null || Boolean(g.outcome));
}

// myGameStatus is the chip on one row. A finished game keeps its result
// after its table is archived (#8875). A table archived without one reads
// as archived, whatever it was doing, and one the server closed for being
// idle says why (ADR 0211 owner decision 4).
export function myGameStatus(g: MyGame): { label: string; tone: MyGameTone } {
  if (g.archived_at != null && !hasResult(g)) {
    return { label: closedReasonLabel(g.closed_reason) ?? "archived", tone: "archived" };
  }
  switch (g.state) {
    case "lobby":
      return { label: "in the lobby", tone: "lobby" };
    case "active":
      return { label: "in progress", tone: "live" };
    default: {
      if (g.outcome === "draw") return { label: "draw", tone: "ended" };
      const winners = g.winner_seat != null ? [g.winner_seat] : (g.winner_seats ?? []);
      if (winners.includes(g.seat)) return { label: "you won", tone: "won" };
      const names = [...(g.others ?? [])]
        .sort((a, b) => a.seat - b.seat)
        .filter((o) => winners.includes(o.seat) && o.name.trim() !== "")
        .map((o) => o.name);
      return { label: names.length > 0 ? `${andList(names)} won` : "ended", tone: "ended" };
    }
  }
}

// othersLabel names the rest of the table in seat order: "with Bob,
// Carol and Ghoul (bot)". A table nobody else sat at says so.
export function othersLabel(g: MyGame): string {
  const names = [...g.others]
    .sort((a, b) => a.seat - b.seat)
    .map((o) => (o.bot ? `${o.name} (bot)` : o.name))
    .filter((n) => n.trim() !== "");
  if (names.length === 0) return "nobody else yet";
  if (names.length === 1) return `with ${names[0]}`;
  return `with ${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

const DAY_MS = 24 * 60 * 60 * 1000;

// playedWhen is the row's date: the most recent thing that happened to
// the table (ended, else started, else created), relative while it is
// recent and a plain date after a week.
export function playedWhen(g: MyGame, now: number = Date.now()): string {
  return relativeDay(g.ended_at ?? g.started_at ?? g.created_at, now);
}

// relativeDay is a date in Unix milliseconds as a list shows it:
// "today", "yesterday", "3 days ago", then a plain date after a week.
export function relativeDay(at: number, now: number = Date.now()): string {
  const startOfToday = new Date(now);
  startOfToday.setHours(0, 0, 0, 0);
  const today = startOfToday.getTime();
  if (at >= today) return "today";
  if (at >= today - DAY_MS) return "yesterday";
  const days = Math.ceil((today - at) / DAY_MS);
  if (days < 7) return `${days} days ago`;
  return new Date(at).toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

// sortMyGames is newest first by creation, the order the server
// already sends, re-applied so the page never depends on it.
export function sortMyGames(games: MyGame[]): MyGame[] {
  return [...games].sort((a, b) => b.created_at - a.created_at || a.id.localeCompare(b.id));
}
