// @vitest-environment jsdom
//
// #4728 (owner pick: mockup A, "intercept arcs") and #4327 (a). A blocked
// attack stops at a shield node beside its blockers, with a count for two
// or more, and each blocker runs a short capped line into it; an unblocked
// one runs to the avatar ring with an arrowhead. Every attack line starts
// at a cap in the attacking seat's colour. Pointing at any end of a
// pairing brings it forward. The geometry itself is unit-tested in
// combatArrowGeometry.test.ts; this pins what is drawn.

import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { flushSync } from "svelte";

import CombatArrows from "./components/board/CombatArrows.svelte";
import { CombatCues } from "./combatCues.svelte";
import { seatColor } from "./colors";
import type { CardView, GameView } from "./protocol";
import { defaultSettings, settings } from "./settings";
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

// The table, board-relative: Opp's avatar and row at the top, mine below.
const RECTS: Record<string, [number, number, number, number]> = {
  opp: [480, 40, 40, 40],
  wall: [380, 100, 50, 70],
  elves: [440, 100, 50, 70],
  walker: [700, 100, 50, 70],
  bears: [400, 500, 50, 70],
  angel: [470, 500, 50, 70],
  ogre: [540, 100, 50, 70],
  me: [480, 700, 40, 40],
};

function rectFor(el: Element): DOMRect {
  const id = el.getAttribute("data-instance-id") ?? el.getAttribute("data-seat-id");
  const [left, top, width, height] = (id && RECTS[id]) || [0, 0, 1000, 800];
  return {
    left,
    top,
    width,
    height,
    right: left + width,
    bottom: top + height,
    x: left,
    y: top,
  } as DOMRect;
}

beforeEach(() => {
  hadAnimate = proto.animate;
  hadLength = svg.getTotalLength;
  proto.animate = () => ({ onfinish: null, oncancel: null, cancel() {} });
  svg.getTotalLength = () => 100;
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  Element.prototype.getBoundingClientRect = function (this: Element) {
    return rectFor(this);
  };
  settings.set(defaultSettings());
});

afterEach(() => {
  cleanup();
  proto.animate = hadAnimate;
  svg.getTotalLength = hadLength as never;
  Element.prototype.getBoundingClientRect = realRect;
  settings.set(defaultSettings());
  document.body.innerHTML = "";
});

const card = (id: string, controller: string, extra: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name: id,
    owner: controller,
    controller,
    type_line: "Creature — Test",
    ...extra,
  }) as unknown as CardView;

// Bears attacks Opp and is blocked by Wall and Elves; Angel attacks Opp
// unblocked. Ogre is Opp's, attacking me.
const scene = (): CardView[] => [
  card("bears", "me", { attacking_target: "opp" }),
  card("angel", "me", { attacking_target: "opp" }),
  card("wall", "opp", { blocking_target: "bears" }),
  card("elves", "opp", { blocking_target: "bears" }),
];

function mountArrows(cards: CardView[]) {
  const board = document.createElement("div");
  board.innerHTML =
    cards.map((c) => `<div data-instance-id="${c.instance_id}"></div>`).join("") +
    '<div data-seat-id="opp"></div><div data-seat-id="me"></div>';
  document.body.appendChild(board);
  const v = dockTestView({});
  v.battlefield = {
    kind: "battlefield",
    count: cards.length,
    cards,
  } as GameView["battlefield"];
  const r = render(
    CombatArrows as never,
    { view: v, boardEl: board, cues: new CombatCues() } as never,
  );
  return { ...r, board };
}

async function settle(): Promise<void> {
  await new Promise((res) => setTimeout(res, 40));
  flushSync();
}

describe("intercept arcs (#4728)", () => {
  // #8772: Chromium fires focusout as a focused node is removed, which
  // for a node Svelte removes is inside Svelte's own update. State
  // written there throws state_unsafe_mutation, so nothing may be
  // written before the update is over.
  it("clears the pairing after focusout, not during it", async () => {
    const { container, board } = mountArrows(scene());
    await settle();
    const wall = board.querySelector('[data-instance-id="wall"]')!;
    const before = container.innerHTML;
    wall.dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
    flushSync();
    const during = container.innerHTML;
    expect(during).not.toBe(before);
    wall.dispatchEvent(new FocusEvent("focusout", { bubbles: true }));
    flushSync();
    expect(container.innerHTML).toBe(during);
    await settle();
    expect(container.innerHTML).toBe(before);
    // Focus going from one end of a pairing to the other never drops it.
    wall.dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
    wall.dispatchEvent(new FocusEvent("focusout", { bubbles: true }));
    board
      .querySelector('[data-instance-id="bears"]')!
      .dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
    await settle();
    expect(container.innerHTML).not.toBe(before);
  });

  it("stops a blocked attack at one shield node with the blocker count", async () => {
    const { container } = mountArrows(scene());
    await settle();
    expect(container.querySelectorAll("path.attack")).toHaveLength(2);
    const nodes = container.querySelectorAll("g.node");
    expect(nodes).toHaveLength(1);
    expect(nodes[0]!.querySelector("text.count")!.textContent).toBe("×2");
    // Blocked: a dotted rest past the node and no arrowhead. Unblocked
    // Angel keeps its arrowhead.
    expect(container.querySelectorAll("path.rest")).toHaveLength(1);
    expect(container.querySelectorAll(".attack-line path.head")).toHaveLength(1);
  });

  it("does not search the board again for each creature in a wide attack", async () => {
    const searches = async (attackers: number): Promise<number> => {
      const cards = Array.from({ length: attackers }, (_, i) =>
        card(`a${i}`, "me", { attacking_target: "opp" }),
      );
      const real = Element.prototype.querySelectorAll;
      const realFrame = globalThis.requestAnimationFrame;
      let n = 0;
      // The arrows measure once a frame until the cards are still, so the
      // cost is counted for each frame, not for the whole wait.
      let frames = 0;
      globalThis.requestAnimationFrame = (cb) =>
        realFrame((t) => {
          frames++;
          cb(t);
        });
      Element.prototype.querySelectorAll = function (this: Element, sel: string) {
        if (sel.includes("data-")) n++;
        return real.call(this, sel);
      } as typeof real;
      try {
        const { container } = mountArrows(cards);
        await settle();
        expect(real.call(container, "path.attack")).toHaveLength(attackers);
      } finally {
        Element.prototype.querySelectorAll = real;
        globalThis.requestAnimationFrame = realFrame;
      }
      cleanup();
      document.body.innerHTML = "";
      expect(n).toBeGreaterThan(0);
      return n / frames;
    };
    expect(await searches(30)).toBe(await searches(2));
  });

  it("puts the node between the attacker and the blockers' row", async () => {
    const { container } = mountArrows(scene());
    await settle();
    const m = /translate\(([-\d.]+) ([-\d.]+)\)/.exec(
      container.querySelector("g.node")!.getAttribute("transform")!,
    );
    const y = Number(m![2]);
    expect(y).toBeGreaterThan(170); // the blockers' bottom edge
    expect(y).toBeLessThan(500); // the attacker's top edge
  });

  it("runs each blocker into the node with a flat cap, not to the attacker", async () => {
    const { container } = mountArrows(scene());
    await settle();
    const blocks = container.querySelectorAll<SVGPathElement>("path.block");
    expect(blocks).toHaveLength(2);
    expect(container.querySelectorAll(".block-line path.cap")).toHaveLength(2);
    for (const b of blocks) {
      // Starts under its blocker; ends well short of the attacker's tile.
      const [, , y1] = /^M ([-\d.]+) ([-\d.]+)/.exec(b.getAttribute("d")!)!;
      expect(Number(y1)).toBeCloseTo(173, 0);
      const end = b.getAttribute("d")!.split(" ").map(Number).slice(-1)[0]!;
      expect(end).toBeLessThan(400);
    }
  });

  it("anchors an unblocked attack on the avatar's ring, not its centre", async () => {
    const { container } = mountArrows([card("angel", "me", { attacking_target: "opp" })]);
    await settle();
    const d = container.querySelector("path.attack")!.getAttribute("d")!;
    const nums = d.match(/-?[\d.]+/g)!.map(Number);
    // Starts on the attacker's top edge, outside its art.
    expect(nums[1]).toBeLessThan(500);
    // Ends below the ring (centre y 60, radius 20 + pad), short of the tip.
    expect(nums[nums.length - 1]).toBeGreaterThan(86);
  });

  it("draws an attack on a planeswalker to its edge", async () => {
    const { container } = mountArrows([
      card("angel", "me", { attacking_target: "walker", attacking_target_kind: "planeswalker" }),
      card("walker", "opp", { type_line: "Legendary Planeswalker — Test" }),
    ]);
    await settle();
    expect(container.querySelectorAll("path.attack")).toHaveLength(1);
  });

  it("caps each attack in its attacking seat's colour (#4327 (a))", async () => {
    const { container } = mountArrows([
      card("angel", "me", { attacking_target: "opp" }),
      card("ogre", "opp", { attacking_target: "me" }),
    ]);
    await settle();
    const caps = [...container.querySelectorAll<SVGCircleElement>("circle.seat-cap")].map(
      (c) => c.style.fill,
    );
    expect(caps.sort()).toEqual([seatColor(0), seatColor(1)].sort());
  });

  it("brings the pointed-at pairing forward and dims the rest", async () => {
    const { container, board } = mountArrows(scene());
    await settle();
    const svgEl = container.querySelector("svg.arrows")!;
    expect(svgEl.classList.contains("focusing")).toBe(false);

    // A blocker is one end of Bears' pairing.
    board
      .querySelector('[data-instance-id="wall"]')!
      .dispatchEvent(new Event("pointerover", { bubbles: true }));
    flushSync();
    expect(svgEl.classList.contains("focusing")).toBe(true);
    const on = container.querySelectorAll(".line.on");
    // Bears' attack line and its two block lines.
    expect(on).toHaveLength(3);
    expect(container.querySelector("g.node")!.classList.contains("on")).toBe(true);

    // Opp's avatar is the end of both attacks.
    board
      .querySelector('[data-seat-id="opp"]')!
      .dispatchEvent(new Event("pointerover", { bubbles: true }));
    flushSync();
    expect(container.querySelectorAll(".attack-line.on")).toHaveLength(2);

    board.dispatchEvent(new Event("pointerleave"));
    flushSync();
    expect(svgEl.classList.contains("focusing")).toBe(false);
  });

  it("draws the lines on, and with reduced motion simply shows them", async () => {
    const drawn = mountArrows(scene());
    await settle();
    expect(
      drawn.container.querySelector<SVGPathElement>("path.attack")!.style.strokeDasharray,
    ).toBe("100");
    cleanup();
    document.body.innerHTML = "";

    settings.update((s) => ({ ...s, accessibility: { ...s.accessibility, reduceMotion: true } }));
    const still = mountArrows(scene());
    await settle();
    for (const p of still.container.querySelectorAll<SVGPathElement>("path.attack, path.block")) {
      expect(p.style.strokeDasharray).toBe("");
    }
  });
});
