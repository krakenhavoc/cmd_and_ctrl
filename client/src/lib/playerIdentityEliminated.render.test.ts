// @vitest-environment jsdom
//
// #8853: a player who is out of the game watches. Their own seat shows its
// numbers, without the steppers and the marker toggles.

import { describe, it, expect, afterEach } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { PlayerView } from "./protocol";
import { render, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const mount = (eliminated: boolean) =>
  render(
    PlayerIdentity as never,
    {
      seat: {
        id: "me",
        name: "Me",
        seat: 0,
        life: 14,
        poison: 3,
        library: { kind: "library", count: 0, cards: [] },
        hand: { kind: "hand", count: 0, cards: [] },
        graveyard: { kind: "graveyard", count: 0, cards: [] },
        command: { kind: "command", count: 0, cards: [] },
        commander_damage: {},
        life_history: [],
        eliminated,
      } as unknown as PlayerView,
      isSelf: true,
      isActive: false,
      hasPriority: false,
      attackTargetable: false,
      isMonarch: false,
      isInitiative: false,
      sendAction: () => {},
    } as never,
  ).container;

const CONTROLS =
  '[aria-label="gain 1 life"], [aria-label="lose 1 life"], [aria-label="gain 1 poison"], [aria-label="gain 1 energy"], [aria-label="toggle monarch"], [aria-label="toggle initiative"]';

describe("your own seat once you are eliminated", () => {
  it("has its controls while you play", () => {
    expect(mount(false).querySelectorAll(CONTROLS)).toHaveLength(6);
  });

  it("shows the numbers and no controls once you are out", () => {
    const c = mount(true);
    expect(c.querySelectorAll(CONTROLS)).toHaveLength(0);
    expect(c.querySelector(".life-chip .life")?.textContent).toBe("14");
    expect(c.querySelector(".marker.poison")?.textContent).toContain("3");
  });
});
