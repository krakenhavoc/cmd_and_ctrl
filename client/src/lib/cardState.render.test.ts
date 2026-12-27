// @vitest-environment jsdom
//
// cardState.render.test.ts: a card is one role="button", so a screen reader
// is not read the badges, counters, rings or tilt drawn in it. Its accessible
// description says them; its name stays the card's name.

import { afterEach, describe, expect, it } from "vitest";

import Card from "./components/board/Card.svelte";
import { cardStateText } from "./cardState";
import type { CardView, GameView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const angel = (extra: Partial<CardView> = {}): CardView => ({
  instance_id: "angel",
  name: "Serra Angel",
  owner: "me",
  controller: "me",
  type_line: "Creature — Angel",
  power: 4,
  toughness: 4,
  abilities: ["flying", "vigilance"],
  ...extra,
});
const view = {
  seats: [{ id: "dee", name: "Dee" }],
  battlefield: { cards: [angel({ instance_id: "bear", name: "Grizzly Bears" })] },
} as unknown as GameView;

function tile(card: CardView, props: Record<string, unknown> = {}): HTMLElement {
  const r = render(Card as never, { card, view, onClick: () => {}, ...props } as never);
  return r.container.querySelector<HTMLElement>(".card")!;
}

describe("a card's accessible description", () => {
  it("says tapped, who it attacks, its power, counters, damage and keywords", () => {
    const el = tile(
      angel({
        tapped: true,
        attacking_target: "dee",
        counters: { "+1/+1": 2, stun: 1 },
        damage_marked: 3,
        goaded_by: "dee",
      }),
      { attacking: true },
    );
    expect(el.getAttribute("aria-label")).toBe("Serra Angel");
    expect(el.getAttribute("aria-description")).toBe(
      "tapped, attacking Dee, 4/4, 2 +1/+1 counters, 1 stun counter, 3 damage, flying, vigilance, goaded",
    );
  });

  it("names the creature it blocks, and a planeswalker's loyalty", () => {
    const blocker = tile(angel({ blocking_target: "bear" }), { blocking: true });
    expect(blocker.getAttribute("aria-description")).toMatch(/^blocking Grizzly Bears, 4\/4/);
    const jace = angel({
      type_line: "Planeswalker — Jace",
      abilities: [],
      counters: { loyalty: 3 },
    });
    expect(tile(jace).getAttribute("aria-description")).toBe("loyalty 3");
  });

  it("is absent on a card with nothing to say", () => {
    const land = angel({ type_line: "Basic Land — Forest", abilities: [] });
    expect(tile(land).hasAttribute("aria-description")).toBe(false);
  });

  it("gives nothing away about a card back", () => {
    const hidden = angel({ face_down: true, known_by_you: false, tapped: true });
    expect(tile(hidden).getAttribute("aria-description")).toBe("tapped");
  });

  it("says which cards are legal targets, picked, or can't block", () => {
    const land = angel({ type_line: "Land", abilities: [] });
    expect(cardStateText(land, { targetable: true })).toBe("legal target");
    expect(cardStateText(land, { targetable: true, picked: true })).toBe("picked");
    expect(cardStateText(land, { blockRefused: "it is tapped" })).toBe("can't block: it is tapped");
    expect(cardStateText(land, { copies: 3 })).toBe("3 copies");
  });
});
