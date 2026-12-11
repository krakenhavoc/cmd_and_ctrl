// @vitest-environment jsdom
//
// outsideCostName.render.test.ts — S82 GAP12 (#6479), Greatest Show in the
// Multiverse: "As an additional cost to cast this spell, exile five instant
// and/or sorcery cards you own with the same artist and different names from
// outside the game." For a seat whose pool is the card database, the server
// marks the hand card's cost `exile_cost_can_name`, and the dock offers a chip
// that names the cards (the `outside_cost_name` action, keyed to the card).
// The cast's exile picker then reads the seat's own outside-the-game cards.

import { describe, it, expect, afterEach } from "vitest";

import ActionDock from "./components/board/ActionDock.svelte";
import { exileCostNote, exileCostOptionCards, exileCostWhere } from "./exileCost";
import type { CardView, GameView, PlayerView, ZoneView } from "./protocol";
import { outsideChips, outsideDock } from "./outsideRight";
import { render, click, cleanup } from "./test/render.svelte";
import { dockTestView } from "./test/dockView";

afterEach(cleanup);

const ME = "me";

const show = (id: string, canName: boolean): CardView =>
  ({
    instance_id: id,
    name: "Greatest Show in the Multiverse",
    owner: ME,
    controller: ME,
    additional_cost: {
      exile_cost_n: 5,
      exile_cost_zone: "outside",
      exile_cost_same_artist: true,
      exile_cost_distinct_names: true,
      exile_cost_can_name: canName,
    },
  }) as unknown as CardView;

function hand(cards: CardView[]): ZoneView {
  return { kind: "hand", count: cards.length, cards } as ZoneView;
}

function viewWith(me: Partial<PlayerView>): GameView {
  const v = dockTestView();
  v.seats = [{ ...v.seats[0], ...me }, v.seats[1]] as PlayerView[];
  return v;
}

describe("naming the cards an outside-the-game cost exiles", () => {
  it("is a dock chip per card the server lets the seat name for", () => {
    const view = viewWith({ hand: hand([show("a", true), show("b", false)]) });
    expect(outsideChips(view, ME)).toEqual([
      expect.objectContaining({
        kind: "cost",
        cardID: "a",
        label: "name cards for Greatest Show in the Multiverse",
      }),
    ]);
    expect(outsideChips(viewWith({ hand: hand([show("b", false)]) }), ME)).toEqual([]);
  });

  it("sends the card's id when pressed", () => {
    const sent: string[] = [];
    const view = viewWith({ hand: hand([show("a", true)]) });
    const outside = outsideDock(view, ME, {
      name: () => {},
      open: () => {},
      cost: (id) => sent.push(id),
    });
    const c = render(
      ActionDock as never,
      {
        view,
        viewerHasPriority: true,
        viewerIsActive: true,
        autopassEnabled: false,
        onPassPriority: () => {},
        onPassTurn: () => {},
        onToggleAutopass: () => {},
        outside,
      } as never,
    ).container;
    const button = c.querySelector<HTMLButtonElement>('[data-testid="name-outside-cost-cards"]');
    expect(button?.getAttribute("title")).toContain("artist");
    click(button!);
    expect(sent).toEqual(["a"]);
  });
});

describe("the exile picker over the cards you own outside the game", () => {
  const side = [
    { instance_id: "s1", name: "Spark One" },
    { instance_id: "s2", name: "Spark Two" },
  ] as CardView[];
  const me = { id: ME, sideboard: side, hand: hand([]) } as unknown as PlayerView;
  const cost = { exile_cost_options: ["s2"], exile_cost_zone: "outside" as const };

  it("resolves the options out of the seat's sideboard", () => {
    expect(exileCostOptionCards(me, cost).map((c) => c.instance_id)).toEqual(["s2"]);
  });

  it("says where the cards come from", () => {
    expect(exileCostWhere(cost)).toBe("outside the game");
    expect(exileCostNote(cost)).toContain("one artist");
  });
});
