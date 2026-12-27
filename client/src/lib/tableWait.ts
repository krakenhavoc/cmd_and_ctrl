// tableWait.ts — #8786: who the table is waiting for while a prompt is
// open.
//
// The engine refuses every pass while a prompt that holds the table is
// unanswered (ADR 0018 §6, choice_gate.go), whoever has priority. So the
// seat with priority has nothing to press, and what every seat wants to
// know is who is answering. `blocks_table` on the prompt is the engine's
// own answer to "does the table wait for this one?"; nothing here works it
// out from the prompt's kind.
//
// Public state only: every seat's view carries each open prompt with its
// kind and its chooser. A prompt whose words are private (`private_text`)
// arrives without its source, and the line then says only "to choose".

import { findCardView } from "./commanderReturn";
import { nameList } from "./openingRoll";
import type { GameView, PendingChoiceView } from "./protocol";

/** The open prompts the table waits for, in the order they were asked. */
function blocking(view: GameView | null | undefined): PendingChoiceView[] {
  return (view?.pending_choices ?? []).filter((c) => c.blocks_table === true);
}

/** Is every pass refused until somebody answers a prompt? */
export function tableHeld(view: GameView | null | undefined): boolean {
  return blocking(view).length > 0;
}

/**
 * tableWaitLine is "waiting for Dev to answer Consecrated Sphinx", or ""
 * when the table waits for no prompt. The cleanup discard (CR 402.2) is
 * not a prompt on the wire but holds the table the same way, and counts.
 */
export function tableWaitLine(view: GameView | null | undefined): string {
  if (!view) return "";
  const open = blocking(view);
  if (open.length > 0) {
    const who = names(
      view,
      open.map((c) => c.chooser),
    );
    return who.length > 0 ? `waiting for ${nameList(who)} to ${doing(view, open)}` : "";
  }
  const discarding = names(view, discarders(view));
  return discarding.length > 0 ? `waiting for ${nameList(discarding)} to discard` : "";
}

/**
 * tableWaitShort is the same for a narrow header: "waiting for Dev", or
 * "waiting for you" when the viewer is one of those answering.
 */
export function tableWaitShort(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
): string {
  const open = blocking(view);
  if (!view || open.length === 0) return "";
  if (open.some((c) => c.chooser === viewerID)) return "waiting for you";
  const who = names(
    view,
    open.map((c) => c.chooser),
  );
  return who.length > 0 ? `waiting for ${nameList(who)}` : "";
}

function discarders(view: GameView): string[] {
  return Object.entries(view.discard_pending ?? {})
    .filter(([, n]) => n > 0)
    .map(([id]) => id);
}

function names(view: GameView, ids: readonly string[]): string[] {
  const out: string[] = [];
  for (const s of view.seats ?? []) {
    if (ids.includes(s.id)) out.push(s.game_name || s.display_name || s.name);
  }
  return out;
}

// What they are doing, when every open prompt is the same thing.
function doing(view: GameView, open: readonly PendingChoiceView[]): string {
  if (open.every((c) => c.kind === "damage_assignment")) return "assign combat damage";
  const sources = new Set(open.map((c) => c.source));
  if (sources.size !== 1 || open.some((c) => c.private_text)) return "choose";
  const [source] = sources;
  const card =
    findCardView(view, source) ??
    view.stack?.cards?.find((c) => source !== undefined && c.instance_id === source);
  return card?.name ? `answer ${card.name}` : "choose";
}
