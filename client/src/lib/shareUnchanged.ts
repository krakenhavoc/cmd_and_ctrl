// shareUnchanged keeps the parts of the last table view that a new one
// repeats (#8837).
//
// Every table update carries the whole view (ADR 0205), so parsing it
// gives new objects for everything, including the 98% of cards that did
// not change. Svelte compares by identity: to it each of those cards is
// new, and every tile on a late board re-rendered on every update.
// Handing back the previous object wherever the content is the same
// leaves only what changed to draw.
//
// View objects are read-only to the rest of the client. That was already
// the rule for a frame every component reads, and it now also holds
// across frames, because one object can belong to several of them.

type Obj = Record<string, unknown>;

/** The fields that name an element of a list, in order of preference. */
const KEYS = ["instance_id", "id", "seq"] as const;

/**
 * The fields that say how much time was left when the frame was made. The
 * same number in a later frame is news (a timer that started again), and
 * the clocks count from the moment a new object arrives, so an object
 * with one of these is never handed back. A new view field of this kind
 * belongs here.
 */
const FRAME_RELATIVE = ["remaining_ms", "seconds_left"] as const;

function isObj(v: unknown): v is Obj {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

function keyOf(v: unknown): unknown {
  if (!isObj(v)) return undefined;
  for (const k of KEYS) if (v[k] !== undefined) return v[k];
  return undefined;
}

function share(prev: unknown, next: unknown): unknown {
  if (prev === next) return prev;
  if (Array.isArray(next)) return Array.isArray(prev) ? shareList(prev, next) : next;
  if (!isObj(next) || !isObj(prev)) return next;
  const keys = Object.keys(next);
  let same = keys.length === Object.keys(prev).length && !FRAME_RELATIVE.some((k) => k in next);
  for (const k of keys) {
    const kept = share(prev[k], next[k]);
    if (kept !== next[k]) next[k] = kept;
    if (same && (kept !== prev[k] || !(k in prev))) same = false;
  }
  return same ? prev : next;
}

function shareList(prev: unknown[], next: unknown[]): unknown[] {
  let same = prev.length === next.length;
  // Built only once an element is not where it was: a card that left, or
  // the log's window moving on.
  let byKey: Map<unknown, unknown> | null = null;
  for (let i = 0; i < next.length; i++) {
    const key = keyOf(next[i]);
    let old = prev[i];
    if (key !== undefined && keyOf(old) !== key) {
      byKey ??= new Map(prev.map((p) => [keyOf(p), p]));
      old = byKey.get(key);
    }
    next[i] = share(old, next[i]);
    if (next[i] !== prev[i]) same = false;
  }
  return same ? prev : next;
}

/**
 * shareUnchanged returns `next` with every nested object and list whose
 * content equals its counterpart in `prev` replaced by that counterpart.
 * It writes into `next`, which the caller must own (a frame just
 * parsed), and never into `prev`. The top level is always `next`, so a
 * store set with it still tells its readers an update arrived.
 */
export function shareUnchanged<T extends object>(prev: T | null, next: T): T {
  if (!prev || prev === next || !isObj(next) || !isObj(prev)) return next;
  const out = next as Obj;
  for (const k of Object.keys(out)) out[k] = share((prev as Obj)[k], out[k]);
  return next;
}
