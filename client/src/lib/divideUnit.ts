// divideUnit: what a divided amount is made of, in words (#9288).
//
// The clause on the wire carries only the number, and a card may divide
// damage, damage it prevents or counters. Its text says which, in the
// sentence with "divided" or "distribute" in it. Every catalogue card that
// divides an amount names one thing there; where the text names none, or
// two sentences disagree, this says "" and the prompt keeps the bare number.

import type { Readable } from "svelte/store";
import { metaFor } from "./cardMetaCache";
import { guardedWritable } from "./guardedStore";
import type { CardView } from "./protocol";
import { targeting } from "./targeting";

/** "damage", "damage to prevent", "+1/+1 counters", or "" when the text doesn't say. */
export function divideUnit(text: string | undefined): string {
  const units = new Set<string>();
  for (const sentence of (text ?? "").split(/(?<=\.)\s+|\n/)) {
    const at = sentence.search(/\b(divided|distribute[ds]?)\b/i);
    if (at < 0) continue;
    if (/\bdamage\b/i.test(sentence)) {
      units.add(/\bprevent/i.test(sentence) ? "damage to prevent" : "damage");
      continue;
    }
    // After the word: a counter before it is the cost's (Myojin of Towering Might).
    const kind = /([+\-−]\d+\/[+\-−]\d+|\b[a-z]+) counters?\b/i.exec(sentence.slice(at))?.[1];
    if (kind) units.add(`${kind} counters`);
  }
  return units.size === 1 ? [...units][0]! : "";
}

/** The amount with its unit: "4 damage", "1 +1/+1 counter", "4". */
export function divideAmount(amount: number | string, text: string | undefined): string {
  const unit = divideUnit(text);
  if (!unit) return `${amount}`;
  return `${amount} ${amount === 1 ? unit.replace(/ counters$/, " counter") : unit}`;
}

/** Fetches the text of each card in hand that divides an amount as it is cast. */
export function fetchDivideTexts(hand: readonly CardView[]): void {
  for (const c of hand) if (c.legal_targets?.divide && c.scryfall_id) metaFor(c.scryfall_id);
}

// The printed text of the card whose clause is dividing an amount right now,
// "" while there is none or it is still being fetched. A spliced text's step
// (ADR 0202) is another card's, so it has none here.
const text = guardedWritable("", "divideText");
export const divideText: Readable<string> = { subscribe: text.subscribe };

let stop = () => {};
targeting.subscribe((t) => {
  stop();
  stop = () => {};
  const id = t?.card.scryfall_id;
  if (!t || t.divide === undefined || !id || t.steps[t.step]?.splice) {
    text.set("");
    return;
  }
  stop = metaFor(id).subscribe((meta) =>
    text.set(
      [meta?.oracle_text, ...(meta?.card_faces ?? []).map((f) => f.oracle_text)]
        .filter(Boolean)
        .join("\n"),
    ),
  );
});
