// @vitest-environment jsdom
//
// S82 #5458 (Rainbow Dash): a player's coolness is public, so the seat
// shows it on every seat, its own included, as a small chip beside the
// other player markers. Nothing at 0%, and the chip is marked at 100%.

import { describe, it, expect, afterEach } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { PlayerView } from "./protocol";
import { coolnessTitle } from "./coolness";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const seat = (coolness?: number): PlayerView =>
  ({
    id: "me",
    name: "Me",
    seat: 0,
    life: 40,
    library: { kind: "library", count: 0, cards: [] },
    hand: { kind: "hand", count: 0, cards: [] },
    graveyard: { kind: "graveyard", count: 0, cards: [] },
    command: { kind: "command", count: 0, cards: [] },
    commander_damage: {},
    life_history: [],
    coolness,
  }) as unknown as PlayerView;

const props = (s: PlayerView, isSelf: boolean) => ({
  seat: s,
  isSelf,
  isActive: false,
  hasPriority: false,
  attackTargetable: false,
  isMonarch: false,
  isInitiative: false,
  sendAction: () => {},
});

describe("PlayerIdentity coolness", () => {
  it("shows no chip at 0% cool", () => {
    const { container } = render(PlayerIdentity as never, props(seat(), false) as never);
    expect(container.querySelector(".marker.coolness")).toBeNull();
  });

  it("shows the percentage on an opponent's seat and on your own", () => {
    for (const isSelf of [false, true]) {
      const { container } = render(PlayerIdentity as never, props(seat(40), isSelf) as never);
      const chip = container.querySelector(".marker.coolness");
      expect(chip, `isSelf=${isSelf}`).not.toBeNull();
      expect(chip?.textContent).toContain("40%");
      expect(chip?.classList.contains("max")).toBe(false);
      expect(chip?.getAttribute("title")).toBe(coolnessTitle(40));
      expect(chip?.getAttribute("aria-label")).toBe(L.coolness(40));
      cleanup();
    }
  });

  it("marks 100% cool", () => {
    const { container } = render(PlayerIdentity as never, props(seat(120), false) as never);
    const chip = container.querySelector(".marker.coolness");
    expect(chip?.classList.contains("max")).toBe(true);
    expect(chip?.getAttribute("title")).toContain("120% cool");
  });
});

describe("coolnessTitle", () => {
  it("is empty at 0% and names the threshold at 100%", () => {
    expect(coolnessTitle(0)).toBe("");
    expect(coolnessTitle(20)).toContain("20% cool");
    expect(coolnessTitle(100)).toContain("Sonic Rainboom");
  });
});
