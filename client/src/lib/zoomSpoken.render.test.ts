// @vitest-environment jsdom
//
// Z on a focused card opens its zoom, which takes no focus, so the panel
// reads the card out. A zoom the mouse opens says nothing.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import HoverZoomOverlay from "./components/board/HoverZoomOverlay.svelte";
import { hoveredCard } from "./cardTypes";
import type { CardView, GameView } from "./protocol";
import { togglePinnedZoom, unpinZoom } from "./touchInspect";
import { render, cleanup, flushSync } from "./test/render.svelte";

const view = {
  id: "g",
  state: "active",
  seats: [],
  battlefield: { kind: "battlefield", count: 0, cards: [] },
  stack: { kind: "stack", count: 0, cards: [] },
  exile: { kind: "exile", count: 0, cards: [] },
  turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
} as unknown as GameView;

const bear = {
  instance_id: "bear",
  scryfall_id: "zoom-spoken-bear",
  name: "Runeclaw Bear",
  owner: "me",
  controller: "me",
  known_by_you: true,
  power: 3,
  toughness: 3,
  granted_abilities: [{ text: "Flying", source_id: "w", source_name: "Levitation" }],
} as unknown as CardView;

let realFetch: unknown;
beforeEach(() => {
  hoveredCard.set(null);
  const g = globalThis as Record<string, unknown>;
  realFetch = g.fetch;
  g.fetch = () =>
    Promise.resolve({
      ok: true,
      json: () =>
        Promise.resolve({
          name: "Runeclaw Bear",
          type_line: "Creature — Bear",
          mana_cost: "{1}{G}",
          power: "2",
          toughness: "2",
          oracle_text: "Trample",
        }),
    } as unknown as Response);
});
afterEach(() => {
  unpinZoom();
  cleanup();
  (globalThis as Record<string, unknown>).fetch = realFetch;
});

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
    flushSync();
  }
}
const said = (c: Element): string =>
  c.querySelector("[data-zoom-announcer]")?.textContent?.trim() ?? "missing";

describe("the card zoom, read out", () => {
  it("reads the card when Z opens it, and stops when Z closes it", async () => {
    const { container } = render(HoverZoomOverlay as never, { view } as never);
    expect(said(container)).toBe("");
    togglePinnedZoom(bear);
    await settle();
    expect(said(container)).toBe(
      "Runeclaw Bear. costs 1 generic and 1 green. Creature — Bear. " +
        "power and toughness 3/3 (2/2). Trample. From Levitation: Flying. " +
        "Press Z or Escape to close.",
    );
    togglePinnedZoom(bear);
    await settle();
    expect(said(container)).toBe("");
  });

  // #9271: the panel's commander-damage rows.
  it("reads the damage a commander has dealt", async () => {
    const seat = (id: string, name: string, dealt: number) => ({
      id,
      name,
      seat: 0,
      commander_damage: { bear: dealt },
    });
    const seats = [seat("me", "Me", 0), seat("b", "Mara", 11), seat("c", "Theo", 0)];
    const { container } = render(HoverZoomOverlay as never, { view: { ...view, seats } } as never);
    togglePinnedZoom({ ...bear, is_commander: true });
    await settle();
    expect(said(container)).toContain("Commander damage dealt: 11 to Mara. Trample.");
  });

  it("says nothing for a card the mouse rests on", async () => {
    const { container } = render(HoverZoomOverlay as never, { view } as never);
    hoveredCard.set(bear);
    await settle();
    expect(container.querySelector(".overlay")).not.toBeNull();
    expect(said(container)).toBe("");
  });
});
