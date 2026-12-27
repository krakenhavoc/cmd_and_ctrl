// turnSeats.ts: whose turn and whose priority the board marks.
//
// A view always carries a turn, so before the start it names the first
// seat and after the end the last seat to act. Neither is acting (#8829,
// #8830).

import type { GameView } from "./protocol";

/** The seat whose turn it is, or null before the game starts. */
export function activeSeatID(view: GameView): string | null {
  if (view.state === "lobby") return null;
  return view.seats[view.turn.active_seat]?.id ?? null;
}

/** The seat that holds priority, or null when no game is in play. */
export function prioritySeatID(view: GameView): string | null {
  if (view.state !== "active") return null;
  return view.seats[view.turn.priority_holder]?.id ?? null;
}
