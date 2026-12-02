/**
 * specialActionMorphCosts.ts — three more turn-face-up picks (S82).
 *
 * CR 702.37e: turning a face-down permanent up means paying its morph cost.
 * Gathan Raiders' is "Discard a card": the row lists the hand cards as
 * `discard_options` and the payload names one as `discard_id`. Fathom Seer's
 * is "Return two Islands you control to their owner's hand": the row lists
 * them as `return_options` with `return_count`, and the payload names them as
 * `return_ids`. CR 708.11: Vesuvan Shapeshifter's "As this creature ... is
 * turned face up, you may choose another creature on the battlefield" is
 * chosen as the action is taken: the row lists `copy_options`, the player
 * picks one or none, and the payload names it as `copy_id`.
 */

import type { CardView, GameView, SpecialActionView } from "./protocol";

/** The card and the row a `special_action` payload is about, when it needs a pick. */
export interface SpecialActionCostRow {
  card: CardView;
  row: SpecialActionView;
}

function rowFor(view: GameView, params: unknown): SpecialActionCostRow | null {
  if (!params || typeof params !== "object") return null;
  const p = params as Record<string, unknown>;
  if (typeof p.card_id !== "string") return null;
  const card = (view.battlefield?.cards ?? []).find((c) => c.instance_id === p.card_id);
  const row = card?.special_actions?.find(
    (sa) =>
      sa.kind === p.kind &&
      (sa.route ?? undefined) === (p.route ?? undefined) &&
      (sa.door ?? undefined) === (p.door ?? undefined),
  );
  return card && row ? { card, row } : null;
}

function has(params: unknown, key: string): boolean {
  return (params as Record<string, unknown> | null)?.[key] !== undefined;
}

/**
 * specialActionNeedsDiscard finds the row a payload names when its morph cost
 * is a discard and the payload names no card yet, or null.
 */
export function specialActionNeedsDiscard(
  view: GameView,
  params: unknown,
): SpecialActionCostRow | null {
  if (has(params, "discard_id")) return null;
  const found = rowFor(view, params);
  return found && found.row.discard_options?.length ? found : null;
}

/**
 * specialActionNeedsReturn finds the row a payload names when its morph cost
 * returns permanents and the payload names none yet, or null.
 */
export function specialActionNeedsReturn(
  view: GameView,
  params: unknown,
): SpecialActionCostRow | null {
  if (has(params, "return_ids")) return null;
  const found = rowFor(view, params);
  return found && (found.row.return_count ?? 0) > 0 && found.row.return_options?.length
    ? found
    : null;
}

/**
 * specialActionNeedsCopy finds the row a payload names when the card may
 * become a copy as it turns face up, the payload has not answered, and some
 * creature is there to pick, or null.
 */
export function specialActionNeedsCopy(
  view: GameView,
  params: unknown,
): SpecialActionCostRow | null {
  if (has(params, "copy_id")) return null;
  const found = rowFor(view, params);
  return found && found.row.copy_options?.length ? found : null;
}

/** handCards is the viewer's hand cards with these IDs, in hand order. */
export function handCards(
  view: GameView,
  viewerID: string | null | undefined,
  ids: string[],
): CardView[] {
  if (!viewerID) return [];
  const want = new Set(ids);
  const me = view.seats.find((s) => s.id === viewerID);
  return (me?.hand.cards ?? []).filter((c) => want.has(c.instance_id));
}

/** withDiscard is the payload naming the card discarded. */
export function withDiscard(params: unknown, id: string): Record<string, unknown> {
  return { ...(params as Record<string, unknown>), discard_id: id };
}

/** withReturn is the payload naming the permanents returned. */
export function withReturn(params: unknown, ids: string[]): Record<string, unknown> {
  return { ...(params as Record<string, unknown>), return_ids: [...ids] };
}

/**
 * withCopy is the payload naming the creature copied. "None" is sent as an
 * empty string, so the picker does not open again; the server reads it as no
 * choice.
 */
export function withCopy(params: unknown, id: string | null): Record<string, unknown> {
  return { ...(params as Record<string, unknown>), copy_id: id ?? "" };
}
