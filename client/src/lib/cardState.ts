// cardState.ts: what a card on the table looks like, in words, for its
// accessible description.
//
// A card is one role="button" (or "img"), and assistive tech does not read
// what is inside one, so the power/toughness, the counters, the damage and
// the marks drawn on it never reach a screen reader, nor do the tilt of a
// tapped card and the rings of combat and targeting. The description says
// them. The accessible NAME stays the card's name and what it is ready for
// (legalActions.ts readyCardLabel), which tests, hints and the tutorial use.

import { damageBadge } from "./damageBadge";
import type { CardView, GameView } from "./protocol";

/** What the board knows about the card that the card itself doesn't say. */
export interface CardStateContext {
  /** Who or what each target ID names. */
  view?: GameView | null;
  /** The viewer sees a card back. */
  back?: boolean;
  /** The public words on a face-down card: "MORPH". */
  faceDown?: string;
  /** How many cards this one stands for (a token group). */
  copies?: number;
  attacking?: boolean;
  blocking?: boolean;
  targetable?: boolean;
  picked?: boolean;
  selected?: boolean;
  /** Why it can't make the block being chosen. */
  blockRefused?: string;
  /** Marks drawn on the card, already in words; empty ones are skipped. */
  marks?: readonly (string | null | undefined | false)[];
}

function nameOf(view: GameView | null | undefined, id: string | undefined): string {
  if (!view || !id) return "";
  const seat = view.seats?.find((s) => s.id === id);
  if (seat) return seat.name;
  return view.battlefield?.cards?.find((c) => c.instance_id === id)?.name ?? "";
}

const withName = (verb: string, name: string): string => (name ? `${verb} ${name}` : verb);

/** How a card or a player (#9271) stands in the pick being made; undefined for not at all. */
export function targetText(
  ctx: Pick<CardStateContext, "picked" | "targetable">,
): string | undefined {
  if (ctx.picked) return "picked";
  return ctx.targetable ? "legal target" : undefined;
}

/** The card's state as one line, what a player acts on first; "" for none. */
export function cardStateText(card: CardView, ctx: CardStateContext = {}): string {
  const out: string[] = [];
  const add = (s: string | null | undefined | false): void => {
    if (s) out.push(s);
  };
  if ((ctx.copies ?? 1) > 1) add(`${ctx.copies} copies`);
  add(card.phased_out && "phased out");
  add(card.tapped && "tapped");
  if (ctx.attacking) add(withName("attacking", nameOf(ctx.view, card.attacking_target)));
  if (ctx.blocking) add(withName("blocking", nameOf(ctx.view, card.blocking_target)));
  add(targetText(ctx));
  if (ctx.selected) add("selected");
  if (ctx.blockRefused) add(`can't block: ${ctx.blockRefused}`);
  add(ctx.faceDown && ctx.faceDown.toLowerCase());
  // A back says no more than the table sees.
  if (ctx.back) return out.join(", ");

  const type = card.type_line ?? "";
  if (/\bCreature\b/.test(type)) add(`${card.power ?? 0}/${card.toughness ?? 0}`);
  if (/\bPlaneswalker\b/.test(type)) add(`loyalty ${card.counters?.loyalty ?? 0}`);
  for (const [kind, n] of Object.entries(card.counters ?? {}).sort(([a], [b]) =>
    a.localeCompare(b),
  )) {
    if (n > 0 && kind !== "loyalty") add(`${n} ${kind} counter${n === 1 ? "" : "s"}`);
  }
  add(damageBadge(card)?.summary);
  for (const kw of new Set(card.abilities ?? [])) if (kw.toLowerCase() !== "partner") add(kw);
  for (const mark of ctx.marks ?? []) add(mark);
  return out.join(", ");
}
