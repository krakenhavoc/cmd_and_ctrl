// @vitest-environment jsdom
//
// #4327: an attacker the viewer has staged (#3266) shows its line before
// the declaration is sent, dashed in the attack colour like a blocker
// still being collected for a group (#3898). Once the server has it as
// attacking, the solid arrow replaces the dashed one.

import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { flushSync } from "svelte";

import CombatArrows from "./components/board/CombatArrows.svelte";
import { CombatCues } from "./combatCues.svelte";
import type { CardView, GameView } from "./protocol";
import { seatColor } from "./colors";
import { dockTestView } from "./test/dockView";
import { cleanup, render } from "./test/render.svelte";

const proto = Element.prototype as unknown as { animate?: unknown };
const svg = SVGElement.prototype as unknown as { getTotalLength?: () => number };
const realRect = Element.prototype.getBoundingClientRect;
let hadAnimate: unknown;
let hadLength: unknown;

class FakeObserver {
  observe(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  hadAnimate = proto.animate;
  hadLength = svg.getTotalLength;
  proto.animate = () => ({ onfinish: null, oncancel: null, cancel() {} });
  svg.getTotalLength = () => 100;
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  Element.prototype.getBoundingClientRect = function () {
    return { left: 100, top: 50, width: 40, height: 60, right: 140, bottom: 110 } as DOMRect;
  };
});

afterEach(() => {
  cleanup();
  proto.animate = hadAnimate;
  svg.getTotalLength = hadLength as never;
  Element.prototype.getBoundingClientRect = realRect;
  document.body.innerHTML = "";
});

const creature = (id: string, extra: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name: id,
    owner: "me",
    controller: "me",
    type_line: "Creature — Wolf",
    ...extra,
  }) as unknown as CardView;

function mountArrows(
  cards: CardView[],
  staged: { attacker: string; target: string }[],
  over: Partial<GameView> = {},
) {
  const board = document.createElement("div");
  board.innerHTML =
    cards.map((c) => `<div data-instance-id="${c.instance_id}"></div>`).join("") +
    '<div data-seat-id="bob"></div><div data-instance-id="walker"></div>';
  document.body.appendChild(board);
  const v = dockTestView(over);
  v.seats = [...v.seats, { ...v.seats[1], id: "bob", name: "Bob", seat: 2 }];
  v.battlefield = {
    kind: "battlefield",
    count: cards.length,
    cards: [...cards, creature("walker", { controller: "bob", type_line: "Planeswalker" })],
  } as GameView["battlefield"];
  return render(
    CombatArrows as never,
    { view: v, boardEl: board, cues: new CombatCues(), staged } as never,
  );
}

async function settle(): Promise<void> {
  await new Promise((res) => setTimeout(res, 40));
  flushSync();
}

describe("staged attackers' lines (#4327)", () => {
  it("draws a dashed attack line from each staged attacker to its player or planeswalker", async () => {
    const { container } = mountArrows(
      [creature("w1"), creature("w2")],
      [
        { attacker: "w1", target: "bob" },
        { attacker: "w2", target: "walker" },
      ],
    );
    await settle();
    const lines = container.querySelectorAll("path.attack-pending");
    expect(lines).toHaveLength(2);
    // #4728: each is a pending line with its own arrowhead, cased.
    expect(container.querySelectorAll(".line.pending")).toHaveLength(2);
    expect(container.querySelectorAll(".line.pending path.head")).toHaveLength(2);
    expect(container.querySelectorAll(".line.pending path.casing")).toHaveLength(2);
    expect(container.querySelectorAll("path.attack")).toHaveLength(0);
  });

  it("caps each staged line in the attacking player's seat colour (#4327 (a))", async () => {
    const { container } = mountArrows([creature("w1")], [{ attacker: "w1", target: "bob" }]);
    await settle();
    const cap = container.querySelector<SVGCircleElement>(".line.pending circle.seat-cap");
    expect(cap).not.toBeNull();
    // "me" sits in seat 0: seatColor(0). The line itself stays --attack.
    expect(cap!.style.fill).toBe(seatColor(0));
    expect(container.querySelector("path.attack-pending")!.getAttribute("style") ?? "").not.toMatch(
      /stroke/,
    );
  });

  it("is never drawn on: the dash is the point", async () => {
    const { container } = mountArrows([creature("w1")], [{ attacker: "w1", target: "bob" }]);
    await settle();
    const line = container.querySelector<SVGPathElement>("path.attack-pending")!;
    expect(line.style.strokeDasharray).toBe("");
  });

  it("draws the solid arrow, not the dashed one, once the creature is attacking", async () => {
    const { container } = mountArrows(
      [creature("w1", { attacking_target: "bob" })],
      [{ attacker: "w1", target: "bob" }],
    );
    await settle();
    expect(container.querySelectorAll("path.attack-pending")).toHaveLength(0);
    expect(container.querySelectorAll("path.attack")).toHaveLength(1);
  });

  // #8789, CR 506.4c: it is still attacking, but it attacks nothing.
  it("draws no arrow to a planeswalker that has died, though its card is on screen", async () => {
    const { container } = mountArrows([creature("w1", { attacking_target: "dead" })], []);
    const pile = document.createElement("div");
    pile.dataset.instanceId = "dead";
    document.querySelector("[data-seat-id]")!.parentElement!.appendChild(pile);
    await settle();
    expect(container.querySelectorAll("path")).toHaveLength(0);
  });

  it("draws the arrow to a planeswalker still on the battlefield", async () => {
    const { container } = mountArrows([creature("w1", { attacking_target: "walker" })], []);
    await settle();
    expect(container.querySelectorAll("path.attack")).toHaveLength(1);
  });

  // #8974: the view keeps its last combat once the game is finished.
  it("draws no attack, block or staged line once the game is over or between games", async () => {
    const between = {
      match: {
        best_of: 3,
        game: 1,
        wins: [1, 0],
        sideboarding: {
          deadline: "2026-11-11T00:03:00Z",
          seconds_left: 125,
          ready: [],
          chooser_seat: 1,
          deck_min: 60,
          sideboard_max: 15,
        },
      },
    } satisfies Partial<GameView>;
    const cards = [
      creature("w1", { attacking_target: "bob" }),
      creature("b1", { controller: "bob", blocking_target: "w1" }),
      creature("w2"),
    ];
    const staged = [{ attacker: "w2", target: "bob" }];
    const live = mountArrows(cards, staged);
    await settle();
    expect(live.container.querySelectorAll(".line")).toHaveLength(3);
    cleanup();
    document.body.innerHTML = "";
    for (const over of [{ state: "ended" as const }, between]) {
      const { container } = mountArrows(cards, staged, over);
      await settle();
      expect(container.querySelectorAll("path")).toHaveLength(0);
      expect(container.querySelectorAll(".node")).toHaveLength(0);
      cleanup();
      document.body.innerHTML = "";
    }
  });

  it("draws nothing for a staged creature that has left the battlefield", async () => {
    const { container } = mountArrows([], [{ attacker: "w1", target: "bob" }]);
    await settle();
    expect(container.querySelectorAll("path")).toHaveLength(0);
  });

  // Turning a tablet: the board resizes once, then the rows refit their
  // cards over several frames. The line follows the creature to where it
  // ends up, with no new snapshot.
  it("follows a creature that is still moving after the board has resized", async () => {
    let left = 100;
    Element.prototype.getBoundingClientRect = function (this: Element) {
      const x = (this as HTMLElement).dataset?.instanceId === "w1" ? left : 0;
      return { left: x, top: 50, width: 40, height: 60, right: x + 40, bottom: 110 } as DOMRect;
    };
    const { container } = mountArrows([creature("w1")], [{ attacker: "w1", target: "bob" }]);
    const cap = () =>
      Number(container.querySelector(".line.pending circle.seat-cap")!.getAttribute("cx"));
    await settle();
    const before = cap();
    left = 400;
    await settle();
    expect(cap() - before).toBeCloseTo(300, 0);
  });
});
