// @vitest-environment jsdom
//
// #9267: while a target is being chosen, each stack item had "Target
// <spell>" and Counter side by side, and Counter (the manual one, which
// costs nothing) countered the spell the player meant to target. It is
// not offered while a prompt for a target is open, in any stack style,
// and the rest of the time it says what it is.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));

import Board from "./components/board/Board.svelte";
import { _resetForTests as resetDock } from "./dock";
import type { ActionType, CardView, GameView } from "./protocol";
import { defaultSettings, settings } from "./settings";
import type { StackStyle } from "./stackLane";
import { begin, cancel, targeting } from "./targeting";
import { dockTestView, nameOf } from "./test/dockView";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
});
afterEach(() => {
  cleanup();
  targeting.set(null);
  resetDock();
  settings.set(defaultSettings());
});

const card = (id: string, name: string, over: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name,
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Instant",
    ...over,
  }) as CardView;

const counterspell = card("cs", "Counterspell", {
  target_mode: "stack_spell",
  legal_targets: { cards: ["storm"], min: 1, max: 1 },
} as Partial<CardView>);

function board(style: StackStyle) {
  settings.set({
    ...defaultSettings(),
    display: { ...defaultSettings().display, stackStyle: style },
  });
  const spell = card("storm", "Lightning Bolt", { owner: "opp", controller: "opp" });
  const view = dockTestView({
    stack: { kind: "stack", count: 1, cards: [spell] },
    stack_items: [{ id: "storm", kind: "spell", controller: "opp", owner: "opp", card: spell }],
  } as unknown as Partial<GameView>);
  const sent: { type: ActionType; params?: unknown }[] = [];
  const r = render(
    Board as never,
    {
      view,
      viewerID: "me",
      isAdmin: false,
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
  const counter = () =>
    [...r.container.querySelectorAll<HTMLButtonElement>("button")].find((b) =>
      /^counter\b/i.test(nameOf(b)),
    );
  return { sent, counter };
}

describe("Counter on a stack item (#9267)", () => {
  for (const style of ["fan", "pile", "ribbon", "spotlight", "compact"] as const) {
    it(`${style}: is not offered while a target is chosen, and comes back`, () => {
      const { sent, counter } = board(style);
      expect(counter()?.title).toBe(
        "counter this item by hand: a manual action that costs nothing",
      );

      begin(counterspell, "stack_spell");
      flushSync();
      expect(counter()).toBeUndefined();

      cancel();
      flushSync();
      click(counter()!);
      expect(sent).toEqual([{ type: "counter_spell", params: { instance_id: "storm" } }]);
    });
  }
});
