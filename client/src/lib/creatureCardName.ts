// creatureCardName.ts — the picker for a "choose a creature card name"
// prompt (#6097, Psychic Paper): a choose_card_name prompt with
// `creature_card_name: true`, whose answer becomes a creature's name.
//
// Unlike the plain card-name prompt (any name at all, free text), this
// one has a vocabulary: the server checks the answer against the card
// database and refuses anything that is not a creature card's name. So
// the picker offers names, never free text: the public creature names the
// prompt suggests (name_options) and, once the player types, the names
// the server's search finds (searchCreatureNames). The answer is always
// one of those names in its listed spelling.

import { searchQuery, searchText } from "./searchText";

/** A search runs once the query has this many characters. */
export const CREATURE_NAME_MIN_QUERY = 2;

/**
 * The names the picker shows for `query`: the suggestions that contain it
 * (prefix matches first), then the search results not already listed.
 * Compared as searchText folds them.
 */
export function creatureNameRows(
  suggestions: string[],
  results: string[],
  query: string,
): string[] {
  const q = searchQuery(query);
  const starts = suggestions.filter((n) => searchText(n).startsWith(q));
  const contains = suggestions.filter(
    (n) => !searchText(n).startsWith(q) && searchText(n).includes(q),
  );
  const out = q ? [...starts, ...contains] : [...suggestions];
  if (q.length < CREATURE_NAME_MIN_QUERY) return out;
  const seen = new Set(out.map((n) => n.toLowerCase()));
  for (const n of results) {
    if (!seen.has(n.toLowerCase())) {
      seen.add(n.toLowerCase());
      out.push(n);
    }
  }
  return out;
}

/**
 * The name Enter (or the dock's button) takes for what was typed: the
 * listed name it spells out (as searchText folds both), or the only name
 * listed. Undefined when the typing names nothing yet: the picker never
 * sends a name it has not listed.
 */
export function creatureNameAnswer(typed: string, rows: string[]): string | undefined {
  const q = searchQuery(typed);
  if (!q) return undefined;
  const exact = rows.find((n) => searchText(n) === q);
  if (exact !== undefined) return exact;
  return rows.length === 1 ? rows[0] : undefined;
}

/**
 * What a plain card-name prompt sends for the typed text. Any name is
 * allowed there, so this never guesses: a listed name typed with other
 * accents or quotes is sent as listed, and anything else as typed with its
 * curly apostrophes made plain, since the server compares names as printed.
 */
export function plainNameAnswer(typed: string, options: string[]): string {
  const q = searchQuery(typed);
  return (
    options.find((n) => searchText(n) === q) ?? typed.trim().replace(/[\u2018\u2019\u02bc]/g, "'")
  );
}
