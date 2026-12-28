// @vitest-environment jsdom
//
// playFirstPick.render.test.ts — #9374: a play-or-draw choice made while
// the connection is down shows as made, waits, and reaches the server
// when the table's state is fresh again, unless a newer one got there.

import { afterEach, describe, expect, it, vi } from "vitest";

import { L } from "./labels";
import type { MatchPoolView, MatchView, PlayerView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";
import PlayFirstHarness from "./test/PlayFirstHarness.svelte";

afterEach(cleanup);

const deck = Array.from({ length: 60 }, (_, i) => ({ instance_id: `c${i}`, name: "Mountain" }));
const pool = {
  seat: 1,
  player_id: "bob",
  deck,
  sideboard: [],
  registered: deck.map((c) => c.instance_id),
} as unknown as MatchPoolView;
const seats = [
  { id: "alice", seat: 0, name: "Alice" },
  { id: "bob", seat: 1, name: "Bob" },
] as PlayerView[];

/** The table after game `game`, with the choice as the server has it. */
function table(
  playFirst: boolean,
  choices: number,
  over: { game?: number; ready?: number[] } = {},
) {
  const match: MatchView = {
    best_of: 3,
    game: over.game ?? 1,
    wins: [1, 0],
    games: [{ winner_seat: 0, starting_seat: 0, turns: 6 }],
    sideboarding: {
      deadline: "2026-11-11T00:03:00Z",
      seconds_left: 125,
      ready: over.ready ?? [],
      chooser_seat: 1,
      play_first: playFirst,
      play_first_choices: choices || undefined,
      deck_min: 60,
      sideboard_max: 15,
      pools: [pool],
    },
  };
  return match;
}

function mount() {
  const send = vi.fn<(playFirst: boolean) => void>();
  const r = render(
    PlayFirstHarness as never,
    { match: table(true, 0), pool, seats, live: true, send } as never,
  );
  const radios = () => [
    ...r.container.querySelectorAll<HTMLInputElement>('input[name="play-first"]'),
  ];
  return {
    send,
    set: (props: { match?: MatchView; live?: boolean }) => {
      r.setProps(props as never);
      flushSync();
    },
    pick: (playFirst: boolean) => {
      radios()[playFirst ? 0 : 1].click();
      flushSync();
    },
    shown: () => (radios()[0].checked ? "play" : radios()[1].checked ? "draw" : "neither"),
    text: () => r.container.textContent ?? "",
    ready: () =>
      [...r.container.querySelectorAll("button")].find(
        (b) => b.textContent?.trim() === L.sideboardReady,
      )!,
  };
}

const WAITING = "Not connected. Your choice is sent as soon as you are back.";

describe("the play-or-draw choice", () => {
  it("goes at once while connected, and once", () => {
    const t = mount();
    t.pick(false);
    expect(t.send.mock.calls).toEqual([[false]]);
    expect(t.shown()).toBe("draw");
    expect(t.ready().disabled).toBe(false);
    expect(t.text()).not.toContain(WAITING);
    t.set({ match: table(false, 1) });
    t.set({ live: false });
    t.set({ live: true });
    expect(t.send).toHaveBeenCalledTimes(1);
    expect(t.shown()).toBe("draw");
  });

  it("waits out a lost connection, and holds Ready until it is sent", () => {
    const t = mount();
    t.set({ live: false });
    t.pick(false);
    expect(t.send).not.toHaveBeenCalled();
    expect(t.shown()).toBe("draw");
    expect(t.text()).toContain(WAITING);
    expect(t.ready().disabled).toBe(true);

    t.set({ live: true, match: table(true, 0) });
    expect(t.send.mock.calls).toEqual([[false]]);
    expect(t.shown()).toBe("draw");
    expect(t.text()).not.toContain(WAITING);
    expect(t.ready().disabled).toBe(false);
  });

  it("sends again a choice the drop took with it, but not one that landed", () => {
    const lost = mount();
    lost.pick(false);
    lost.set({ live: false });
    expect(lost.ready().disabled).toBe(true);
    lost.set({ live: true, match: table(true, 0) });
    expect(lost.send.mock.calls).toEqual([[false], [false]]);
    cleanup();

    const landed = mount();
    landed.pick(false);
    landed.set({ live: false });
    landed.set({ live: true, match: table(false, 1) });
    expect(landed.send).toHaveBeenCalledTimes(1);
    expect(landed.shown()).toBe("draw");
  });

  it("gives way to a newer choice from another tab, even back to the same value", () => {
    const t = mount();
    t.set({ live: false });
    t.pick(false);
    // The other tab chose to draw, then to play.
    t.set({ live: true, match: table(true, 2) });
    expect(t.send).not.toHaveBeenCalled();
    expect(t.shown()).toBe("play");
    expect(t.ready().disabled).toBe(false);
  });

  it("is over with the window it was made in, or once the player is ready", () => {
    for (const over of [{ game: 2 }, { ready: [1] }]) {
      const t = mount();
      t.set({ live: false });
      t.pick(false);
      t.set({ live: true, match: table(true, 0, over) });
      expect(t.send).not.toHaveBeenCalled();
      expect(t.shown()).toBe("play");
      cleanup();
    }
  });
});
