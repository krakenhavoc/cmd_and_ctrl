// @vitest-environment jsdom
//
// #8972: an Oathbreaker deck's signature spell is flagged a commander
// (it is cast from the command zone) and is not one. The card preview
// calls it a signature spell and has no commander-damage section, and an
// eliminated seat's final board draws it with the SIG badge, not CMD.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import HoverZoomOverlay from "./components/board/HoverZoomOverlay.svelte";
import { hoveredCard } from "./cardTypes";
import { finalCardAsView } from "./finalBoard";
import { L } from "./labels";
import type { CardView, GameView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";

const view = {
  id: "g",
  state: "active",
  seats: [
    { id: "me", name: "Alice", seat: 0 },
    { id: "bob", name: "Bob", seat: 1 },
  ],
  battlefield: { kind: "battlefield", count: 0, cards: [] },
  stack: { kind: "stack", count: 0, cards: [] },
  exile: { kind: "exile", count: 0, cards: [] },
  turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
} as unknown as GameView;

let realFetch: typeof fetch;

beforeEach(() => {
  hoveredCard.set(null);
  realFetch = globalThis.fetch;
  globalThis.fetch = (() =>
    Promise.resolve({ ok: true, json: () => Promise.resolve({}) })) as unknown as typeof fetch;
});

afterEach(() => {
  cleanup();
  globalThis.fetch = realFetch;
});

function hover(over: Partial<CardView>): { chips: string[]; damage: Element | null } {
  const { container } = render(HoverZoomOverlay as never, { view } as never);
  hoveredCard.set({
    instance_id: "c1",
    name: "Card",
    owner: "me",
    controller: "me",
    known_by_you: true,
    is_commander: true,
    ...over,
  } as CardView);
  flushSync();
  return {
    chips: [...container.querySelectorAll(".info-foot .state")].map((e) => e.textContent ?? ""),
    damage: container.querySelector(".cmdr-dmg"),
  };
}

describe("the card preview at an Oathbreaker table (#8972)", () => {
  it("calls the signature spell one, with no commander damage", () => {
    const { chips, damage } = hover({ type_line: "Instant", is_signature_spell: true });
    expect(chips).toEqual([L.signatureSpellBadge]);
    expect(damage).toBeNull();
  });

  it("still calls the Oathbreaker a commander", () => {
    const { chips, damage } = hover({ type_line: "Legendary Planeswalker — Chandra" });
    expect(chips).toEqual(["commander"]);
    expect(damage).not.toBeNull();
  });
});

describe("a final board's signature spell (#8972)", () => {
  it("keeps its flag, so the card draws SIG and not CMD", () => {
    const card = finalCardAsView(
      { instance_id: "c1", name: "Bolt", is_commander: true, is_signature_spell: true },
      "me",
    );
    expect(card.is_signature_spell).toBe(true);
  });
});
