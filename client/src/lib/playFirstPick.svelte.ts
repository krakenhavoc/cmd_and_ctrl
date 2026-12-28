// playFirstPick.svelte.ts — the play-or-draw choice between two games of
// a match, held until the server has it (#9374).
//
// The choice is one click, and a click made while the connection is down
// used to move the radio and go nowhere. It is held here, shown as the
// player made it, and sent once the table's state is fresh again. It is
// dropped as soon as the server has taken a choice since: this one
// landed, or a newer one was made in another tab. The server's count of
// choices says so, because the value alone can't.

import { untrack } from "svelte";
import type { MatchView } from "./protocol";

export interface PlayFirstTable {
  match: MatchView | null;
  /** The viewer's seat, or null for someone watching. */
  seat: number | null;
  /** Connected, with a frame from this connection on screen. */
  live: boolean;
}

interface Held {
  playFirst: boolean;
  /** The match's game and the server's count when it was made. */
  game: number;
  choices: number;
  sent: boolean;
}

/** Create one while a component is being set up: it holds an effect. */
export class PlayFirstPick {
  #held = $state.raw<Held | null>(null);
  readonly #table: () => PlayFirstTable;

  /** The held choice while it is still the newest one. */
  readonly #current = $derived.by(() => {
    const held = this.#held;
    const { match, seat } = this.#table();
    const window = match?.sideboarding;
    if (!held || !match || !window || seat === null) return null;
    const stands =
      match.game === held.game &&
      (window.play_first_choices ?? 0) === held.choices &&
      window.chooser_seat === seat &&
      !window.ready.includes(seat);
    return stands ? held : null;
  });

  constructor(table: () => PlayFirstTable, send: (playFirst: boolean) => void) {
    this.#table = table;
    $effect(() => {
      const held = this.#held;
      const current = this.#current;
      const { live } = this.#table();
      if (!held) return;
      if (!current) {
        this.#held = null;
      } else if (live !== current.sent) {
        // A drop may have taken a sent choice with it, so it is unsent.
        this.#held = { ...current, sent: live };
        if (live) untrack(() => send(current.playFirst));
      }
    });
  }

  /** The choice to show. */
  get playFirst(): boolean {
    return this.#current?.playFirst ?? this.#table().match?.sideboarding?.play_first !== false;
  }

  /** Whether a choice is waiting for the connection. */
  get unsent(): boolean {
    return this.#current !== null && !this.#table().live;
  }

  choose(playFirst: boolean): void {
    const match = this.#table().match;
    if (!match?.sideboarding) return;
    const choices = match.sideboarding.play_first_choices ?? 0;
    this.#held = { playFirst, game: match.game, choices, sent: false };
  }
}
