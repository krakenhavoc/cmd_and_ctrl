// @vitest-environment jsdom
//
// A flyer sways by about a pixel for as long as it stands. The arrows are
// measured on every frame of a follow (stillFrames.ts), and each of those
// frames wrote every line of a wide combat again, sway or not: with fifty
// attackers and blockers, one update to the table cost over a second.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { flushSync } from "svelte";

import CombatArrows from "./components/board/CombatArrows.svelte";
import { CombatCues } from "./combatCues.svelte";
import type { CardView, GameView } from "./protocol";
import { dockTestView } from "./test/dockView";
import { cleanup, render } from "./test/render.svelte";

const realRect = Element.prototype.getBoundingClientRect;
let queue: FrameRequestCallback[] = [];
/** Where each creature stands, by instance ID; everything else is at 0, 0. */
let at: Record<string, number> = {};

function frame(): void {
  const now = queue;
  queue = [];
  for (const cb of now) cb(0);
  flushSync();
}

beforeEach(() => {
  queue = [];
  at = {};
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => queue.push(cb));
  vi.stubGlobal("cancelAnimationFrame", () => {});
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe(): void {}
      disconnect(): void {}
    },
  );
  Element.prototype.getBoundingClientRect = function () {
    const x = at[(this as HTMLElement).dataset?.instanceId ?? ""] ?? 0;
    return { left: x, top: 200, width: 40, height: 60, right: x + 40, bottom: 260 } as DOMRect;
  };
});

afterEach(() => {
  cleanup();
  Element.prototype.getBoundingClientRect = realRect;
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

function mount(ids: string[]): HTMLElement {
  const board = document.createElement("div");
  board.innerHTML =
    ids.map((id) => `<div data-instance-id="${id}"></div>`).join("") +
    '<div data-seat-id="bob"></div>';
  document.body.appendChild(board);
  const v = dockTestView({});
  v.seats = [...v.seats, { ...v.seats[1], id: "bob", name: "Bob", seat: 2 }];
  const cards = ids.map(
    (id) =>
      ({
        instance_id: id,
        name: id,
        owner: "me",
        controller: "me",
        type_line: "Creature — Drake",
        attacking_target: "bob",
      }) as unknown as CardView,
  );
  v.battlefield = { kind: "battlefield", count: cards.length, cards } as GameView["battlefield"];
  return render(
    CombatArrows as never,
    { view: v, boardEl: board, cues: new CombatCues(), staged: [] } as never,
  ).container;
}

describe("combat arrows over swaying creatures", () => {
  it("draws a line again only when its creature moves", () => {
    const ids = Array.from({ length: 20 }, (_, i) => `d${i}`);
    ids.forEach((id, i) => (at[id] = 100 + i * 50));
    const container = mount(ids);
    frame();
    const lines = () =>
      [...container.querySelectorAll("path.attack")].map((p) => p.getAttribute("d"));
    expect(lines()).toHaveLength(20);

    const drawn = lines();
    const writes = vi.spyOn(Element.prototype, "setAttribute");
    // Every creature sways: a new position on every frame, within half a
    // pixel of where its line is drawn.
    for (let f = 0; f < 10; f++) {
      ids.forEach((id, i) => (at[id] = 100 + i * 50 + 0.4 * Math.sin(f + i)));
      frame();
    }
    expect(writes.mock.calls.filter(([name]) => name === "d")).toHaveLength(0);
    expect(lines()).toEqual(drawn);

    // One of them really moves: its line follows, and only its line.
    at.d3 += 30;
    frame();
    const moved = lines().flatMap((d, i) => (d === drawn[i] ? [] : [i]));
    expect(moved).toEqual([3]);
    writes.mockRestore();
  });
});
