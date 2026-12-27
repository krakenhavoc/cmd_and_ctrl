// heldSeat.ts — what a page that is about to replace this browser's
// session has to know about the seat that session holds (#8869, #8870).
//
// A browser holds one session. A signed-in person can always return to a
// seat from Tables. A guest's seat is reachable only through the session
// itself, so replacing the session loses the seat. Join.svelte and
// Reclaim.svelte ask seatSituation before they offer to replace it.

import { fetchMyGames, type GameMeta } from "./api";
import { signedInUserID } from "./myGames";
import { LobbyApiError, type Session } from "./session";

/** The seat a live session is bound to. */
export interface BoundSeat {
  gameID: string;
  playerID: string;
  name: string;
}

/** boundSeat is the seat s holds; null for a spectator, an admin or a sign-in with no seat. */
export function boundSeat(s: Session | null, now: number = Date.now()): BoundSeat | null {
  if (!s || s.principal.role !== "player" || !(Date.parse(s.expiresAt) > now)) return null;
  const gameID = s.gameID ?? s.principal.game_id;
  const playerID = s.playerID ?? s.principal.player_id;
  if (!gameID || !playerID) return null;
  return { gameID, playerID, name: s.principal.name ?? "" };
}

type TableState = GameMeta["state"];

/**
 * What the server says about a bound seat. "gone": the table is deleted or
 * closed, or the seat was removed. "unknown": no usable answer, which is
 * never read as gone.
 */
export type SeatCheck =
  | { kind: "held"; table: string; state: TableState }
  | { kind: "gone" }
  | { kind: "unknown" };

/** How long a page waits before it treats the answer as unknown. */
export const LOOKUP_TIMEOUT_MS = 5000;

/**
 * checkSeat asks the seat's table whether the seat is still there. Plain
 * fetch, not authFetch: a 401 is the answer here (a removed seat's session
 * is refused), and must not sign the tab out.
 */
export async function checkSeat(token: string, seat: BoundSeat): Promise<SeatCheck> {
  try {
    const res = await fetch(`/games/${encodeURIComponent(seat.gameID)}`, {
      headers: { Accept: "application/json", Authorization: `Bearer ${token}` },
      credentials: "same-origin",
    });
    if (res.status === 401 || res.status === 404) return { kind: "gone" };
    if (!res.ok) return { kind: "unknown" };
    const g = (await res.json()) as GameMeta;
    if (!Array.isArray(g?.players)) return { kind: "unknown" };
    if (g.archived_at || !g.players.some((p) => p.player_id === seat.playerID)) {
      return { kind: "gone" };
    }
    return { kind: "held", table: g.name, state: g.state };
  } catch {
    return { kind: "unknown" };
  }
}

/** What lookUpSeat learned: the bound seat, and a signed-in person's way back to this table. */
export interface SeatLookup {
  seat: SeatCheck;
  /** Their seat here that this session is not bound to: GET /me/games' `rejoin` path. */
  rejoin: { path: string; state: TableState } | null;
}

const NOTHING_KNOWN: SeatLookup = { seat: { kind: "unknown" }, rejoin: null };

/** lookUpSeat fetches what seatSituation needs. Never throws; a slow answer is no answer. */
export async function lookUpSeat(s: Session | null, gameID: string): Promise<SeatLookup> {
  if (!s) return NOTHING_KNOWN;
  const bound = boundSeat(s);
  const ask = async (): Promise<SeatLookup> => {
    if (bound && (bound.gameID === gameID || signedInUserID(s) === null)) {
      return { seat: await checkSeat(s.token, bound), rejoin: null };
    }
    if (signedInUserID(s) === null) return NOTHING_KNOWN;
    const mine = await fetchMyGames().catch(() => []);
    const g = mine.find((m) => m.id === gameID);
    return { ...NOTHING_KNOWN, rejoin: g?.rejoin ? { path: g.rejoin, state: g.state } : null };
  };
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<SeatLookup>((resolve) => {
    timer = setTimeout(() => resolve(NOTHING_KNOWN), LOOKUP_TIMEOUT_MS);
  });
  try {
    return await Promise.race([ask(), late]);
  } finally {
    clearTimeout(timer);
  }
}

/** Where this browser stands towards a table whose link it has opened. */
export type SeatSituation =
  /** Nothing to lose here: offer the link's own action. */
  | { kind: "none" }
  /** Ask again when the lookup has answered; offer nothing yet. */
  | { kind: "checking" }
  /** The session is a seat at this table. */
  | { kind: "here"; name: string; href: string }
  /** A signed-in person's seat here, held through another session. */
  | { kind: "rejoin"; name: string; path: string; href: string }
  /** A guest's seat at another table, which the link's action would lose. */
  | { kind: "elsewhere"; name: string; table: string | null; href: string };

/** seatHash is the page a held seat is used from: Tables to choose a deck, then the board. */
export function seatHash(gameID: string, state: TableState | undefined): string {
  return state === "lobby" ? "#/lobby" : `#/games/${gameID}`;
}

/** seatSituation decides what the page says. `found` is null while lookUpSeat is out. */
export function seatSituation(
  s: Session | null,
  gameID: string,
  found: SeatLookup | null,
): SeatSituation {
  const signedIn = signedInUserID(s) !== null;
  const bound = boundSeat(s);
  const seat = found?.seat;
  const state = seat?.kind === "held" ? seat.state : undefined;

  if (bound?.gameID === gameID) {
    if (!seat) return { kind: "checking" };
    if (seat.kind === "gone") return { kind: "none" };
    return { kind: "here", name: bound.name, href: seatHash(gameID, state) };
  }
  if (signedIn) {
    if (!found) return { kind: "checking" };
    if (!found.rejoin) return { kind: "none" };
    return {
      kind: "rejoin",
      name: s?.principal.name ?? "",
      path: found.rejoin.path,
      href: seatHash(gameID, found.rejoin.state),
    };
  }
  if (!bound) return { kind: "none" };
  if (!seat) return { kind: "checking" };
  // An ended table's seat has nothing left to play.
  if (seat.kind === "gone" || state === "ended") return { kind: "none" };
  return {
    kind: "elsewhere",
    name: bound.name,
    table: seat.kind === "held" ? seat.table : null,
    href: seatHash(bound.gameID, state),
  };
}

/** isAlreadySeated is the server's refusal of a second seat (lobby.ErrAlreadySeated). */
export function isAlreadySeated(err: unknown): boolean {
  return (
    err instanceof LobbyApiError && err.status === 409 && /already hold a seat/.test(err.message)
  );
}

/**
 * ALREADY_SEATED is shown when that refusal comes and the page still can't
 * offer the seat: another tab of this browser took it after this one loaded.
 */
export const ALREADY_SEATED =
  "You already have a seat at this table. Reload this page to go back to it.";
