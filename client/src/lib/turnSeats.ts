// turnSeats.ts: whose turn and whose priority the board marks.
//
// "Is it this player's turn" has one answer, isActivePlayer, and every
// check goes through it (#9322). `turn.active_seat` alone is not it: at a
// table with shared team turns both teammates are active players (CR
// 805.4a, ADR 0248 §7) and it names only the first. The server sends
// `turn.active_team` at those tables and nowhere else, so an Emperor
// table, which has teams but separate turns (CR 809.4), reads as a
// free-for-all does.
//
// Read `turn.active_seat` itself only for the seat: turn order, the
// colour of a turn.
//
// A view always carries a turn, so before the start it names the first
// seat and after the end the last seat to act. Neither is acting (#8829,
// #8830).

import type { GameView, PlayerView } from "./protocol";
import { activeTeamSeats } from "./teams";

/** What these read of a view: its turn and its seats. */
type TurnOf = Pick<GameView, "turn" | "seats">;

/** The active players, in seat order: one seat, or a team's two. */
export function activePlayers(view: TurnOf | null | undefined): PlayerView[] {
  const turn = view?.turn;
  if (!view || !turn) return [];
  const team = activeTeamSeats(turn.active_team, view.seats ?? []);
  if (team.length) return team;
  const seat = view.seats?.[turn.active_seat ?? -1];
  return seat ? [seat] : [];
}

/** Whether `playerID` is an active player: whether it is their turn. */
export function isActivePlayer(
  view: TurnOf | null | undefined,
  playerID: string | null | undefined,
): boolean {
  return !!playerID && activePlayers(view).some((p) => p.id === playerID);
}

/**
 * attackDeclaringSeatID is whose attackers are being declared: the active
 * player or, on a team, whichever of them holds priority (CR 805.10b, the
 * server's attackDeclaringPlayerLocked).
 */
export function attackDeclaringSeatID(view: TurnOf | null | undefined): string | null {
  const turn = view?.turn;
  if (!view || !turn) return null;
  const holder = view.seats?.[turn.priority_holder ?? -1]?.id;
  if (holder && isActivePlayer(view, holder)) return holder;
  return view.seats?.[turn.active_seat ?? -1]?.id ?? null;
}

/** The seats marked as taking the turn; none before the game starts. */
export function activeSeatIDs(view: GameView): ReadonlySet<string> {
  return new Set(view.state === "lobby" ? [] : activePlayers(view).map((p) => p.id));
}

/** The seat that holds priority, or null when no game is in play. */
export function prioritySeatID(view: GameView): string | null {
  if (view.state !== "active") return null;
  return view.seats[view.turn.priority_holder]?.id ?? null;
}
