// wordPrompt.ts — the picker for a "choose_word" prompt (S82 seam S8-35,
// #6479): "choose an artist" (Drawn Together, Aesthetic Consultation) and
// "choose a word" (Meddling Kids, Tainted Monkey).
//
// Two vocabularies, two shapes:
//   - "artist" is closed: the server refuses any name the card database
//     does not credit. The picker offers names, never free text: the
//     artists of public cards (word_options) and, once the player types,
//     the server's search (api.searchWordOptions). Rows and Enter reuse
//     the creature-name picker's logic (creatureCardName.ts).
//   - "word" is letters only, word_min to word_max letters. The picker is
//     a text box; wordProblem says what is wrong with the typing before
//     it is sent, so the player is not bounced by the server.

/** A search runs once the query has this many characters. */
export const WORD_MIN_QUERY = 2;

/** The letter bounds a "word" prompt sets, with the server's defaults. */
export function wordBounds(min?: number, max?: number): [number, number] {
  const lo = min && min > 0 ? min : 1;
  const hi = max && max > 0 && max <= 40 ? max : 40;
  return [lo, hi];
}

/** The prompt's sentence about what it takes: "4 or more letters". */
export function wordRule(min?: number, max?: number): string {
  const [lo, hi] = wordBounds(min, max);
  if (lo === hi) return `${lo} letter${lo === 1 ? "" : "s"}`;
  if (hi === 40) return lo === 1 ? "letters only" : `${lo} or more letters`;
  if (lo === 1) return `up to ${hi} letters`;
  return `${lo} to ${hi} letters`;
}

/**
 * Why `typed` is not an answer the "word" prompt takes, or undefined when
 * it is: letters only, within the bounds, not ruled out.
 */
export function wordProblem(
  typed: string,
  min?: number,
  max?: number,
  exclude: string[] = [],
): string | undefined {
  const w = typed.trim();
  if (!w) return "Type a word.";
  if (!/^\p{L}+$/u.test(w)) return "Letters only: no spaces, digits or punctuation.";
  const [lo, hi] = wordBounds(min, max);
  const n = [...w].length;
  if (n < lo || n > hi) return `The word must be ${wordRule(min, max)}.`;
  if (exclude.some((x) => x.trim().toLowerCase() === w.toLowerCase())) {
    return `“${w}” can't be chosen.`;
  }
  return undefined;
}
