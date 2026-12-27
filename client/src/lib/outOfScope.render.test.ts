// @vitest-environment jsdom
//
// #8353: the hover panel says what a card C2 has decided not to play
// can't do, instead of telling the player to resolve it by hand.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import HoverZoomOverlay from "./components/board/HoverZoomOverlay.svelte";
import { hoveredCard } from "./cardTypes";
import type { CardView, GameView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";

const zone = (kind: string) => ({ kind, count: 0, cards: [] });
const view = {
  id: "g",
  state: "active",
  seats: [],
  battlefield: zone("battlefield"),
  stack: zone("stack"),
  exile: zone("exile"),
  turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
} as unknown as GameView;

const NOTE = "This card can't make its infinite mana here: C2 has no infinite mana.";
let realFetch: typeof fetch;

beforeEach(() => {
  hoveredCard.set(null);
  realFetch = globalThis.fetch;
  globalThis.fetch = (() =>
    Promise.resolve({
      ok: true,
      json: () => Promise.resolve({ name: "Mox Lotus", type_line: "Artifact", oracle_text: "" }),
    })) as unknown as typeof fetch;
});

afterEach(() => {
  cleanup();
  globalThis.fetch = realFetch;
});

async function hover(over: Partial<CardView>): Promise<string> {
  const { container } = render(HoverZoomOverlay as never, { view } as never);
  hoveredCard.set({
    instance_id: "lotus",
    name: "Mox Lotus",
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Artifact",
    unimplemented: true,
    ...over,
  } as unknown as CardView);
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
    flushSync();
  }
  return container.textContent ?? "";
}

describe("a card C2 has decided not to play", () => {
  it("shows its note in place of the resolve-by-hand line", async () => {
    const text = await hover({ out_of_scope: NOTE });
    expect(text).toContain(NOTE);
    expect(text).not.toContain("resolve this card by hand");
  });

  it("leaves any other card's line alone", async () => {
    expect(await hover({})).toContain("resolve this card by hand");
  });
});
