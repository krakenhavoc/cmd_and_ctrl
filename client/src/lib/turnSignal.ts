// turnSignal.ts — #3342: tell a viewer in a background tab that the
// table is waiting on them, with the tab title and a dot on the favicon.
//
// "Waiting on you" is not defined here: it is the union of the signals
// the board already reads (priority.ts, timing.ts, openingRoll.ts and the
// pending-choice and discard queues the modals are driven by).

import { applyFavicon, rootFaviconColours } from "./favicon";
import { sideboardingOf } from "./match";
import { openingRollAsk, openingRollModel } from "./openingRoll";
import { controlledByViewer, controllerOfViewer } from "./playingAs";
import type { GameView } from "./protocol";
import { blockDeclarationPending, owesBlockDecision } from "./priority";
import { tableHeld } from "./tableWait";
import { hasPriority } from "./timing";

/**
 * True when the live game is waiting on this viewer's seat for something.
 * Priority alone is not that: `willPass` says the client is about to pass
 * it by itself (autopass, a timed bluff, a stack hold), and nobody can pass
 * while the table waits for someone else's answer.
 */
export function waitingOnViewer(
  view: GameView | null | undefined,
  viewerID: string | null,
  willPass = false,
): boolean {
  if (!view || !viewerID || view.state !== "active") return false;
  const seat = view.seats?.find((s) => s.id === viewerID);
  // While a bot plays the seat (ADR 0177), the table waits on the bot.
  if (!seat || seat.stand_in) return false;
  // Between two games of a match (ADR 0222) the board is the last game's,
  // its priority and its loser included; what is owed is saying ready.
  const sideboarding = sideboardingOf(view);
  if (sideboarding) return !sideboarding.ready.includes(seat.seat);
  if (seat.eliminated) return false;
  if (view.opening_roll) {
    const ask = openingRollAsk(openingRollModel(view), view.seats, seat.seat, false);
    return ask.kind === "roll" || ask.kind === "choose";
  }
  if (view.mulligans_open) return seat.mulligan_turn === true;
  if (view.pending_choices?.some((c) => c.chooser === viewerID)) return true;
  // ADR 0167: while another player plays this seat's turn, its decisions
  // are theirs, and the player of two seats is waited on for either.
  if (controllerOfViewer(view, viewerID)) return false;
  const played = controlledByViewer(view, viewerID)?.controlled;
  return [viewerID, ...(played ? [played] : [])].some(
    (id) =>
      (hasPriority(view, id) && !willPass && !tableHeld(view)) ||
      owesBlockDecision(view, id) ||
      blockDeclarationPending(view, id) ||
      (view.discard_pending?.[id] ?? 0) > 0,
  );
}

/** Whether the tab should be signalling: waiting on the viewer AND not looking. */
export function shouldSignal(
  view: GameView | null | undefined,
  viewerID: string | null,
  hidden: boolean,
  willPass = false,
): boolean {
  return hidden && waitingOnViewer(view, viewerID, willPass);
}

export const SIGNAL_PREFIX = "● Your turn — ";

/**
 * Put the signal on the document and return the function that takes it
 * off again. The icon goes back to what it was; the title only loses the
 * prefix, so a page change made meanwhile keeps its own title (#8782).
 */
export function showTurnSignal(doc: Document): () => void {
  const icon = doc.querySelector('link[rel="icon"]');
  const href = icon?.getAttribute("href") ?? null;
  doc.title = SIGNAL_PREFIX + doc.title;
  applyFavicon(doc, rootFaviconColours(doc), true);
  return () => {
    if (doc.title.startsWith(SIGNAL_PREFIX)) doc.title = doc.title.slice(SIGNAL_PREFIX.length);
    if (href !== null) icon?.setAttribute("href", href);
  };
}
