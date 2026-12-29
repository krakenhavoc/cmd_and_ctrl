// stackRunState.ts — the session state behind #10138's Resolve all and Stop
// here: what the viewer pressed, and the pile they pressed it on. The stack
// panel presses; Game.svelte reads them into the auto-pass gates and keeps
// them in step with the stack (syncStackRun). Session state, like the pins
// (priorityStops.ts): a reload ends it.

import { get } from "svelte/store";
import { guardedWritable } from "./guardedStore";
import type { StackItemView } from "./protocol";
import { opponentActedSince, pruneStops } from "./stackRun";

/** A pass-through: the stack item ids on the stack when it was pressed. */
export interface PileRun {
  baseline: ReadonlySet<string>;
}

/** The stack panel offers Resolve all from this many items (#10138 §1). */
export const RESOLVE_ALL_MIN = 2;

/** Resolve all, while it is on. */
export const resolveAllRun = guardedWritable<PileRun | null>(null, "resolveAllRun");

/** The Stop here marks, and the pile above them they pass through. */
export interface StackStops {
  ids: ReadonlySet<string>;
  baseline: ReadonlySet<string>;
}

const NO_STOPS: StackStops = { ids: new Set(), baseline: new Set() };

export const stackStops = guardedWritable<StackStops>(NO_STOPS, "stackStops");

const idsOf = (items: readonly StackItemView[]): Set<string> => new Set(items.map((it) => it.id));

/**
 * toggleResolveAll turns Resolve all on over this stack, or off. It says
 * whether it is on now. Pressing it is the viewer asking for passes again.
 */
export function toggleResolveAll(items: readonly StackItemView[]): boolean {
  const on = get(resolveAllRun) === null && items.length >= RESOLVE_ALL_MIN;
  resolveAllRun.set(on ? { baseline: idsOf(items) } : null);
  return on;
}

/**
 * toggleStackStop marks or unmarks one stack item. A new mark takes in the
 * stack as it is now: the viewer has seen all of it.
 */
export function toggleStackStop(id: string, items: readonly StackItemView[]): boolean {
  const cur = get(stackStops);
  const ids = new Set(cur.ids);
  const on = !ids.has(id);
  if (on) ids.add(id);
  else ids.delete(id);
  if (ids.size === 0) {
    stackStops.set(NO_STOPS);
    return on;
  }
  const baseline = on ? new Set([...cur.baseline, ...idsOf(items)]) : cur.baseline;
  stackStops.set({ ids, baseline });
  return on;
}

/** clearStackRun ends both, for a new game or another device (#9317, #9319). */
export function clearStackRun(): void {
  resolveAllRun.set(null);
  stackStops.set(NO_STOPS);
}

/**
 * syncStackRun keeps both in step with this frame's stack: marks whose item
 * has gone are dropped, and Resolve all ends once the stack is empty or an
 * opponent has cast or activated something since it was pressed (#10138 §1).
 * It returns "opponent" when that last is why Resolve all ended, "empty"
 * when the stack emptied, and null otherwise.
 */
export function syncStackRun(
  items: readonly StackItemView[],
  viewerID: string | null,
): "opponent" | "empty" | null {
  const cur = get(stackStops);
  const ids = pruneStops(cur.ids, items);
  if (ids !== cur.ids) stackStops.set(ids.size === 0 ? NO_STOPS : { ids, baseline: cur.baseline });
  const run = get(resolveAllRun);
  if (!run) return null;
  if (items.length === 0) {
    resolveAllRun.set(null);
    return "empty";
  }
  if (opponentActedSince(run.baseline, items, viewerID)) {
    resolveAllRun.set(null);
    return "opponent";
  }
  return null;
}
