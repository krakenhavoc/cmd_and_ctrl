// loyaltyPay.ts — S82 GAP12 (#6479): the pure half of the loyalty picker.
//
// Ashiok, Genderfear lets its controller cast some cards "by spending
// loyalty from planeswalkers you control as though it were mana of any
// color". The server owns both numbers the picker needs: which
// planeswalkers may pay and how much loyalty each has
// (`card.loyalty_pay.walkers`), and the most the cast may spend (the
// auto-tap preview's `loyalty_budget`, priced for the announcement as it
// stands). Nothing here works a budget out of a mana string (#916's rule).

import type { AutoTapPreview } from "./api";
import type { CardView, LoyaltyWalkerView } from "./protocol";
import type { LoyaltyPaymentChoice } from "./targeting";

// loyaltyWalkers is the card's loyalty payers, in the server's order.
export function loyaltyWalkers(card: CardView | null | undefined): LoyaltyWalkerView[] {
  return (card?.loyalty_pay?.walkers ?? []).filter((w) => w.loyalty > 0);
}

// hasLoyaltyChoice reports whether the cast chain should open the
// loyalty picker at all: the card can be paid with loyalty and the caster
// has a planeswalker with some.
export function hasLoyaltyChoice(card: CardView | null | undefined): boolean {
  return loyaltyWalkers(card).length > 0;
}

// loyaltyLimit is the picker's cap: the preview's budget when it answered
// (an absent `loyalty_budget` is the server's omitted zero), otherwise the
// card's default-announcement hint, and never more than the walkers hold.
export function loyaltyLimit(
  preview: AutoTapPreview | null | undefined,
  card: CardView | null | undefined,
): number {
  const budget = preview ? (preview.loyalty_budget ?? 0) : (card?.loyalty_pay?.max ?? 0);
  const held = loyaltyWalkers(card).reduce((n, w) => n + w.loyalty, 0);
  return Math.max(0, Math.min(budget, held));
}

// loyaltyTotal is how much loyalty a payment spends.
export function loyaltyTotal(amounts: Record<string, number>): number {
  return Object.values(amounts).reduce((n, a) => n + Math.max(0, a), 0);
}

// stepLoyalty changes one walker's share by `delta`, kept between 0 and
// its loyalty and the whole payment within `limit`.
export function stepLoyalty(
  amounts: Record<string, number>,
  walker: LoyaltyWalkerView,
  delta: number,
  limit: number,
): Record<string, number> {
  const cur = amounts[walker.id] ?? 0;
  const others = loyaltyTotal(amounts) - cur;
  const next = Math.max(0, Math.min(cur + delta, walker.loyalty, limit - others));
  return { ...amounts, [walker.id]: next };
}

// loyaltyChoices is the payment the cast sends: one entry per walker that
// pays something, in the server's walker order.
export function loyaltyChoices(
  walkers: LoyaltyWalkerView[],
  amounts: Record<string, number>,
): LoyaltyPaymentChoice[] {
  return walkers
    .filter((w) => (amounts[w.id] ?? 0) > 0)
    .map((w) => ({ permanentID: w.id, amount: amounts[w.id] }));
}
