// gameOutcome.ts — ADR 0057 (#749): who won, and what the game-over
// banner says about it.
//
// The engine names the result on the wire (GameView.outcome) instead
// of leaving the client to infer it. An effect win (Felidar Sovereign,
// Laboratory Maniac, Thassa's Oracle) ends the game with the other
// seats STILL SEATED, so "the one seat left standing" is only a
// fallback — for a view with state "ended" and no outcome: a replay
// written before the engine recorded one, or a table an admin closed.

import { matchOf, matchOverText } from "./match";
import type { GameView, PlayerView } from "./protocol";

/**
 * The winning seat of an ended game, or null for a draw, an active
 * game, or an ended game with nobody to name.
 */
export function winnerOf(view: GameView | null | undefined): PlayerView | null {
  if (!view || view.state !== "ended") return null;
  const seats = view.seats ?? [];
  // ADR 0222 §3: a finished best-of-three's winner is the match's, who
  // need not have won its last game.
  const match = matchOf(view);
  if (match?.over) {
    return seats.find((s) => s.seat === match.winner_seat) ?? null;
  }
  const outcome = view.outcome;
  if (outcome) {
    if (outcome.kind !== "win" || !outcome.winner) return null;
    return seats.find((s) => s.id === outcome.winner) ?? null;
  }
  const survivors = seats.filter((s) => !s.eliminated);
  return survivors.length === 1 ? survivors[0] : null;
}

/**
 * S8-16: every winner of a game several players won at once, in seat
 * order; empty for any other view (one winner, a draw, an active game).
 */
export function winnersOf(view: GameView | null | undefined): PlayerView[] {
  if (!view || view.state !== "ended" || matchOf(view)?.over) return [];
  const ids = view.outcome?.kind === "win" ? (view.outcome.winners ?? []) : [];
  const seats = view.seats ?? [];
  return ids.flatMap((id) => seats.filter((s) => s.id === id));
}

/** "A", "A and B", "A, B and C". */
export function andList(names: string[]): string {
  if (names.length <= 1) return names.join("");
  return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

/**
 * The game-over banner's sentence (decided on 2026-09-17, option (b)):
 * the winner and, for an effect win, what won it.
 *
 *   "Alice wins the game — Felidar Sovereign"   an effect win
 *   "Alice wins the game."                       the last player standing
 *   "The game is a draw."                        everyone left lost at once
 *   "The game is a draw — Flow Engine's loop
 *    can't be stopped."                           a mandatory loop (CR 732.4)
 *   "The game is a draw — Divine Intervention."  an effect's draw (CR 104.4c)
 *   "Game ended — no survivors."                 an ended view with nobody to name
 *   "Alice wins the match 2–1."                  a finished best-of-three (match.ts)
 *   "Alice and Carol win the game — Team-Up!"    several winners at once (S8-16)
 *
 * The winner's name is left to the caller, which renders it in bold
 * beside the seat colour; this returns the text AFTER the name, or the
 * whole sentence when there is no winner.
 */
export function gameOverText(view: GameView | null | undefined): {
  winner: PlayerView | null;
  text: string;
} {
  const winner = winnerOf(view);
  const outcome = view?.outcome;
  // ADR 0222 §3: a finished best-of-three is a match won, with its
  // score: "Alice wins the match 2–1."
  const match = matchOf(view);
  if (view && match?.over) {
    return { winner, text: matchOverText(match, view.seats ?? []) };
  }
  const several = winnersOf(view);
  if (several.length > 1) {
    const names = andList(several.map((s) => s.name));
    // ADR 0252 §3: a Star table's shared win.
    if (outcome?.cause === "star_enemies_out") {
      return { winner: null, text: `${names} win the game — both of their enemies are out.` };
    }
    const how = outcome?.source_name ? ` — ${outcome.source_name}` : ".";
    return { winner: null, text: `${names} win the game${how}` };
  }
  if (winner) {
    if (outcome?.cause === "star_enemies_out") {
      return { winner, text: "wins the game — both of their enemies are out." };
    }
    if (outcome?.cause === "effect" && outcome.source_name) {
      return { winner, text: `wins the game — ${outcome.source_name}` };
    }
    return { winner, text: "wins the game." };
  }
  if (outcome?.kind === "draw" && outcome.cause === "mandatory_loop") {
    const loop = outcome.source_name ? `${outcome.source_name}'s loop` : "a loop";
    return { winner: null, text: `The game is a draw — ${loop} can't be stopped.` };
  }
  if (outcome?.kind === "draw" && outcome.cause === "draw_effect" && outcome.source_name) {
    return { winner: null, text: `The game is a draw — ${outcome.source_name}.` };
  }
  if (outcome?.kind === "draw") return { winner: null, text: "The game is a draw." };
  return { winner: null, text: "Game ended — no survivors." };
}

/**
 * Which cue the viewer hears as the game ends: "win" for the winner,
 * "loss" for every other seat — a draw is not a win — and nothing for
 * a spectator (no viewer ID), whose outcome it isn't.
 */
export function endCueFor(
  view: GameView | null | undefined,
  viewerID: string | null,
): "win" | "loss" | null {
  if (!viewerID) return null;
  if (winnersOf(view).some((s) => s.id === viewerID)) return "win";
  return winnerOf(view)?.id === viewerID ? "win" : "loss";
}
