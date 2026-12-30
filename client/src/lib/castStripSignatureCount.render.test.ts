// @vitest-environment jsdom
//
// castStripSignatureCount.render.test.ts — #10222. An Oathbreaker deck's
// signature spell waits in the command zone beside its Oathbreaker, but it
// is not a commander (#8972). The castable strip's chip counts it apart
// ("1 Oathbreaker and 1 signature spell you may cast"), and the strip's tag
// says "command zone", not "commander". A Commander table reads as before.

import { describe, it, expect, afterEach } from "vitest";

import ExileStrip from "./components/board/ExileStrip.svelte";
import type { CardView, GameView } from "./protocol";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(() => cleanup());

const ME = "me";

function walker(id: string, name: string): CardView {
  return {
    instance_id: id,
    name,
    owner: ME,
    controller: ME,
    is_commander: true,
    type_line: "Legendary Planeswalker",
    mana_cost: "{2}{R}{R}",
  } as CardView;
}

function spell(id: string, name: string): CardView {
  return {
    instance_id: id,
    name,
    owner: ME,
    controller: ME,
    is_commander: true,
    is_signature_spell: true,
    type_line: "Instant",
    mana_cost: "{R}",
  } as CardView;
}

function snap(command: CardView[], format?: string, exiled: CardView[] = []): GameView {
  return {
    id: "g",
    state: "active",
    settings: format ? { format } : undefined,
    seats: [
      {
        id: ME,
        name: "Me",
        hand: { kind: "hand", count: 0, cards: [] },
        command: { kind: "command", count: command.length, cards: command },
      },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: exiled.length, cards: exiled },
    turn: { seq: 4, number: 4, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    legal_moves: [],
  } as unknown as GameView;
}

function chip(view: GameView): { label: string | null; tag: string | null } {
  const { container } = render(ExileStrip, { view, viewerID: ME });
  return {
    label: container.querySelector(".strip-toggle")?.getAttribute("aria-label") ?? null,
    tag: container.querySelector(".strip-tag")?.textContent ?? null,
  };
}

describe("the castable strip at an Oathbreaker table (#10222)", () => {
  it("counts one Oathbreaker and one signature spell apart", () => {
    const got = chip(
      snap(
        [walker("w", "Chandra, Torch of Defiance"), spell("s", "Lightning Bolt")],
        "oathbreaker",
      ),
    );
    expect(got.label).toBe("1 Oathbreaker and 1 signature spell you may cast");
    expect(got.tag).toBe("command zone");
  });

  it("a partner deck counts two of each", () => {
    const got = chip(
      snap(
        [
          walker("w1", "Will Kenrith"),
          spell("s1", "Brainstorm"),
          walker("w2", "Rowan Kenrith"),
          spell("s2", "Lightning Bolt"),
        ],
        "oathbreaker",
      ),
    );
    expect(got.label).toBe("2 Oathbreakers and 2 signature spells you may cast");
    expect(got.tag).toBe("command zone");
  });

  it("the signature spell alone, its Oathbreaker on the battlefield", () => {
    const got = chip(snap([spell("s", "Lightning Bolt")], "oathbreaker"));
    expect(got.label).toBe("1 signature spell you may cast");
    expect(got.tag).toBe("command zone");
  });
});

describe("a Commander table keeps its words (#10222)", () => {
  it("one commander", () => {
    const got = chip(snap([walker("k", "Kenrith")]));
    expect(got.label).toBe("1 commander you may cast");
    expect(got.tag).toBe("commander");
  });
});

describe("L.castStripCount (#10222)", () => {
  it("joins the parts it has", () => {
    expect(L.castStripCount(1, 1, 1, true)).toBe(
      "1 Oathbreaker, 1 signature spell and 1 exiled card you may cast",
    );
    expect(L.castStripCount(1, 0, 1)).toBe("1 commander and 1 exiled card you may cast");
    expect(L.castStripCount(0, 0, 2)).toBe("2 exiled cards you may cast");
    expect(L.castStripCount(2, 0, 0)).toBe("2 commanders you may cast");
  });
});
