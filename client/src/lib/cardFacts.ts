// cardFacts.ts — the answer of a "card_facts" choose_word prompt (S82
// S11-15, #6479, owner answer Q32 (a)): The Fact Checker's "They tell you
// its mana cost, type line, power, and toughness."
//
// The answer is closed, never free text: a mana cost built from mana
// symbols, a type line picked from the type lines Scryfall prints (the
// server's search, api.searchWordOptions), and a power and a toughness,
// each a whole number or "none". It goes back as one `word` of four parts
// joined by " | ", which the server parses and checks again
// (game.ParseCardFactsAnswer).

/** The separator of the four parts; the server's CardFactsSeparator. */
export const CARD_FACTS_SEPARATOR = " | ";

/** The part that says the card has no such fact. */
export const CARD_FACTS_NONE = "none";

/**
 * The symbols the picker offers, braces stripped, in the order printed
 * costs list them: variables, the colours, colourless and snow, then the
 * hybrids, the twobrids and the Phyrexian symbols. A generic number is
 * added from its own field.
 */
export const CARD_FACTS_SYMBOLS: readonly string[] = [
  "X",
  "W",
  "U",
  "B",
  "R",
  "G",
  "C",
  "S",
  "W/U",
  "W/B",
  "U/B",
  "U/R",
  "B/R",
  "B/G",
  "R/G",
  "R/W",
  "G/W",
  "G/U",
  "2/W",
  "2/U",
  "2/B",
  "2/R",
  "2/G",
  "W/P",
  "U/P",
  "B/P",
  "R/P",
  "G/P",
];

/** The highest generic number the picker adds; the server takes 0–99. */
export const CARD_FACTS_MAX_GENERIC = 20;

/** The answer as the picker holds it. */
export interface CardFacts {
  /** The symbols, braces stripped, in the order added. Empty is "none". */
  symbols: string[];
  /** The picked type line; "" is none picked yet. */
  typeLine: string;
  /** A whole number, or null for "none". */
  power: number | null;
  toughness: number | null;
}

/** A fresh answer: no symbols, no type line, no power or toughness. */
export function emptyCardFacts(): CardFacts {
  return { symbols: [], typeLine: "", power: null, toughness: null };
}

/** The mana cost as printed: "{1}{W}{U}", or "none" with no symbols. */
export function cardFactsManaCost(symbols: readonly string[]): string {
  return symbols.length === 0 ? CARD_FACTS_NONE : symbols.map((s) => `{${s}}`).join("");
}

/** Why the answer can't be sent yet, or undefined when it can. */
export function cardFactsProblem(f: CardFacts): string | undefined {
  if (f.typeLine.trim() === "") return "Pick a type line.";
  for (const [name, n] of [
    ["power", f.power],
    ["toughness", f.toughness],
  ] as const) {
    if (n !== null && (!Number.isInteger(n) || n < -99 || n > 999)) {
      return `The ${name} must be a whole number, or none.`;
    }
  }
  return undefined;
}

/** The `word` the prompt is answered with. */
export function cardFactsWord(f: CardFacts): string {
  const num = (n: number | null): string => (n === null ? CARD_FACTS_NONE : String(n));
  return [cardFactsManaCost(f.symbols), f.typeLine.trim(), num(f.power), num(f.toughness)].join(
    CARD_FACTS_SEPARATOR,
  );
}

/** The words for a symbol, for its button's name: "W/U" is "white or blue". */
export function cardFactsSymbolName(symbol: string): string {
  const names: Record<string, string> = {
    W: "white",
    U: "blue",
    B: "black",
    R: "red",
    G: "green",
    C: "colorless",
    S: "snow",
    X: "X",
    P: "Phyrexian",
  };
  const parts = symbol.split("/");
  if (parts.length === 2 && parts[1] === "P") return `Phyrexian ${names[parts[0]] ?? parts[0]}`;
  return parts.map((p) => names[p] ?? p).join(" or ");
}
