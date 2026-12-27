// draftSplit.ts — the picks split into Main and Sideboard (#5699).
//
// The split is this browser's own state, keyed by the draft's id. The
// server keeps nothing about it until a deck is submitted (ADR 0149:
// nothing new is stored about a person). What is held is the Sideboard,
// as a list of card ids; everything else in the picks is Main, so a card
// that has just been picked lands in Main without anyone having to say
// so. It is read again on a reload or a reconnect, is the starting state
// of the deckbuilding screen (components/draft/DraftBuild.svelte), and is
// dropped once the draft is finished (pruneSplits).
//
// The basic lands added on that screen are kept beside it (#9244), with
// the number of the seat they were added for: the cards of a Sideboard
// name their own draft and pool, and a count of Forests does not.
//
// Every storage access is wrapped: storage can be off or full, and the
// page must work without it.

import type { DraftCard } from "./draft";

export type Zone = "main" | "side";

const KEY_PREFIX = "cmdctrl.draftSplit.";
/** A split nobody has touched for this long is dropped, whatever became of its draft. */
const MAX_AGE_MS = 14 * 24 * 60 * 60 * 1000;

const key = (id: string): string => KEY_PREFIX + id;

/** The cards in Main and in the Sideboard; an id in `side` that is not a card is ignored. */
export function splitCards(
  cards: readonly DraftCard[],
  side: readonly string[],
): { main: DraftCard[]; side: DraftCard[] } {
  const set = new Set(side);
  const main: DraftCard[] = [];
  const out: DraftCard[] = [];
  for (const c of cards) (set.has(c.id) ? out : main).push(c);
  return { main, side: out };
}

/** The Sideboard after a card is moved to `to`. The same list when nothing changes. */
export function moveTo(side: readonly string[], id: string, to: Zone): string[] {
  const has = side.includes(id);
  if (to === "side") return has ? (side as string[]) : [...side, id];
  return has ? side.filter((x) => x !== id) : (side as string[]);
}

/** `side` less every id that is not one of the cards. */
export function pruneSide(cards: readonly DraftCard[], side: readonly string[]): string[] {
  const ids = new Set(cards.map((c) => c.id));
  return side.filter((id, i, all) => ids.has(id) && all.indexOf(id) === i);
}

/** What is held for a draft. */
interface Kept {
  side: string[];
  /** The basic lands added, and the seat they were added for. */
  basics?: Record<string, number>;
  seat?: number;
}

function read(draftID: string, now: number): Kept {
  const none: Kept = { side: [] };
  try {
    const raw = localStorage.getItem(key(draftID));
    if (!raw) return none;
    const v = JSON.parse(raw) as Record<string, unknown> | null;
    if (!v || !Array.isArray(v.side)) return none;
    if (typeof v.at === "number" && now - v.at > MAX_AGE_MS) {
      localStorage.removeItem(key(draftID));
      return none;
    }
    const kept: Kept = { side: v.side.filter((x): x is string => typeof x === "string") };
    if (typeof v.seat === "number" && v.basics && typeof v.basics === "object") {
      kept.seat = v.seat;
      kept.basics = Object.fromEntries(
        Object.entries(v.basics).filter(([, n]) => Number.isInteger(n) && n > 0),
      );
    }
    return kept;
  } catch {
    return none;
  }
}

/** Nothing set aside and no lands added is not worth a record. */
function write(draftID: string, kept: Kept, now: number): void {
  try {
    if (kept.side.length === 0 && !kept.basics) localStorage.removeItem(key(draftID));
    else localStorage.setItem(key(draftID), JSON.stringify({ ...kept, at: now }));
  } catch {
    // storage is off or full: the split lasts as long as this page does
  }
}

/** The Sideboard this browser remembers for a draft; empty when there is none. */
export function loadSplit(draftID: string, now: number = Date.now()): string[] {
  return read(draftID, now).side;
}

/** Remembers the Sideboard. */
export function saveSplit(
  draftID: string,
  side: readonly string[],
  now: number = Date.now(),
): void {
  write(draftID, { ...read(draftID, now), side: [...side] }, now);
}

/** The basic lands this browser remembers for a seat of a draft (#9244). */
export function loadBasics(
  draftID: string,
  seat: number,
  now: number = Date.now(),
): Record<string, number> {
  const kept = read(draftID, now);
  return kept.seat === seat ? (kept.basics ?? {}) : {};
}

/** Remembers the basic lands added for a seat, by land name. */
export function saveBasics(
  draftID: string,
  seat: number,
  basics: Readonly<Record<string, number>>,
  now: number = Date.now(),
): void {
  const { side } = read(draftID, now);
  const some = Object.values(basics).some((n) => n > 0);
  write(draftID, some ? { side, basics: { ...basics }, seat } : { side }, now);
}

/** Forgets a draft's split and its lands: the draft is finished, or gone. */
export function forgetSplit(draftID: string): void {
  try {
    localStorage.removeItem(key(draftID));
  } catch {
    // nothing to forget
  }
}

/**
 * Drops every split whose draft this browser no longer holds a seat in
 * (`live` are the ids it does), and every one gone stale.
 */
export function pruneSplits(live: readonly string[], now: number = Date.now()): void {
  try {
    const keep = new Set(live);
    const drop: string[] = [];
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (!k?.startsWith(KEY_PREFIX)) continue;
      const id = k.slice(KEY_PREFIX.length);
      let stale = !keep.has(id);
      if (!stale) {
        try {
          const v = JSON.parse(localStorage.getItem(k) ?? "null") as { at?: unknown } | null;
          stale = !v || (typeof v.at === "number" && now - v.at > MAX_AGE_MS);
        } catch {
          stale = true;
        }
      }
      if (stale) drop.push(k);
    }
    for (const k of drop) localStorage.removeItem(k);
  } catch {
    // nothing to prune
  }
}
