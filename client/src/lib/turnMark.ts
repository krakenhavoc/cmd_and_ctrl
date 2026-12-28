// turnMark.ts — which turn a dock control was pressed in.
//
// End turn (#9316) runs for the rest of one turn, and Skip to my turn
// pressed in your own first main phase (#9321) must not switch off in
// that same one. Both remember the turn they were pressed in and compare
// it with the frame's, so nothing has to watch for the turn ending: once
// the frame is on another turn, the mark no longer matches. An
// opponent's undo back across the end of the turn makes it match again,
// which is right: the turn is being played out again.
//
// The game's id is part of the mark because a rematch counts its turns
// from the start. So does the next game of a match, which keeps the id:
// Game.svelte drops End turn's mark there.

import type { GameView } from "./protocol";

export interface TurnMark {
  game: string;
  // TurnView.seq, the turn's own number (an extra turn has its own).
  seq: number;
}

/** markTurn is the turn the frame is in, or null when it is in none. */
export function markTurn(view: GameView | null | undefined): TurnMark | null {
  return view?.turn ? { game: view.id, seq: view.turn.seq } : null;
}

/** inMarkedTurn reports whether the frame is still in the marked turn. */
export function inMarkedTurn(
  mark: TurnMark | null | undefined,
  view: GameView | null | undefined,
): boolean {
  return !!mark && !!view?.turn && view.id === mark.game && view.turn.seq === mark.seq;
}
