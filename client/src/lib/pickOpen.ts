// pickOpen — "is the viewer in the middle of choosing something for a
// move they have not sent yet?" (#9315).
//
// Smart auto-pass reads it as one of its hard blocks (autopassDecision.ts
// rule 1). Until it did, the countdown on an opponent's spell ran on under
// "Click a creature to target Giant Growth" and passed, and the server then
// refused the cast.
//
// Every picker the player opens is a `flow` request in the action dock
// (dock.ts): targets, X, modes, faces, every cost and mana sheet, the
// refused-for-mana prompt, a combat selection. A new one counts without a
// line here. Three menus that start a move are not dock requests, and each
// has a store: a card's ability popover, its mana source picker, and its
// right-click menu.
//
// Not counted here: a `choice` (the game's question; hasPendingChoice holds for
// it), a `step` row (optional, and the dock keeps `next` beside it), and
// anything only read, such as Settings or a graveyard.

import type { DockRequest } from "./dock";

/** pickOpen reads the dock's open requests and the values of those menus' stores. */
export function pickOpen(requests: readonly DockRequest[], ...menus: unknown[]): boolean {
  return requests.some((r) => r.rank === "flow") || menus.some(Boolean);
}

/**
 * How long an automatic pass waits once a pick is cancelled. The countdown
 * the pick stopped may have had a tenth of a second left, and the player
 * who cancelled is looking at the board, so they get a whole one: Normal
 * pace's stack hold, whatever the table's pace.
 */
export const PICK_RESUME_MS = 2000;

/** The pick auto-pass last waited for. */
export interface PickMark {
  // The frame it was last open on, and how many actions had been sent then.
  seq: number;
  sent: number;
  // When it closed; null while it is open.
  closedAt: number | null;
}

export interface PickFrame {
  open: boolean;
  seq: number;
  sent: number;
  now: number;
  // The hold toggle is on: the player pressed `wait` on the countdown, or
  // had armed it for the cast they were picking for.
  held: boolean;
}

/** notePick folds the present moment into the mark. Pure; the caller keeps it. */
export function notePick(mark: PickMark | null, f: PickFrame): PickMark | null {
  if (f.open) {
    if (mark && mark.closedAt === null && mark.seq === f.seq) return mark;
    return { seq: f.seq, sent: f.sent, closedAt: null };
  }
  if (!mark) return null;
  // The pick ended in an action: the next frame is a new decision.
  if (f.sent !== mark.sent) return f.seq === mark.seq ? mark : null;
  if (mark.closedAt === null) return { ...mark, closedAt: f.now };
  if (!f.held && f.now - mark.closedAt >= PICK_RESUME_MS) return null;
  return mark;
}

/**
 * pickWaitMs is how much longer an automatic pass waits because of a pick
 * that has closed. Infinity is "not on this frame": the pick's action has
 * left and the server has not answered (or refused it, and the window is
 * the player's), or the player asked to hold.
 */
export function pickWaitMs(mark: PickMark | null, f: PickFrame): number {
  if (!mark) return 0;
  if (f.sent !== mark.sent || f.held) return Infinity;
  return Math.max(0, (mark.closedAt ?? f.now) + PICK_RESUME_MS - f.now);
}
