// @vitest-environment jsdom
//
// tableNews.render.test.ts: #9270, on the whole board: the announcer is there
// before the news is, and reads a frame that arrives after it.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: vi.fn() }));

import Board from "./components/board/Board.svelte";
import type { CardView, GameView, LogEvent } from "./protocol";
import { NEWS_HOLD_MS } from "./tableNews";
import { cleanup, flushSync, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  vi.useFakeTimers();
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const zone = (kind: string, cards: CardView[] = []) => ({ kind, count: cards.length, cards });
const goblin = {
  instance_id: "g1",
  name: "Raging Goblin",
  controller: "bob",
  owner: "bob",
  type_line: "Creature — Goblin",
} as CardView;

const view = (log: LogEvent[]): GameView =>
  ({
    id: "g",
    state: "active",
    seats: ["me", "bob"].map((id, n) => ({
      id,
      name: n ? "Bob" : "Me",
      seat: n,
      life: 40,
      library: zone("library"),
      hand: zone("hand"),
      graveyard: zone("graveyard"),
      command: zone("command"),
      commander_damage: {},
      life_history: [],
      mana_pool: [],
    })),
    battlefield: zone("battlefield", [goblin]),
    stack: zone("stack"),
    exile: zone("exile"),
    stack_items: [],
    pending_triggers: [],
    turn: {
      number: 3,
      active_seat: 1,
      priority_holder: 0,
      phase: "combat",
      step: "declare_attackers",
    },
    log,
  }) as unknown as GameView;

const attack = (seq: number): LogEvent => ({
  seq,
  kind: "attack",
  seat: 1,
  target_seat: 0,
  card_id: "g1",
  text: "",
});

function mount() {
  const r = render(
    Board as never,
    {
      view: view([attack(5)]),
      viewerID: "me",
      isAdmin: false,
      beatsPrimeKey: "live",
      sendAction: () => {},
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
  const region = () => r.container.querySelector<HTMLElement>("[data-table-news]");
  return { r, region, said: () => region()?.textContent?.trim() };
}

describe("the table's announcer", () => {
  it("reads an attack that arrives after it mounted, and again the next time", () => {
    const { r, region, said } = mount();
    const live = region();
    expect(live?.getAttribute("aria-live")).toBe("polite");
    expect(said()).toBe("");

    r.setProps({ view: view([attack(5), attack(6)]) } as never);
    expect(region()).toBe(live);
    expect(said()).toBe("Bob attacks you with Raging Goblin.");
    const line = live?.querySelector("span");

    // The same words are news again, so the node is a new one.
    r.setProps({ view: view([attack(5), attack(6), attack(7)]) } as never);
    expect(said()).toBe("Bob attacks you with Raging Goblin.");
    expect(live?.querySelector("span")).not.toBe(line);

    vi.advanceTimersByTime(NEWS_HOLD_MS);
    flushSync();
    expect(said()).toBe("");
  });

  it("says nothing about what a reconnect brings", () => {
    const { r, said } = mount();
    r.setProps({ beatsPrimeKey: "offline" } as never);
    r.setProps({ beatsPrimeKey: "live", view: view([attack(5), attack(6)]) } as never);
    expect(said()).toBe("");
  });
});
