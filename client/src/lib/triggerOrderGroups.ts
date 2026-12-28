// triggerOrderGroups.ts — #8084: a long trigger-order batch shows its
// identical triggers as one row with a count (Blood Artist ×4), and a
// row, or one trigger in it, moves to the front in one click. All pure.
//
// The answer is unchanged: the order still names every trigger once, in
// resolution order (CR 603.3b), and the wire protocol is as before. The
// grouping is only how the list reads: two triggers are "the same" when
// the player could not tell them apart in the list (same text, same card
// name, and the same remembered-order row when the server sent one).
// At a Two-Headed Giant table a team's batch holds both teammates'
// triggers (CR 805.7), so whose trigger it is is part of that too: your
// Zulaport Cutthroat and your teammate's are two rows (#9447).

import type { ReplacementOptionView } from "./protocol";

/** A batch this long, with a repeat in it, is shown grouped. Shorter ones keep one row each. */
export const GROUP_MIN_TRIGGERS = 6;

/** One row of the grouped list: a run of identical triggers. */
export interface TriggerRun {
  /** What makes its triggers identical. Not unique: one key can have several runs. */
  key: string;
  /** Its triggers' option IDs, in the order they resolve. */
  ids: string[];
  label: string;
  source: string;
  /** Who controls its triggers when it isn't the viewer (a teammate's name), else "". */
  owner: string;
  /** Whether its triggers are in the order yet. */
  placed: boolean;
  /** 1-based position of its first trigger in the order; 0 when not placed. */
  start: number;
}

/** sourceOf names an option's card ("" when unknown). */
export type SourceOf = (opt: ReplacementOptionView) => string;

/**
 * OwnerOf names who controls an option's trigger when it isn't the
 * viewer: a teammate's name in a team's batch (CR 805.7), else "".
 */
export type OwnerOf = (opt: ReplacementOptionView) => string;

const viewersOwn: OwnerOf = () => "";

/** triggerGroupKey is what two options share when the list cannot tell them apart. */
export function triggerGroupKey(opt: ReplacementOptionView, source: string, owner = ""): string {
  return `${opt.row ?? 0}\u0000${source}\u0000${opt.label ?? ""}\u0000${owner}`;
}

/**
 * shouldGroup reports whether a batch shows grouped: at least
 * GROUP_MIN_TRIGGERS triggers and at least two of them identical.
 */
export function shouldGroup(
  options: readonly ReplacementOptionView[],
  sourceOf: SourceOf,
  ownerOf: OwnerOf = viewersOwn,
): boolean {
  if (options.length < GROUP_MIN_TRIGGERS) return false;
  const seen = new Set<string>();
  for (const o of options) {
    const k = triggerGroupKey(o, sourceOf(o), ownerOf(o));
    if (seen.has(k)) return true;
    seen.add(k);
  }
  return false;
}

/**
 * triggerRuns is the grouped list: the placed triggers first, in order,
 * with each run of consecutive identical ones merged into one row; then
 * the triggers not placed yet, one row per kind, in the listed order.
 */
export function triggerRuns(
  order: readonly string[],
  options: readonly ReplacementOptionView[],
  sourceOf: SourceOf,
  ownerOf: OwnerOf = viewersOwn,
): TriggerRun[] {
  const byID = new Map(options.map((o) => [o.id, o]));
  const runs: TriggerRun[] = [];
  const placed = new Set<string>();
  order.forEach((id, i) => {
    const opt = byID.get(id);
    if (!opt) return;
    placed.add(id);
    const source = sourceOf(opt);
    const owner = ownerOf(opt);
    const key = triggerGroupKey(opt, source, owner);
    const last = runs[runs.length - 1];
    if (last && last.key === key) {
      last.ids.push(id);
      return;
    }
    runs.push({
      key,
      ids: [id],
      label: opt.label ?? "",
      source,
      owner,
      placed: true,
      start: i + 1,
    });
  });
  const waiting = new Map<string, TriggerRun>();
  for (const opt of options) {
    if (placed.has(opt.id)) continue;
    const source = sourceOf(opt);
    const owner = ownerOf(opt);
    const key = triggerGroupKey(opt, source, owner);
    const run = waiting.get(key);
    if (run) {
      run.ids.push(opt.id);
      continue;
    }
    const fresh: TriggerRun = {
      key,
      ids: [opt.id],
      label: opt.label ?? "",
      source,
      owner,
      placed: false,
      start: 0,
    };
    waiting.set(key, fresh);
    runs.push(fresh);
  }
  return runs;
}

/**
 * moveToFront puts `ids` first, in the order given, and keeps the rest of
 * the order behind them. An ID not placed yet is placed by it.
 */
export function moveToFront(order: readonly string[], ids: readonly string[]): string[] {
  const moving = new Set(ids);
  return [...ids, ...order.filter((id) => !moving.has(id))];
}

/**
 * toggleRun is a click on a row: a placed row comes out of the order, a
 * row not placed yet goes last. The same rule as one trigger's row.
 */
export function toggleRun(order: readonly string[], run: TriggerRun): string[] {
  if (run.placed) {
    const out = new Set(run.ids);
    return order.filter((id) => !out.has(id));
  }
  return [...order, ...run.ids.filter((id) => !order.includes(id))];
}

/** isAtFront reports whether a run already resolves first. */
export function isAtFront(run: TriggerRun): boolean {
  return run.placed && run.start === 1;
}

/** runPosition is the row's number: "3", "1–4", or "·" before it is placed. */
export function runPosition(run: TriggerRun): string {
  if (!run.placed) return "·";
  return run.ids.length === 1
    ? String(run.start)
    : `${run.start}–${run.start + run.ids.length - 1}`;
}
