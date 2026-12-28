// autoTapPlan.ts — #1285. What the auto-tap preview shows for each
// planned source, and the one sentence that sums the payment up.
//
// The preview used to look each planned ID up on the BATTLEFIELD and
// print "these N permanent(s) tap". Two engine changes made that
// wrong:
//
//   - #1228 lets the planner spend a Spirit Guide out of the HAND. The
//     battlefield lookup found nothing, so the modal said "ok" and
//     showed fewer sources than the payment would spend — and the one
//     it hid is the one that does not come back next turn.
//   - #1242 lets it CRACK a Gold or an Eldrazi Spawn, which is
//     sacrificed and never tapped.
//
// So each row says what paying with it costs, and the summary names
// every card that leaves the hand. "Taps 2 lands" and "taps 2 lands
// and exiles Simian Spirit Guide from your hand" are not the same
// offer.
//
// #1621 adds a fifth payment: a costless "once each turn" mana ability
// (Vivi Ornitier's {0}) that the planner reaches for only when nothing
// else can pay. It taps nothing and spends nothing for good, but it
// uses up the ability for the turn, so the summary names it.
//
// #2392: a source can cost LIFE too — Mana Confluence's "Pay 1 life", or
// a painland's coloured half dealing 1 damage — and the summary says how
// much, since that does not come back either.
//
// ADR 0129 §5: and ENERGY — Aether Hub's "{T}, Pay {E}" — which the row
// lists as "Pay {E}" against the source and the summary totals.

import type { AutoTapPreview, AutoTapPreviewSource } from "./api";

export type PlanPayment =
  | "tap"
  | "sacrifice"
  | "tap_sacrifice"
  | "exile"
  | "tap_exile"
  | "once_per_turn";

export interface PlanRow {
  id: string;
  name: string;
  payment: PlanPayment;
  // fromHand: the source is a card in the viewer's hand, not a
  // permanent.
  fromHand: boolean;
  // gone: paying spends the source for good — a sacrifice or an
  // exile — rather than a tap that untaps next turn.
  gone: boolean;
  // life: the life paying with it costs you, as a cost or as its
  // damage (#2392). 0 for a painless source.
  life: number;
  // energy: the energy paying with it costs you (ADR 0129 §5). 0 for a
  // source that pays none.
  energy: number;
}

// paymentOf reads a described source's cost components. A source the
// server did not describe (an older server) is a tap, which is what
// every plan entry was before #1242.
export function paymentOf(src: AutoTapPreviewSource | undefined): PlanPayment {
  if (!src) return "tap";
  // #8934: a permanent the payment taps and exiles (Abyssal Lotus) is
  // not a card out of the hand.
  if (src.exile) return src.tap ? "tap_exile" : "exile";
  if (src.once_per_turn) return "once_per_turn";
  if (src.sacrifice) return src.tap ? "tap_sacrifice" : "sacrifice";
  return "tap";
}

// energyBadge is the "Pay {E}" a row shows beside its payment for a
// source whose ability costs energy, in brace notation for ManaCost.
// "" for a source that pays none.
export function energyBadge(row: PlanRow): string {
  return row.energy > 0 ? "{E}".repeat(row.energy) : "";
}

// paymentVerb is the short badge a row shows.
export function paymentVerb(p: PlanPayment): string {
  switch (p) {
    case "exile":
      return "exile from hand";
    case "tap_exile":
      return "tap + exile";
    case "sacrifice":
      return "sacrifice";
    case "tap_sacrifice":
      return "tap + sacrifice";
    case "once_per_turn":
      return "once this turn";
    default:
      return "tap";
  }
}

// planRows projects a preview onto the rows the modal renders, in plan
// order. `nameOf` resolves an ID the server did not name (a board
// lookup); the server's own name wins when it sent one, because it is
// the only reader that can see which pile a planned card is in.
export function planRows(
  preview: AutoTapPreview | null,
  nameOf: (id: string) => string | undefined,
): PlanRow[] {
  if (!preview?.plan) return [];
  const described = new Map<string, AutoTapPreviewSource>();
  for (const s of preview.sources ?? []) described.set(s.card_id, s);
  return preview.plan.map((id) => {
    const src = described.get(id);
    const payment = paymentOf(src);
    return {
      id,
      name: src?.name || nameOf(id) || id.slice(0, 8),
      payment,
      fromHand: src?.zone === "hand",
      gone: payment !== "tap" && payment !== "once_per_turn",
      life: (src?.life ?? 0) + (src?.damage ?? 0),
      energy: src?.energy ?? 0,
    };
  });
}

function joinNames(names: string[]): string {
  if (names.length <= 1) return names.join("");
  return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

// planSummary is the modal's one-line description of the payment.
// Taps are counted; anything that spends a source for good is NAMED,
// and a card out of the hand is named with where it comes from.
export function planSummary(rows: PlanRow[]): string {
  if (rows.length === 0) return "Nothing needs to be spent.";
  const taps = rows.filter((r) => r.payment === "tap").length;
  const crackedAfterTap = rows.filter((r) => r.payment === "tap_sacrifice").map((r) => r.name);
  const sacrificed = rows.filter((r) => r.payment === "sacrifice").map((r) => r.name);
  const exiled = rows.filter((r) => r.payment === "exile").map((r) => r.name);
  const tapExiled = rows.filter((r) => r.payment === "tap_exile").map((r) => r.name);
  const oncePerTurn = rows.filter((r) => r.payment === "once_per_turn").map((r) => r.name);
  const parts: string[] = [];
  if (taps > 0) parts.push(`taps ${plural(taps, "permanent", "permanents")}`);
  const eaten = [...crackedAfterTap, ...sacrificed];
  if (eaten.length > 0) parts.push(`sacrifices ${joinNames(eaten)}`);
  if (tapExiled.length > 0) parts.push(`exiles ${joinNames(tapExiled)}`);
  if (exiled.length > 0) parts.push(`exiles ${joinNames(exiled)} from your hand`);
  if (oncePerTurn.length > 0) parts.push(`uses ${joinNames(oncePerTurn)}'s once-each-turn ability`);
  const life = rows.reduce((n, r) => n + r.life, 0);
  const energy = rows.reduce((n, r) => n + r.energy, 0);
  if (energy > 0) parts.push(`pays ${energy} energy`);
  if (life > 0) parts.push(`costs you ${life} life`);
  const sentence = joinNames(parts);
  return sentence.charAt(0).toUpperCase() + sentence.slice(1) + ".";
}
