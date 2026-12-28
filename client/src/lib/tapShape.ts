import type { CastTapShape } from "./api";
import type { CardView } from "./protocol";

// tapShape.ts — #9407: which permanents may still be tapped for convoke
// or improvise. CR 702.51a: a creature tapped for convoke pays for one
// generic mana or one mana of its own colour, so once the generic mana is
// spoken for, a creature with none of the colours left pays for nothing,
// and the server refuses a cast that taps one. The numbers are the
// server's (the auto-tap preview's `taps`); this is the matching alone.

// tapsAllPay reports whether every one of `picks` pays for something:
// those that can't have a coloured symbol each must fit the generic mana.
export function tapsAllPay(shape: CastTapShape, picks: Pick<CardView, "colors">[]): boolean {
  if (picks.length > shape.max) return false;
  if (picks.length <= shape.generic) return true;
  const symbols = shape.symbols ?? [];
  // Kuhn's augmenting-path matching, as the engine does it.
  const payer: number[] = symbols.map(() => -1);
  const place = (pick: number, seen: Set<number>): boolean =>
    symbols.some((options, s) => {
      if (seen.has(s) || !(picks[pick].colors ?? []).some((c) => options.includes(c))) return false;
      seen.add(s);
      if (payer[s] >= 0 && !place(payer[s], seen)) return false;
      payer[s] = pick;
      return true;
    });
  const matched = picks.filter((_, i) => place(i, new Set())).length;
  return picks.length - matched <= shape.generic;
}
