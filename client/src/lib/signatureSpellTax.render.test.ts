// @vitest-environment jsdom
//
// signatureSpellTax.render.test.ts — #8522 (ADR 0249 rule 5). An
// Oathbreaker deck's two command-zone cards are taxed apart. The
// signature spell's own "+N" sits beside it in the command zone, on the
// viewer's castable strip and on an opponent's command strip, and its
// hover names it L.signatureSpellTax, not the commander tax. The
// Oathbreaker keeps the commander tax's words. Before a first cast there
// is no chip.

import { describe, it, expect, afterEach } from "vitest";

import ExileStrip from "./components/board/ExileStrip.svelte";
import CommandStrip from "./components/board/CommandStrip.svelte";
import { commandTaxBadge, commanderCostBadge } from "./castStrip";
import type { CardView, GameView } from "./protocol";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(() => cleanup());

const ME = "me";
const THEM = "them";

function walker(owner: string): CardView {
  return {
    instance_id: `${owner}-walker`,
    name: "Chandra, Torch of Defiance",
    owner,
    controller: owner,
    is_commander: true,
    type_line: "Legendary Planeswalker — Chandra",
    mana_cost: "{2}{R}{R}",
    cast_prices: [{ cost: "{4}{R}{R}" }],
  } as CardView;
}

function bolt(owner: string): CardView {
  return {
    instance_id: `${owner}-bolt`,
    name: "Lightning Bolt",
    owner,
    controller: owner,
    is_commander: true,
    is_signature_spell: true,
    type_line: "Instant",
    mana_cost: "{R}",
    cast_prices: [{ cost: "{4}{R}" }],
  } as CardView;
}

function snap(casts: Record<string, number>): GameView {
  const mine = [walker(ME), bolt(ME)];
  return {
    id: "g",
    state: "active",
    seats: [
      {
        id: ME,
        name: "Me",
        hand: { kind: "hand", count: 0, cards: [] },
        command: { kind: "command", count: mine.length, cards: mine },
        commander_casts: casts,
      },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { seq: 4, number: 4, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    legal_moves: [],
  } as unknown as GameView;
}

describe("commandTaxBadge (#8522)", () => {
  it("names the signature spell's tax and the Oathbreaker's apart", () => {
    expect(commandTaxBadge(bolt(ME), 2)).toEqual({
      text: "+4",
      title: `${L.signatureSpellTax} · +4 mana`,
    });
    expect(commandTaxBadge(walker(ME), 1)).toEqual({
      text: "+2",
      title: "commander tax · +2 mana",
    });
  });
  it("is null before the first cast", () => {
    expect(commandTaxBadge(bolt(ME), 0)).toBeNull();
    expect(commandTaxBadge(bolt(ME), undefined)).toBeNull();
  });
  it("the price tag's hover says signature spell tax", () => {
    expect(commanderCostBadge(bolt(ME), 2)?.title).toContain(
      `${L.signatureSpellTax} +{4} (cast 2 times before)`,
    );
    expect(commanderCostBadge(walker(ME), 1)?.title).toContain(
      "commander tax +{2} (cast 1 time before)",
    );
  });
});

describe("the signature spell's tax beside it (#8522)", () => {
  it("the viewer's strip shows the spell's own +N, and not on the Oathbreaker", () => {
    const { container } = render(
      ExileStrip as never,
      { view: snap({ [`${ME}-bolt`]: 2, [`${ME}-walker`]: 1 }), viewerID: ME } as never,
    );
    const chips = [...container.querySelectorAll<HTMLElement>(".tax-chip")];
    expect(chips).toHaveLength(1);
    expect(chips[0].textContent).toBe("+4");
    expect(chips[0].getAttribute("aria-label")).toBe(`${L.signatureSpellTax} · +4 mana`);
  });

  it("no chip on the viewer's strip before the spell's first cast", () => {
    const { container } = render(
      ExileStrip as never,
      { view: snap({ [`${ME}-walker`]: 1 }), viewerID: ME } as never,
    );
    expect(container.querySelector(".tax-chip")).toBeNull();
  });

  it("an opponent's strip names the spell's tax and the Oathbreaker's apart", () => {
    const seat = {
      id: THEM,
      name: "Them",
      command: { kind: "command", count: 2, cards: [walker(THEM), bolt(THEM)] },
      commander_casts: { [`${THEM}-walker`]: 1, [`${THEM}-bolt`]: 3 },
    };
    const { container } = render(CommandStrip as never, { seat } as never);
    const badges = [...container.querySelectorAll<HTMLElement>(".tax-badge")];
    expect(badges.map((b) => b.textContent)).toEqual(["+2", "+6"]);
    expect(badges.map((b) => b.title)).toEqual([
      "commander tax · +2 mana",
      `${L.signatureSpellTax} · +6 mana`,
    ]);
  });
});
