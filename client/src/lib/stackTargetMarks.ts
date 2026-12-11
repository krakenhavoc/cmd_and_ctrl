// stackTargetMarks.ts — what the stack already targets, for the board
// while the viewer chooses a target (#6530).
//
// Agent of Treachery under Panharmonicon triggers twice, and each
// instance chooses its own target (CR 603.3d). With nothing on the board
// saying what the first instance took, the second could pick the same
// permanent by accident. So while a target prompt is open, every
// permanent and player that an item on the stack, or an answered
// trigger still waiting to go on it (`pending_triggers`, held until its
// batch is complete), targets wears a "Targeted" chip naming the items.
//
// Read from the snapshot only, like the stack's own arrows (CombatArrows'
// stackTargets) and the lane's `targetedBy`.

import type { Writable } from "svelte/store";

import { guardedWritable } from "./guardedStore";
import type { GameView, StackItemView } from "./protocol";
import { cardNames } from "./triggerBatch";

const EM_DASH = "—";

function itemName(it: StackItemView, names: ReadonlyMap<string, string>): string {
  const known = names.get(it.source_card_id);
  if (known) return known;
  const label = it.label ?? "";
  const at = label.indexOf(EM_DASH);
  const head = (at > 0 ? label.slice(0, at) : label).trim();
  return head || "a stack item";
}

/**
 * stackTargetMarks maps each player or card id an item targets to the
 * names of the items targeting it, stack first (top down), then the
 * waiting triggers, each name once. "self" and "none" name nothing.
 */
export function stackTargetMarks(
  view: Pick<
    GameView,
    "battlefield" | "stack" | "exile" | "seats" | "stack_items" | "pending_triggers"
  >,
): Map<string, string[]> {
  const names = cardNames(view);
  const out = new Map<string, string[]>();
  const items = [...(view.stack_items ?? []), ...(view.pending_triggers ?? [])];
  for (const it of items) {
    for (const t of it.targets ?? []) {
      if ((t.kind !== "player" && t.kind !== "card") || !t.id) continue;
      // An item that targets its own source is not a warning about it.
      if (t.id === it.source_card_id) continue;
      const name = itemName(it, names);
      const list = out.get(t.id) ?? [];
      if (!list.includes(name)) list.push(name);
      out.set(t.id, list);
    }
  }
  return out;
}

/** The board's marks, written by Board.svelte from the view it renders. */
export const stackTargets: Writable<Map<string, string[]>> = guardedWritable(
  new Map<string, string[]>(),
  "stackTargets",
);

/** joinNames is the chip's list: "A", "A and B", "A, B and C". */
export function joinNames(names: readonly string[]): string {
  if (names.length <= 1) return names[0] ?? "";
  return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}
