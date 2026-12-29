// NoInteraction.hint.ts — the first-use hint for the dock's No interaction
// toggle (#10109, ADR 0125 §3.7), offered from the viewer's second turn,
// after the dock's own hint and the ⋯ menu's.

import { L } from "../../labels";
import type { Hint } from "../../hints/hint";
import { atViewersSecondTurn } from "../../hints/tableWhen";

const hint: Hint = {
  id: "table.no-interaction",
  version: 1,
  place: "table",
  order: 75,
  anchor: { label: L.noInteraction },
  title: "Sit out opponents' turns",
  body: `${L.noInteraction} passes everything opponents do until you press it again. Your own turn and your choices still stop.`,
  when: atViewersSecondTurn,
};

export default hint;
