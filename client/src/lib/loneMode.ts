// loneMode.ts — #6805: a modal trigger's mode_pick that leaves no choice.
//
// A "choose one" trigger with exactly one bullet it can take (the others
// have no legal target, or were already chosen this turn) has only one
// answer (CR 700.2), so the prompt answers itself the way a lone target
// does (lonePick, #3264). The server still validates the answer, and a
// prompt with any real choice is asked: two bullets, "choose up to one"
// (none is an answer too), a repeatable or larger pick, or a mode an
// opponent picks for someone else's spell.

import type { PendingChoiceView } from "./protocol";

export function loneMode(choice: PendingChoiceView | null | undefined): number | null {
  if (!choice || choice.kind !== "mode_pick") return null;
  if (choice.mode_chosen_for) return null;
  const idx = choice.mode_indexes ?? [];
  if (idx.length !== 1 || (choice.mode_options ?? []).length !== 1) return null;
  // The wire omits a zero mode_min: absent is "choose up to".
  if ((choice.mode_min ?? 0) !== 1 || (choice.mode_max ?? 1) !== 1) return null;
  if (choice.mode_repeatable) return null;
  return idx[0];
}
