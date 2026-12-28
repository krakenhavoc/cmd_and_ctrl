// @vitest-environment jsdom
//
// #9286: in a spell that asks for its targets one after another, a wrong
// first pick could only be fixed by cancelling the cast. From the second
// step on there is a Back button beside Cancel. It reopens the step before
// with its picks still chosen; steps nobody was asked stay skipped.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

vi.mock("./sounds", () => ({ play: () => {} }));

import ActionDock from "./components/board/ActionDock.svelte";
import Board from "./components/board/Board.svelte";
import { _resetForTests as resetDock, pushDockRequest } from "./dock";
import { L } from "./labels";
import type { ActionType, CardView, GameView } from "./protocol";
import {
  back,
  begin,
  cancel,
  confirm,
  pickPlayer,
  targeting,
  type TargetingMode,
} from "./targeting";
import { targetingRequest } from "./targetingDock";
import { barButton, barPrimary, dockTestView, nameOf } from "./test/dockView";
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
});

interface Clause {
  players?: string[];
  cards?: string[];
  min: number;
  max: number;
  label: string;
  divide?: { total: number };
}

const spell = (clauses: Clause[]): CardView =>
  ({
    instance_id: "spell",
    name: "Fan the Flames",
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Sorcery",
    target_mode: "any",
    legal_targets: clauses[0],
    clauses,
  }) as unknown as CardView;

function table() {
  const bear = (id: string, name: string) =>
    ({
      instance_id: id,
      name,
      owner: "opp",
      controller: "opp",
      known_by_you: true,
      type_line: "Creature — Bear",
      power: 2,
      toughness: 2,
    }) as unknown as CardView;
  const view = dockTestView({
    battlefield: {
      kind: "battlefield",
      count: 2,
      cards: [bear("ox", "Ox"), bear("elk", "Elk")],
    } as GameView["battlefield"],
  });
  const sent: { type: ActionType; params?: unknown }[] = [];
  render(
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
  render(
    ActionDock as never,
    {
      view,
      viewerHasPriority: true,
      viewerIsActive: true,
      autopassEnabled: false,
      onPassPriority: () => {},
      onPassTurn: () => {},
      onToggleAutopass: () => {},
      onSize: () => {},
    } as never,
  );
  // Game.svelte's half: the dock's request, built from each state.
  const prompt = () => {
    resetDock();
    const t = get(targeting);
    if (t)
      pushDockRequest(
        targetingRequest(t, view, {
          onDone: confirm,
          onCancel: cancel,
          onBack: back,
          onPlayer: pickPlayer,
        }),
      );
    flushSync();
  };
  const pick = (name: string) => {
    prompt();
    click([...document.querySelectorAll("button")].find((b) => nameOf(b) === `Target ${name}`)!);
    prompt();
  };
  const press = (name: string) => {
    prompt();
    click(barButton(name)!);
    prompt();
  };
  return { sent, prompt, pick, press };
}

const start = (clauses: Clause[]) => {
  begin(spell(clauses), "any" as TargetingMode);
  flushSync();
};
const who = ["me", "opp"];
const one = (label: string): Clause => ({ players: who, min: 1, max: 1, label });

describe("Back in a walk of several targets (#9286)", () => {
  it("is offered from the second step on, and has no key of its own", () => {
    const t = table();
    start([one("first"), one("second")]);
    t.prompt();
    expect(barButton(L.targetBack)).toBeNull();
    t.pick("Opp");
    expect(barButton(L.targetBack)!.hasAttribute("aria-keyshortcuts")).toBe(false);
    expect(barButton("Cancel")!.getAttribute("aria-keyshortcuts")).toBe("Escape");
  });

  it("reopens the first step with its pick, which another pick replaces", () => {
    const t = table();
    start([one("first"), one("second")]);
    t.pick("Opp");
    t.press(L.targetBack);
    expect(get(targeting)?.label).toBe("first");
    expect(get(targeting)?.picked).toEqual([{ kind: "player", id: "opp" }]);
    expect(barButton(L.targetBack)).toBeNull();
    t.pick("Me");
    expect(get(targeting)?.label).toBe("second");
    t.pick("Opp");
    expect(t.sent).toEqual([
      {
        type: "cast_spell",
        params: {
          instance_id: "spell",
          targets: [
            { kind: "player", id: "me", mode: 0, slot: 0 },
            { kind: "player", id: "opp", mode: 0, slot: 1 },
          ],
        },
      },
    ]);
  });

  it("Done keeps the pick of the reopened step", () => {
    const t = table();
    start([one("first"), one("second")]);
    t.pick("Opp");
    t.press(L.targetBack);
    expect(barPrimary()!.disabled).toBe(false);
    t.press("Done");
    expect(get(targeting)?.label).toBe("second");
    expect(get(targeting)?.done).toEqual([{ kind: "player", id: "opp", mode: 0, slot: 0 }]);
  });

  it("goes back a step at a time, past one that had nothing to ask", () => {
    const t = table();
    start([
      one("first"),
      { cards: [], min: 0, max: 1, label: "nothing" },
      one("third"),
      one("4th"),
    ]);
    t.pick("Opp");
    expect(get(targeting)?.label).toBe("third");
    t.pick("Me");
    t.press(L.targetBack);
    expect(get(targeting)?.label).toBe("third");
    t.press(L.targetBack);
    expect(get(targeting)?.label).toBe("first");
    expect(get(targeting)?.done).toEqual([]);
  });

  it("drops a division: the step before it asks for the shares again", () => {
    const t = table();
    start([
      { cards: ["ox", "elk"], min: 1, max: 2, label: "divided", divide: { total: 4 } },
      one("second"),
    ]);
    const picked = ["ox", "elk"].map((id) => ({ kind: "card" as const, id }));
    targeting.update((s) => ({ ...s!, picked }));
    // The shares are asked in the division sheet, whose bar confirms them.
    resetDock();
    confirm();
    flushSync();
    click(barPrimary()!);
    t.prompt();
    expect(get(targeting)?.label).toBe("second");
    expect(get(targeting)?.distribution).toEqual({ ox: 2, elk: 2 });
    t.press(L.targetBack);
    const s = get(targeting)!;
    expect(s.label).toBe("divided");
    expect(s.picked.map((p) => p.id)).toEqual(["ox", "elk"]);
    expect(s.distribution).toBeUndefined();
    expect(s.done).toEqual([]);
  });
});
