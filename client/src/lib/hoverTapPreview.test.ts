import { describe, it, expect } from "vitest";

import type { AutoTapPreview } from "./api";
import { createHoverTapController, hoverTapWanted, HOVER_TAP_DELAY_MS } from "./hoverTapPreview";

// hoverTapPreview.test.ts — #9765. A clicked cast is auto-tapped at
// once, so the board has to show what it will spend BEFORE the click:
// hovering or focusing the card rings the planned sources, as a drag
// does. These pin the controller's rules: one debounced fetch, stale
// answers dropped, and never clearing a ring it did not set.

function harness() {
  const timers: { fn: () => void; ms: number; live: boolean }[] = [];
  const fetched: string[] = [];
  const resolvers = new Map<string, (p: AutoTapPreview) => void>();
  let ring: ReadonlySet<string> = new Set();
  let clears = 0;
  const ctrl = createHoverTapController({
    fetchPreview: (id) => {
      fetched.push(id);
      return new Promise<AutoTapPreview>((res) => resolvers.set(id, res));
    },
    setHighlight: (ids) => {
      ring = ids;
    },
    clearHighlight: () => {
      clears++;
      ring = new Set();
    },
    schedule: (fn, ms) => {
      const t = { fn, ms, live: true };
      timers.push(t);
      return t;
    },
    cancelScheduled: (h) => {
      (h as { live: boolean }).live = false;
    },
  });
  return {
    ctrl,
    fetched,
    ring: () => ring,
    clears: () => clears,
    fire() {
      for (const t of timers.splice(0)) if (t.live) t.fn();
    },
    timers,
    async answer(id: string, p: AutoTapPreview) {
      resolvers.get(id)?.(p);
      await Promise.resolve();
      await Promise.resolve();
    },
  };
}

const plan = (...ids: string[]): AutoTapPreview =>
  ({
    ok: true,
    plan: ids,
    sources: ids.map((card_id) => ({ card_id, tap: true })),
    cost: "{U}{U}",
  }) as AutoTapPreview;

describe("createHoverTapController", () => {
  it("rings the planned sources after the debounce, and clears them on leave", async () => {
    const h = harness();
    const snap = {};
    h.ctrl.enter("counterspell", snap);
    expect(h.fetched).toEqual([]);
    expect(h.timers[0].ms).toBe(HOVER_TAP_DELAY_MS);
    h.fire();
    expect(h.fetched).toEqual(["counterspell"]);
    await h.answer("counterspell", plan("volcanic", "island"));
    expect([...h.ring()]).toEqual(["volcanic", "island"]);
    expect(h.ctrl.owning()).toBe(true);
    h.ctrl.leave("counterspell");
    expect(h.ring().size).toBe(0);
    expect(h.ctrl.owning()).toBe(false);
  });

  it("sweeping across the fan fetches only for the card the pointer stops on", () => {
    const h = harness();
    const snap = {};
    h.ctrl.enter("a", snap);
    h.ctrl.leave("a");
    h.ctrl.enter("b", snap);
    h.ctrl.leave("b");
    h.ctrl.enter("c", snap);
    h.fire();
    expect(h.fetched).toEqual(["c"]);
  });

  it("drops an answer for a card the pointer has left", async () => {
    const h = harness();
    const snap = {};
    h.ctrl.enter("a", snap);
    h.fire();
    h.ctrl.leave("a");
    h.ctrl.enter("b", snap);
    await h.answer("a", plan("mountain"));
    expect(h.ring().size).toBe(0);
  });

  it("answers again from its cache for the same board, without a fetch", async () => {
    const h = harness();
    const snap = {};
    h.ctrl.enter("a", snap);
    h.fire();
    await h.answer("a", plan("swamp"));
    h.ctrl.leave("a");
    h.ctrl.enter("a", snap);
    expect([...h.ring()]).toEqual(["swamp"]);
    expect(h.fetched).toEqual(["a"]);
  });

  it("a new board clears the ring and hands the hovered card back to re-ask", async () => {
    const h = harness();
    const s1 = {};
    h.ctrl.enter("a", s1);
    h.fire();
    await h.answer("a", plan("swamp"));
    const s2 = {};
    expect(h.ctrl.snapshot(s2)).toBe("a");
    expect(h.ring().size).toBe(0);
    h.ctrl.enter("a", s2);
    h.fire();
    expect(h.fetched).toEqual(["a", "a"]);
    // The same board again is not a change.
    expect(h.ctrl.snapshot(s2)).toBeNull();
  });

  it("never clears a ring it did not set: a drag's ring survives a hover ending under it", () => {
    const h = harness();
    h.ctrl.enter("a", {});
    // The drag starts before the hover's fetch answers.
    h.ctrl.cancel();
    h.ctrl.leave("a");
    h.ctrl.cancel();
    expect(h.clears()).toBe(0);
  });

  it("shows nothing for a plan the board cannot pay", async () => {
    const h = harness();
    h.ctrl.enter("a", {});
    h.fire();
    await h.answer("a", { ok: false, missing: ["{U}"], cost: "{U}{U}" } as AutoTapPreview);
    expect(h.ring().size).toBe(0);
    expect(h.ctrl.owning()).toBe(false);
  });
});

describe("hoverTapWanted", () => {
  const base = {
    isSelf: true,
    strictMana: true,
    playsHeld: false,
    legal: true,
    isLand: false,
    dragging: false,
  };
  it("asks for a castable spell in the viewer's own hand while a click auto-taps", () => {
    expect(hoverTapWanted(base)).toBe(true);
  });
  it.each([
    ["an opponent's hand", { isSelf: false }],
    ["strict mana off: a click taps nothing", { strictMana: false }],
    ["plays held", { playsHeld: true }],
    ["a card the legality check refuses", { legal: false }],
    ["a land: nothing to pay", { isLand: true }],
    ["mid-drag: the drag owns the ring", { dragging: true }],
  ])("not for %s", (_why, patch) => {
    expect(hoverTapWanted({ ...base, ...patch })).toBe(false);
  });
});
