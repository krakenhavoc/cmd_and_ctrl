// @vitest-environment jsdom
//
// S82 seam S10-12 (ADR 0235): the hover panel lists the cards underneath a
// permanent, top card first.

import { describe, it, expect, beforeEach, afterEach } from "vitest";

import HoverZoomOverlay from "./components/board/HoverZoomOverlay.svelte";
import { hoveredCard } from "./cardTypes";
import type { CardView, GameView } from "./protocol";
import { render, cleanup, flushSync } from "./test/render.svelte";

const view: GameView = {
  id: "g",
  state: "active",
  seats: [],
  battlefield: { kind: "battlefield", count: 0, cards: [] },
  stack: { kind: "stack", count: 0, cards: [] },
  exile: { kind: "exile", count: 0, cards: [] },
  turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
} as unknown as GameView;

let realFetch: unknown;

beforeEach(() => {
  hoveredCard.set(null);
  const g = globalThis as Record<string, unknown>;
  realFetch = g.fetch;
  g.fetch = () =>
    Promise.resolve({
      ok: true,
      json: () => Promise.resolve({ name: "Mountain Mover", type_line: "", oracle_text: "" }),
    } as unknown as Response);
});

afterEach(() => {
  cleanup();
  (globalThis as Record<string, unknown>).fetch = realFetch;
});

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
    flushSync();
  }
}

describe("cards underneath in the hover panel", () => {
  it("lists the pile top card first", async () => {
    const { container } = render(HoverZoomOverlay as never, { view } as never);
    hoveredCard.set({
      instance_id: "mover",
      name: "Mountain Mover",
      owner: "me",
      controller: "me",
      known_by_you: true,
      scryfall_id: "mm",
      type_line: "Artifact — Vehicle",
      underneath: [
        { name: "Mountain", image: "/cards/a/image" },
        { name: "Stomping Ground", image: "/cards/b/image" },
      ],
    } as unknown as CardView);
    await settle();
    expect(container.querySelector(".info-foot")?.textContent).toContain(
      "underneath: Stomping Ground, Mountain",
    );
  });

  it("says nothing for a permanent with no pile", async () => {
    const { container } = render(HoverZoomOverlay as never, { view } as never);
    hoveredCard.set({
      instance_id: "bear",
      name: "Bear",
      owner: "me",
      controller: "me",
      known_by_you: true,
      scryfall_id: "b",
      type_line: "Creature — Bear",
    } as unknown as CardView);
    await settle();
    expect(container.querySelector(".info-foot")?.textContent ?? "").not.toContain("underneath");
  });
});
