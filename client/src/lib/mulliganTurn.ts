import type { LegalMoveView, PlayerView } from "./protocol";

// Mulligan decisions go in turn order (CR 103.5, #2237): the server
// marks the one seat whose turn it is with `mulligan_turn`, and refuses a
// keep or mulligan from any other seat.

type MulliganSeat = Pick<PlayerView, "name" | "eliminated" | "hand_kept" | "mulligan_turn">;

/** The seat deciding now, or null when none is (no window, or all done). */
export function mulliganDecider<T extends MulliganSeat>(seats: T[]): T | null {
  return seats.find((s) => s.mulligan_turn === true && !s.eliminated && !s.hand_kept) ?? null;
}

/** What a seat that is not deciding is told: "Waiting for X to decide". */
export function mulliganWaitingText(
  seats: MulliganSeat[],
  viewerIsDeciding: boolean,
): string | null {
  if (viewerIsDeciding) return null;
  const who = mulliganDecider(seats);
  return who ? `Waiting for ${who.name} to decide` : null;
}

// The London mulligan (CR 103.5, ADR 0168): a mulligan draws seven, and
// a keep puts `mulligan_bottom` cards on the bottom of the library. The
// first mulligan of a game that began with more than two players is free
// (CR 103.5c), and a table's free-mulligans house rule can give more
// (#3387). A free mulligan adds nothing to the count.

function cards(n: number): string {
  return n === 1 ? "1 card" : `${n} cards`;
}

/** What keeping costs now, or null when it costs nothing. */
export function keepCostText(bottom: number): string | null {
  return bottom > 0
    ? `Keep: put ${cards(bottom)} from this hand on the bottom of your library.`
    : null;
}

/**
 * How many of a seat's mulligans are free at this table: the rules'
 * one in a game of three or more (CR 103.5c), or the table's setting
 * when it gives more. Unlimited (-1) is Infinity. Mirrors the engine's
 * freeMulligansLocked.
 */
export function freeMulliganCount(seatCount: number, setting: number | undefined): number {
  if (setting === -1) return Infinity;
  return Math.max(seatCount > 2 ? 1 : 0, setting ?? 0);
}

/** How many cards one more mulligan would have the seat bottom at keep. */
export function nextMulliganBottom(taken: number, bottomNow: number, free: number): number {
  return taken < free ? 0 : bottomNow + 1;
}

/** What one more mulligan costs, said under its button. */
export function mulliganCostText(taken: number, bottomNow: number, free: number): string {
  const next = nextMulliganBottom(taken, bottomNow, free);
  if (next === 0) {
    if (free === Infinity) {
      return "Mulligan: mulligans are free at this table. Shuffle this hand away and draw 7.";
    }
    if (free === 1) {
      return "Mulligan: your first mulligan is free. Shuffle this hand away and draw 7.";
    }
    const left = free - taken;
    return `Mulligan: free (${left === 1 ? "1 free mulligan" : `${left} free mulligans`} left). Shuffle this hand away and draw 7.`;
  }
  return `Mulligan: shuffle this hand away, draw 7, then put ${cards(next)} on the bottom when you keep.`;
}

// Serum Powder (#6126, ADR 0168 amendment 2026-12-02): "any time you
// could mulligan … you may exile all the cards from your hand, then draw
// that many cards". The server offers it as a third mulligan-window move
// in the deciding seat's own legal_moves, and only while it is legal, so
// the dock draws its button exactly when this finds one.
export const MULLIGAN_EXILE_HAND = "mulligan_exile_hand";

/** The viewer's Serum Powder move, or null when none is legal now. */
export function mulliganExileHandMove(
  moves: readonly LegalMoveView[] | undefined,
): LegalMoveView | null {
  return moves?.find((m) => m.type === MULLIGAN_EXILE_HAND && m.kind === "mulligan") ?? null;
}

// No-Regrets Egret (S9-13): "any time you could mulligan … you may reveal
// [it]. If you do, look at the top two cards of your library". Offered,
// like Serum Powder's, as a mulligan-window move in the deciding seat's
// own legal_moves, only while the look would show something new.
export const MULLIGAN_REVEAL_LOOK = "mulligan_reveal_look";

/** The viewer's No-Regrets Egret move, or null when none is legal now. */
export function mulliganRevealLookMove(
  moves: readonly LegalMoveView[] | undefined,
): LegalMoveView | null {
  return moves?.find((m) => m.type === MULLIGAN_REVEAL_LOOK && m.kind === "mulligan") ?? null;
}

/**
 * The names of the cards on top of the viewer's own library that the
 * viewer knows, top first, stopping at the first card it does not know.
 * A library zone lists its top card last; a card the viewer has not seen
 * arrives without a name.
 */
export function knownLibraryTopNames(
  cards: readonly { name?: string }[] | undefined,
): string[] {
  const out: string[] = [];
  if (!cards) return out;
  for (let i = cards.length - 1; i >= 0; i--) {
    const name = cards[i]?.name;
    if (!name) break;
    out.push(name);
  }
  return out;
}
