// @vitest-environment jsdom
//
// S82 seam S9-06 (Ms. Bumbleflower): the head chef is public and moved
// only by the engine, so the seat that has it shows a read-only marker on
// every seat, its own included, and no other seat does.

import { describe, it, expect, afterEach } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { PlayerView } from "./protocol";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const seat = (headChef?: boolean): PlayerView =>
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
    head_chef: headChef,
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

describe("PlayerIdentity head chef", () => {
  it("shows no marker on a seat that is not the head chef", () => {
    const { container } = render(PlayerIdentity as never, props(seat(), false) as never);
    expect(container.querySelector(".marker.head-chef")).toBeNull();
  });

  it("shows a read-only marker on the head chef's seat, yours or an opponent's", () => {
    for (const isSelf of [false, true]) {
      const { container } = render(PlayerIdentity as never, props(seat(true), isSelf) as never);
      const marker = container.querySelector(".marker.head-chef");
      expect(marker, `isSelf=${isSelf}`).not.toBeNull();
      expect(marker?.tagName).toBe("SPAN");
      expect(marker?.getAttribute("aria-label")).toBe(L.headChef);
      cleanup();
    }
  });
});
