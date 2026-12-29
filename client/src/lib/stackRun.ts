// stackRun.ts — the three tall-stack controls of #10138, as plain data in
// and a verdict out, so autopassDecision.ts can read them and they can be
// tested (ADR 0009's 2026-12-29 amendment, ADR 0143 §4.2).
//
//  1. Resolve all: the viewer passes on everything now on the stack and on
//     whatever triggers while it resolves, until the stack is empty.
//  2. Stop here: the viewer marks stack items. Auto-pass resolves what is
//     above a marked item and stops when that item is on top.
//  3. Repeated triggers: in one resolution chain (from the stack becoming
//     non-empty to its emptying), the 3rd and later item of the same trigger
//     (same source, same ability) is passed by Smart without a stop.
//
// Resolve all and Stop here both "pass through" the pile they were pressed
// on. Neither passes through a new action of an opponent's: a spell cast or
// an ability activated by someone else after the press is not part of the
// pile (#10138 §1). Triggers are, whoever controls them, and so is anything
// the viewer does themselves.
//
// Every `items` here is GameView.stack_items: bottom first, top last.
//
// Every id here is the server's stack-item id (StackItemView.id), which is
// stable for an item's life on the stack: a spell's card instance id, an
// ability's uuid minted when it was put on the stack.

import type { CardView, GameView, StackItemView, TargetRefView } from "./protocol";

/**
 * triggerKey names "the same trigger" (#10138 §3): a triggered item's
 * source card and the ability it is, read off its engine label and printed
 * clause. Null for a spell or an activated ability, which a player chose to
 * put on the stack and which is never a repeat.
 */
export function triggerKey(item: StackItemView): string | null {
  if (item.kind !== "triggered") return null;
  return `${item.source_card_id}\u0000${item.label ?? ""}\u0000${item.ability_text ?? ""}`;
}

/**
 * StackChain is the record of one resolution chain: from a frame with a
 * non-empty stack to the next frame with an empty one. `batch` counts the
 * frames that added something.
 */
export interface StackChain {
  /** Every item id that has been on the stack in this chain. */
  seen: ReadonlySet<string>;
  /** Per stack item id: its place among items of its trigger key (1-based). */
  ordinal: ReadonlyMap<string, number>;
  /** Per trigger key: how many of its items the chain has seen. */
  keyCount: ReadonlyMap<string, number>;
  /** Per trigger key: the batch its first item arrived in. */
  keyFirstBatch: ReadonlyMap<string, number>;
  /** Per source card: the batch its first item arrived in. */
  sourceFirstBatch: ReadonlyMap<string, number>;
  batch: number;
}

export const EMPTY_CHAIN: StackChain = {
  seen: new Set(),
  ordinal: new Map(),
  keyCount: new Map(),
  keyFirstBatch: new Map(),
  sourceFirstBatch: new Map(),
  batch: 0,
};

/**
 * noteChain folds one frame's stack into the chain. An empty stack ends the
 * chain. It returns the same object when nothing new arrived, so a caller
 * holding it in $state does not re-run for nothing.
 */
export function noteChain(chain: StackChain, items: readonly StackItemView[]): StackChain {
  if (items.length === 0) return chain.seen.size === 0 ? chain : EMPTY_CHAIN;
  const fresh = items.filter((it) => !chain.seen.has(it.id));
  if (fresh.length === 0) return chain;
  const batch = chain.batch + 1;
  const seen = new Set(chain.seen);
  const ordinal = new Map(chain.ordinal);
  const keyCount = new Map(chain.keyCount);
  const keyFirstBatch = new Map(chain.keyFirstBatch);
  const sourceFirstBatch = new Map(chain.sourceFirstBatch);
  // stack_items is bottom first, the order the items went on the stack.
  for (const it of fresh) {
    seen.add(it.id);
    if (!sourceFirstBatch.has(it.source_card_id)) sourceFirstBatch.set(it.source_card_id, batch);
    const key = triggerKey(it);
    if (key === null) continue;
    const n = (keyCount.get(key) ?? 0) + 1;
    keyCount.set(key, n);
    ordinal.set(it.id, n);
    if (!keyFirstBatch.has(key)) keyFirstBatch.set(key, batch);
  }
  return { seen, ordinal, keyCount, keyFirstBatch, sourceFirstBatch, batch };
}

/** From this repeat of the same trigger on, Smart passes it (#10138 §3). */
export const REPEAT_PASS_FROM = 3;

/**
 * repeatOnTop says whether the top item is the 3rd or later item of its
 * trigger in this chain, with no new card having joined the chain since that
 * trigger first went on the stack: every item on the stack comes from a
 * source the chain had seen by then (#10138 §3, "it still stops if a new card
 * joins the chain").
 */
export function repeatOnTop(chain: StackChain, items: readonly StackItemView[]): boolean {
  const top = items[items.length - 1];
  if (!top) return false;
  const key = triggerKey(top);
  if (key === null) return false;
  const n = chain.ordinal.get(top.id);
  if (n === undefined || n < REPEAT_PASS_FROM) return false;
  const since = chain.keyFirstBatch.get(key);
  if (since === undefined) return false;
  return items.every((it) => {
    const b = chain.sourceFirstBatch.get(it.source_card_id);
    return b !== undefined && b <= since;
  });
}

/**
 * opponentActedSince says whether an opponent has cast a spell or activated
 * an ability since the pile was taken (`baseline`, the ids on the stack
 * then): an item of someone else's that is not a trigger and was not there.
 * That is a new action, not part of the pile (#10138 §1).
 */
export function opponentActedSince(
  baseline: ReadonlySet<string>,
  items: readonly StackItemView[],
  viewerID: string | null,
): boolean {
  return items.some(
    (it) => !baseline.has(it.id) && it.kind !== "triggered" && it.controller !== viewerID,
  );
}

/** StopHere is where the viewer's Stop here marks stand on this stack. */
export interface StopHere {
  /** A marked item is on top: stop before it resolves. */
  onTop: boolean;
  /** A marked item is below the top: pass through to it. */
  below: boolean;
}

export function stopHereOn(stops: ReadonlySet<string>, items: readonly StackItemView[]): StopHere {
  if (stops.size === 0 || items.length === 0) return { onTop: false, below: false };
  return {
    onTop: stops.has(items[items.length - 1]!.id),
    below: items.slice(0, -1).some((it) => stops.has(it.id)),
  };
}

/**
 * pruneStops drops the marks whose item has left the stack. Same set back
 * when none has, so a store holding it does not notify for nothing.
 */
export function pruneStops(
  stops: ReadonlySet<string>,
  items: readonly StackItemView[],
): ReadonlySet<string> {
  if (stops.size === 0) return stops;
  const live = new Set(items.map((it) => it.id));
  const kept = [...stops].filter((id) => live.has(id));
  return kept.length === stops.size ? stops : new Set(kept);
}

function controllerOf(view: GameView, cardID: string): string | undefined {
  const c: CardView | undefined = view.battlefield?.cards.find((x) => x.instance_id === cardID);
  return c?.controller ?? c?.owner;
}

/**
 * targetsViewer says whether the top item targets the viewer or a permanent
 * they control: the ADR 0009 stop that a repeated trigger keeps when the
 * viewer also holds an answer (#10138 §3).
 */
export function topTargetsViewer(
  view: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  const items = view?.stack_items ?? [];
  const top = items[items.length - 1];
  if (!view || !top || !viewerID) return false;
  return (top.targets ?? []).some((t: TargetRefView) => {
    if (t.kind === "player") return t.id === viewerID;
    if (t.kind === "card" && t.id) return controllerOf(view, t.id) === viewerID;
    return false;
  });
}
