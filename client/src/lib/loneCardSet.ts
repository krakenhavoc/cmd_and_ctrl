// loneCardSet.ts — #9902: a discard, sacrifice or "choose a permanent"
// prompt that leaves no choice.
//
// "Discard a card" with one card in hand, an edict with one creature, or
// Benthic Anomaly's "choose a creature that player controls" when that
// player has one has exactly one answer: every eligible card. The prompt
// answers itself the way a lone target does (lonePick, #3264) and a lone
// mode does (loneMode, #6805), and the dock says what went. It is sent
// once per prompt; the server still validates it, and if it refuses, the
// prompt waits for the player's click.
//
// Asked as before:
//   - a prompt with any real choice: more eligible cards than it takes,
//     or a floor below the ceiling ("up to", "you may", "any number");
//   - a pick with somewhere to go other than the graveyard by discard or
//     sacrifice ("put it onto the battlefield", "you may cast it", a
//     choose_destination) or an "if you don't, draw" (decline_draws):
//     choosing it is a decision even when it is forced;
//   - a card the viewer can't already see on the board or in their own
//     hand, such as a card looked at from the top of a library: the
//     prompt is the only place the player reads it;
//   - a prompt the viewer answers for someone else (on_behalf_of) or
//     doesn't owe.
// Bots answer through the enumerator and are unchanged.

import type { DockRequest } from "./dock";
import { guardedWritable } from "./guardedStore";
import { L } from "./labels";
import type { CardView, GameView, PendingChoiceView } from "./protocol";

const LONE_KINDS = new Set([
  "choose_cards",
  "sacrifice_choice",
  "their_permanents",
  "own_permanents",
]);

// The choose_cards destinations that are still a discard or an edict: none
// (a plain discard) and "sacrifice" ("each player sacrifices a creature",
// #3664). Every other one says where a chosen card goes, which is a choice.
const LONE_DESTINATIONS = new Set(["", "sacrifice"]);

/**
 * The last prompt answered this way, for LoneAnswerNotice: the choice's
 * id and the notice's line. Set by ChoicePromptModal as it sends.
 */
export const loneCardSetNotice = guardedWritable<{ id: string; text: string } | null>(
  null,
  "loneCardSetNotice",
);

/** How long the notice stays, unless another request takes the dock. */
export const LONE_CARD_SET_NOTICE_MS = 6000;

function bounds(choice: PendingChoiceView): { min: number; max: number } {
  // choose_cards and the permanent picks carry choose_min / choose_max;
  // a sacrifice_choice its fixed count.
  return {
    min: choice.choose_min ?? choice.count ?? 0,
    max: choice.choose_max ?? choice.count ?? 0,
  };
}

function visibleIDs(view: Pick<GameView, "battlefield" | "seats">, viewerID: string): Set<string> {
  const ids = new Set((view.battlefield?.cards ?? []).map((c) => c.instance_id));
  const me = view.seats?.find((s) => s.id === viewerID);
  for (const c of me?.hand?.cards ?? []) ids.add(c.instance_id);
  return ids;
}

/**
 * loneCardSet returns the instance IDs that are the prompt's only answer,
 * or null when the viewer is asked as before.
 */
export function loneCardSet(
  choice: PendingChoiceView | null | undefined,
  view: Pick<GameView, "battlefield" | "seats"> | null | undefined,
  viewerID: string | null | undefined,
): string[] | null {
  if (!choice || !view || !viewerID || !LONE_KINDS.has(choice.kind)) return null;
  if (choice.chooser !== viewerID || choice.on_behalf_of) return null;
  if (!LONE_DESTINATIONS.has(choice.choose_destination ?? "") || (choice.decline_draws ?? 0) > 0)
    return null;
  const options = (choice.options ?? []).map((o) => o.instance_id);
  const eligible = choice.eligible
    ? options.filter((id) => choice.eligible!.includes(id))
    : options;
  const { min, max } = bounds(choice);
  if (eligible.length === 0 || min !== max || min !== eligible.length) return null;
  const visible = visibleIDs(view, viewerID);
  if (!eligible.every((id) => visible.has(id))) return null;
  return eligible;
}

/**
 * loneCardSetText is the notice's line: "Necrogoyf: Llanowar Elves, your
 * only choice".
 */
export function loneCardSetText(choice: PendingChoiceView, ids: readonly string[]): string {
  const byID = new Map<string, CardView>((choice.options ?? []).map((o) => [o.instance_id, o]));
  const names = ids.map((id) => byID.get(id)?.name || "a card");
  const what =
    names.length === 1 ? `${names[0]}, your only choice` : `${names.join(", ")}, your only choices`;
  return choice.source ? `${choice.source}: ${what}` : `Chosen for you: ${what}`;
}

/**
 * loneCardSetNoticeRequest is the notice as a dock request: a status, not
 * a question, like ADR 0127's automatic-answer notice. A `step` request,
 * so it takes no keys and blocks nothing, and any other request
 * outranks it. There is nothing to undo: the answer was the only one.
 */
export function loneCardSetNoticeRequest(text: string): DockRequest {
  return {
    rank: "step",
    label: L.loneAnswerNotice,
    tag: "automatic",
    tone: "plain",
    question: text,
    live: true,
  };
}
