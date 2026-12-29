// StackStopButton.hint.ts — the first-use hint for #10138's tall-stack
// controls (ADR 0125 §3.7), offered once the stack holds three or more
// items: Stop here on an item, and Resolve all on the stack's header.

import { L } from "../../labels";
import type { Hint } from "../../hints/hint";

const hint: Hint = {
  id: "table.tall-stack",
  version: 1,
  place: "table",
  order: 32,
  anchor: { label: L.stopHere.any },
  title: "A tall stack",
  body: `${L.resolveAll} passes until the stack is empty. Stop here on an item resolves what is above it, then stops you before it resolves.`,
  when: (c) => (c.view?.stack_items ?? []).length >= 3,
};

export default hint;
