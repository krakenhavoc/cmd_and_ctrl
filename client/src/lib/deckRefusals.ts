// The lines under a refused deck's headline, at a table and on the Decks
// page: one per thing to fix, each naming its card once.

export interface DeckRefusal {
  message: string;
  card?: string;
}

/**
 * refusalLines is the text of each violation, in order. A repeat is shown
 * once: the server names a card once, but a list keyed on its text must
 * never meet the same text twice (Svelte's each_key_duplicate stops the
 * page, #9203). A line that only repeats the headline is left out, which is
 * every failed deck link.
 */
export function refusalLines(violations: readonly DeckRefusal[], headline = ""): string[] {
  const lines = violations
    .filter((v) => v.message !== headline)
    .map((v) => (v.card && !v.message.includes(v.card) ? `${v.card}: ${v.message}` : v.message));
  return [...new Set(lines)];
}
