// @vitest-environment jsdom
//
// #9271: what a screen reader gets from a player's panel. Each marker is an
// image named in full, number included, and the player says it is a legal
// target or picked, in the words a card uses.

import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));

import Hand from "./components/board/Hand.svelte";
import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { CardView, PlayerView } from "./protocol";
import { resetSettings, updateSettings } from "./settings";
import { begin, cancel, targeting, togglePick } from "./targeting";
import { cleanup, flushSync, render } from "./test/render.svelte";

afterEach(() => {
  cancel();
  cleanup();
  resetSettings();
});

const zone = (kind: string) => ({ kind, count: 0, cards: [] });
const seat = (over: Partial<PlayerView> = {}): PlayerView =>
  ({
    id: "mara",
    name: "Mara",
    seat: 1,
    life: 40,
    library: zone("library"),
    hand: zone("hand"),
    graveyard: zone("graveyard"),
    command: zone("command"),
    commander_damage: {},
    life_history: [],
    ...over,
  }) as unknown as PlayerView;

const mount = (over: Partial<PlayerView> = {}, props: Record<string, unknown> = {}) =>
  render(
    PlayerIdentity as never,
    {
      seat: seat(over),
      isSelf: false,
      isActive: false,
      hasPriority: false,
      attackTargetable: false,
      isMonarch: false,
      isInitiative: false,
      sendAction: () => {},
      ...props,
    } as never,
  );

describe("a player's markers", () => {
  it("are images named with their number", () => {
    const { container } = mount(
      { poison: 9, energy: 3, speed: 2, coolness: 40, counters: { experience: 3, ticket: 2 } },
      { isMonarch: true, handCount: 8 },
    );
    const names = [...container.querySelectorAll(".marker")].map(
      (m) => `${m.getAttribute("role")} ${m.getAttribute("aria-label")}`,
    );
    expect(names).toEqual([
      "img 8 cards in hand",
      "img monarch",
      "img 9 poison",
      "img 3 energy",
      "img 3 experience",
      "img 2 tickets",
      "img speed 2",
      "img 40% coolness",
    ]);
  });

  it("say what your own two steppers count", () => {
    const { container } = mount({ poison: 1, energy: 4 }, { isSelf: true });
    const counts = [...container.querySelectorAll(".counter-val")].map((c) => c.textContent);
    expect(counts).toEqual(["1 poison", "4 energy"]);
  });
});

describe("a player as a target", () => {
  it("says legal target, then picked", () => {
    const { container } = mount();
    const said = () => container.querySelector("[data-seat-id]")?.getAttribute("aria-description");
    expect(said()).toBeNull();
    begin(
      {
        instance_id: "bolt",
        name: "Two Bolts",
        legal_targets: { min: 1, max: 2, players: ["mara", "theo"], cards: [] },
      } as unknown as CardView,
      "any",
    );
    flushSync();
    expect(said()).toBe("legal target");
    targeting.update((t) => t && togglePick(t, { kind: "player", id: "mara" }));
    flushSync();
    expect(said()).toBe("picked");
  });
});

describe("an opponent's hand", () => {
  const known = { instance_id: "k", name: "Island", known_by_you: true } as CardView;
  const slots = () => {
    const { container } = render(
      Hand as never,
      { hand: { kind: "hand", count: 3, cards: [known] }, isSelf: false } as never,
    );
    return [...container.querySelectorAll(".hand-slot")].map((s) => s.getAttribute("aria-hidden"));
  };

  it("leaves the backs to the count, and keeps a card you know", () => {
    expect(slots()).toEqual([null, "true", "true"]);
  });

  it("keeps the backs when no count is shown", () => {
    updateSettings("display", "showOpponentHandCount", false);
    expect(slots()).not.toContain("true");
  });
});
