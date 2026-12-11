// #4728 intercept arcs: the pure geometry CombatArrows.svelte draws with
// (lib/combatBeats.ts, "Intercept arcs").

import { describe, expect, it } from "vitest";

import {
  ARC_END_PAD,
  ARC_RING_PAD,
  ARC_START_PAD,
  INTERCEPT_GAP,
  NODE_RADIUS,
  arcEndDirection,
  arcFromPoints,
  attackArc,
  blockEnds,
  blockLine,
  bowControl,
  capPath,
  edgePoint,
  ghostGeometry,
  headPath,
  interceptT,
  nodeEntry,
  qPoint,
  rectCentre,
  resolveArrow,
  splitArc,
  trimEnd,
  unionRect,
  type ArrowGeometry,
  type CachedArrow,
  type Rect,
} from "./combatBeats";

const close = (a: number, b: number, eps = 1e-6) => expect(Math.abs(a - b)).toBeLessThan(eps);

const attacker: Rect = { x: 400, y: 500, w: 50, h: 70 };
const avatar: Rect = { x: 480, y: 40, w: 40, h: 40 };
const wall: Rect = { x: 380, y: 100, w: 50, h: 70 };
const elves: Rect = { x: 440, y: 100, w: 50, h: 70 };

describe("edgePoint", () => {
  it("leaves a rect on the side facing the point, plus the pad", () => {
    expect(edgePoint(attacker, { x: 425, y: 0 }, 4)).toEqual({ x: 425, y: 496 });
    expect(edgePoint(attacker, { x: 1000, y: 535 }, 0)).toEqual({ x: 450, y: 535 });
  });

  it("leaves a round anchor on its inscribed circle", () => {
    const p = edgePoint(avatar, { x: 500, y: 600 }, 6, true);
    expect(p).toEqual({ x: 500, y: 60 + 20 + 6 });
    const q = edgePoint(avatar, { x: 600, y: 160 }, 0, true);
    close(Math.hypot(q.x - 500, q.y - 60), 20);
  });

  it("is the centre when the point is the centre", () => {
    expect(edgePoint(attacker, rectCentre(attacker), 4)).toEqual(rectCentre(attacker));
  });
});

describe("bowControl", () => {
  it("bows towards the board's vertical centre line", () => {
    // A line on the left half bows right; on the right half, left.
    expect(bowControl({ x: 100, y: 500 }, { x: 200, y: 100 }, 500).x).toBeGreaterThan(150);
    expect(bowControl({ x: 900, y: 500 }, { x: 800, y: 100 }, 500).x).toBeLessThan(850);
  });

  it("bows a level line up, away from the hand", () => {
    expect(bowControl({ x: 100, y: 300 }, { x: 300, y: 300 }, 200).y).toBeLessThan(300);
    expect(bowControl({ x: 300, y: 300 }, { x: 100, y: 300 }, 900).y).toBeLessThan(300);
  });

  it("bows by a fraction of the chord", () => {
    const c = bowControl({ x: 0, y: 0 }, { x: 0, y: 100 }, 500, 0.16);
    expect(c).toEqual({ x: 16, y: 50 });
  });
});

describe("splitArc and qPoint", () => {
  const g: ArrowGeometry = { x1: 0, y1: 0, cx: 50, cy: 100, x2: 100, y2: 0 };

  it("cuts an arc into two arcs that meet on it", () => {
    const { first, second } = splitArc(g, 0.3);
    const at = qPoint(g, 0.3);
    close(first.x2, at.x);
    close(first.y2, at.y);
    expect({ x: second.x1, y: second.y1 }).toEqual({ x: first.x2, y: first.y2 });
    // Each half traces the original: its midpoint is on the arc.
    const m1 = qPoint(first, 0.5);
    const o1 = qPoint(g, 0.15);
    close(m1.x, o1.x);
    close(m1.y, o1.y);
    const m2 = qPoint(second, 0.5);
    const o2 = qPoint(g, 0.65);
    close(m2.x, o2.x);
    close(m2.y, o2.y);
  });

  it("travels along the end tangent", () => {
    const u = arcEndDirection(g);
    close(u.x, 50 / Math.hypot(50, 100));
    close(u.y, -100 / Math.hypot(50, 100));
  });

  it("falls back to the chord when the control is on the end", () => {
    const u = arcEndDirection({ x1: 0, y1: 0, cx: 10, cy: 0, x2: 10, y2: 0 });
    expect(u).toEqual({ x: 1, y: 0 });
  });
});

describe("attackArc", () => {
  it("runs from the attacker's edge to the avatar's ring, clear of both", () => {
    const g = attackArc(attacker, avatar, { round: true, midX: 500 });
    // The start is outside the attacker's box, its pad along the ray.
    expect(g.y1).toBeLessThan(attacker.y);
    expect(g.y1).toBeGreaterThanOrEqual(attacker.y - ARC_START_PAD - 1e-6);
    // The tip is on the ring plus its pad, never in the avatar.
    close(Math.hypot(g.x2 - 500, g.y2 - 60), 20 + ARC_RING_PAD);
  });

  it("ends a card target at its edge", () => {
    const walker: Rect = { x: 700, y: 100, w: 50, h: 70 };
    const g = attackArc(attacker, walker, { round: false, midX: 500 });
    const inside = (p: { x: number; y: number }, r: Rect) =>
      p.x > r.x && p.x < r.x + r.w && p.y > r.y && p.y < r.y + r.h;
    expect(inside({ x: g.x2, y: g.y2 }, walker)).toBe(false);
    // Within the pad of the edge it faces (the pad runs along the ray).
    const dx = Math.max(walker.x - g.x2, 0, g.x2 - (walker.x + walker.w));
    const dy = Math.max(walker.y - g.y2, 0, g.y2 - (walker.y + walker.h));
    expect(Math.hypot(dx, dy)).toBeGreaterThan(0);
    expect(Math.hypot(dx, dy)).toBeLessThanOrEqual(ARC_END_PAD + 1e-6);
  });

  it("leaves and arrives along its own curve", () => {
    const g = attackArc(attacker, avatar, { round: true, midX: 500 });
    // The end direction points into the avatar's centre side.
    const u = arcEndDirection(g);
    expect(u.y).toBeLessThan(0);
  });
});

describe("interceptT", () => {
  const arc = attackArc(attacker, avatar, { round: true, midX: 500 });

  it("puts the node just under the blockers' row when the attacker comes from below", () => {
    const t = interceptT(arc, attacker, [wall, elves]);
    const p = qPoint(arc, t);
    close(p.y, 170 + INTERCEPT_GAP, 2);
    expect(t).toBeGreaterThanOrEqual(0.05);
    expect(t).toBeLessThanOrEqual(0.9);
  });

  it("splits a gap narrower than two gaps, so the node covers neither row", () => {
    const near: Rect = { x: 400, y: 200, w: 50, h: 70 };
    const up = attackArc(near, avatar, { round: true, midX: 500 });
    const p = qPoint(up, interceptT(up, near, [wall, elves]));
    // Blockers end at 170, the attacker starts at 200: halfway is 185.
    close(p.y, 185, 2);
  });

  it("puts it over their row when the attacker comes from above", () => {
    const top: Rect = { x: 400, y: 20, w: 50, h: 70 };
    const me: Rect = { x: 480, y: 700, w: 40, h: 40 };
    const myWall: Rect = { x: 420, y: 520, w: 50, h: 70 };
    const down = attackArc(top, me, { round: true, midX: 500 });
    const p = qPoint(down, interceptT(down, top, [myWall]));
    close(p.y, 520 - INTERCEPT_GAP, 2);
  });

  it("puts it beside them when the attacker is level with them", () => {
    const left: Rect = { x: 20, y: 300, w: 50, h: 70 };
    const right: Rect = { x: 900, y: 300, w: 40, h: 40 };
    const blocker: Rect = { x: 700, y: 290, w: 50, h: 70 };
    const across = attackArc(left, right, { round: true, midX: 500 });
    const p = qPoint(across, interceptT(across, left, [blocker]));
    close(p.x, 700 - INTERCEPT_GAP, 3);
  });

  it("keeps the node off both ends when the arc never reaches the line", () => {
    const far: Rect = { x: 0, y: 0, w: 10, h: 10 };
    const t = interceptT(arc, attacker, [{ x: 400, y: 900, w: 50, h: 70 }, far]);
    expect(t).toBeGreaterThanOrEqual(0.05);
    expect(t).toBeLessThanOrEqual(0.9);
  });
});

describe("unionRect", () => {
  it("holds every rect", () => {
    expect(unionRect([wall, elves])).toEqual({ x: 380, y: 100, w: 110, h: 70 });
  });
});

describe("blockEnds, nodeEntry and blockLine", () => {
  const node = { x: 470, y: 194 };

  it("starts under a blocker above the node and stops at the node's rim", () => {
    const { start, end } = blockEnds(wall, node);
    expect(start).toEqual({ x: 405, y: 173 });
    close(Math.hypot(end.x - node.x, end.y - node.y), NODE_RADIUS + 3);
  });

  it("starts on the side of the blocker that faces the node", () => {
    expect(blockEnds(wall, { x: 405, y: 60 }).start).toEqual({ x: 405, y: 97 });
    expect(blockEnds(wall, { x: 500, y: 135 }).start).toEqual({ x: 433, y: 135 });
    expect(blockEnds(wall, { x: 300, y: 135 }).start).toEqual({ x: 377, y: 135 });
  });

  it("never runs past a node it already touches", () => {
    expect(nodeEntry({ x: 0, y: 0 }, { x: 5, y: 0 })).toEqual({ x: 0, y: 0 });
  });

  it("leaves square to the blocker's edge, then turns into the node", () => {
    const { start, end } = blockEnds(wall, { x: 420, y: 260 });
    const g = blockLine(start, end);
    // The control point is straight below the start: it leaves vertically.
    expect(g.cx).toBe(start.x);
    expect(g.cy).toBe(end.y);
    const side = blockLine({ x: 0, y: 0 }, { x: 100, y: 10 });
    expect(side.cy).toBe(0);
  });
});

describe("heads and caps", () => {
  const g: ArrowGeometry = { x1: 0, y1: 100, cx: 0, cy: 50, x2: 0, y2: 0 };

  it("puts the arrowhead's tip on the arc's end, pointing along it", () => {
    expect(headPath(g, 10)).toBe("M 0 0 L 4.5 10 L -4.5 10 Z");
  });

  it("lays the cap across the line's end", () => {
    expect(capPath(g, 7)).toBe("M 7 0 L -7 0");
  });

  it("trims the line's end so the mark sits on the tip", () => {
    const t = trimEnd(g, 10);
    close(t.y2, 10, 0.5);
    expect(t.x1).toBe(0);
    expect(t.y1).toBe(100);
    // A line too short to trim is left alone.
    const short = { x1: 0, y1: 0, cx: 0, cy: 2, x2: 0, y2: 4 };
    expect(trimEnd(short, 10)).toBe(short);
  });
});

describe("ghosts follow the intercept shapes (ADR 0053)", () => {
  const board = { w: 1000, h: 800 };
  const drawn = blockLine(blockEnds(wall, { x: 470, y: 194 }).start, { x: 455, y: 190 });
  const cached: CachedArrow = {
    kind: "block",
    fromCardID: "wall",
    toCardID: "bears",
    geo: drawn,
    board,
  };

  it("redraws the cached line exactly when no end is fresh", () => {
    expect(ghostGeometry(cached, board, null, null, blockLine)).toEqual(drawn);
  });

  it("rebuilds a block with the block shape from a fresh end", () => {
    const to = { x: 480, y: 200 };
    expect(ghostGeometry(cached, board, null, to, blockLine)).toEqual(
      blockLine({ x: drawn.x1, y: drawn.y1 }, to),
    );
  });

  it("rebuilds an attack with the bowed arc", () => {
    const atk: CachedArrow = {
      kind: "attack",
      fromCardID: "angel",
      toSeatID: "opp",
      geo: attackArc(attacker, avatar, { round: true, midX: 500 }),
      board,
    };
    const shape = (a: { x: number; y: number }, b: { x: number; y: number }) =>
      arcFromPoints(a, b, 500);
    const r = resolveArrow(
      { id: "atk-angel", kind: "attack", fromCardID: "angel", toSeat: 1 },
      {
        live: new Map(),
        arrowCache: new Map([["atk-angel", atk]]),
        cardCache: new Map(),
        board,
        fromNow: null,
        toNow: { x: 500, y: 90 },
        shape,
      },
    );
    expect(r.render).toBe("ghost");
    expect(r.geo).toEqual(arcFromPoints({ x: atk.geo.x1, y: atk.geo.y1 }, { x: 500, y: 90 }, 500));
  });

  it("uses the shape for a ghost built from card tiles too", () => {
    const r = resolveArrow(
      { id: "blk-wall", kind: "block", fromCardID: "wall", toCardID: "bears" },
      {
        live: new Map(),
        arrowCache: new Map(),
        cardCache: new Map([["wall", { at: { x: 405, y: 135 }, board }]]),
        board,
        fromNow: null,
        toNow: { x: 455, y: 190 },
        shape: blockLine,
      },
    );
    expect(r.geo).toEqual(blockLine({ x: 405, y: 135 }, { x: 455, y: 190 }));
  });
});
