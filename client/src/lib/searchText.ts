// searchText.ts — how a typed search is compared with a card or set name
// (#8784). Phones and documents put in curly quotes and long hyphens, and
// few keyboards have the accents some names are printed with, so both
// sides are folded the same way before they are compared. The server folds
// a pasted decklist's names alike (cards.FindByName, #8762).

const PLAIN: Record<string, string> = { æ: "ae", œ: "oe", ø: "o" };

/** `s` as a search compares it: lower-case, unaccented, plain punctuation. */
export function searchText(s: string): string {
  return s
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[æœø]/g, (c) => PLAIN[c])
    .replace(/[\u2018\u2019\u02bc\u00b4`]/g, "'")
    .replace(/[\u201c\u201d]/g, '"')
    .replace(/[\u2010\u2011\u2013\u2212]/g, "-")
    .replace(/[^\S\n]+/g, " ");
}

/** What was typed in a search box, ready to look for in a searchText. */
export function searchQuery(typed: string): string {
  return searchText(typed).trim();
}
