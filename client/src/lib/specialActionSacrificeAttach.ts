/**
 * specialActionSacrificeAttach.ts — Gift of Doom's turn face up (S82).
 *
 * CR 702.37e: turning a face-down permanent up means paying its morph cost,
 * and Gift of Doom's is "Sacrifice another creature": the server lists the
 * creatures that can pay it on the row as `sacrifice_options`, and the
 * payload names one as `sacrifice_id`. CR 708.11: its "As this Aura is
 * turned face up, you may attach it to a creature" is chosen as the action
 * is taken: the row lists the hosts as `attach_options`, the player picks
 * one or none, and the payload names it as `attach_id`. The creature being
 * sacrificed is never a host.
 */

import type { CardView, GameView, SpecialActionView } from "./protocol";

/** The card and the row a `special_action` payload is about, when it needs a pick. */
export interface SpecialActionMorphRow {
  card: CardView;
  row: SpecialActionView;
}

function rowFor(view: GameView, p: Record<string, unknown>): SpecialActionMorphRow | null {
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

/**
 * specialActionNeedsSacrifice finds the row a `special_action` payload names
 * when its morph cost is a sacrifice and the payload names none yet, or null.
 */
export function specialActionNeedsSacrifice(
  view: GameView,
  params: unknown,
): SpecialActionMorphRow | null {
  if (!params || typeof params !== "object") return null;
  const p = params as Record<string, unknown>;
  if (p.sacrifice_id !== undefined) return null;
  const found = rowFor(view, p);
  return found && found.row.sacrifice_options?.length ? found : null;
}

/**
 * attachOptionIDs is the hosts the row offers, without the creature the
 * payload sacrifices.
 */
export function attachOptionIDs(row: SpecialActionView, params: unknown): string[] {
  const sacrificed = (params as Record<string, unknown> | null)?.sacrifice_id;
  return (row.attach_options ?? []).filter((id) => id !== sacrificed);
}

/**
 * specialActionNeedsAttach finds the row a `special_action` payload names
 * when it may attach the card as it turns face up, the payload has not
 * answered, and some host is left to pick, or null.
 */
export function specialActionNeedsAttach(
  view: GameView,
  params: unknown,
): SpecialActionMorphRow | null {
  if (!params || typeof params !== "object") return null;
  const p = params as Record<string, unknown>;
  if (p.attach_id !== undefined) return null;
  const found = rowFor(view, p);
  return found && attachOptionIDs(found.row, params).length ? found : null;
}

/** pickCards is the battlefield cards with these IDs, in battlefield order. */
export function pickCards(view: GameView, ids: string[]): CardView[] {
  const want = new Set(ids);
  return (view.battlefield?.cards ?? []).filter((c) => want.has(c.instance_id));
}

/** withSacrifice is the payload naming the creature sacrificed. */
export function withSacrifice(params: unknown, id: string): Record<string, unknown> {
  return { ...(params as Record<string, unknown>), sacrifice_id: id };
}

/** withAttach is the payload naming the host, or unchanged for "none". */
export function withAttach(params: unknown, id: string | null): Record<string, unknown> {
  const p = { ...(params as Record<string, unknown>) };
  if (id) p.attach_id = id;
  return p;
}
