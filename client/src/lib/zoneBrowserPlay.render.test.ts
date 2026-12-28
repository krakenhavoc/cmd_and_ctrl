// @vitest-environment jsdom
//
// #9272: a card in the zone browser that says "castable" did nothing on
// Enter or a click; only the button beside it cast it. The card does what
// its button does, and nothing where there is no button to press. While a
// target is being chosen, a press on a card is that target or nothing.

import { afterEach, describe, expect, it } from "vitest";

import ZoneBrowserModal from "./components/board/ZoneBrowserModal.svelte";
import type { CardView, GameView } from "./protocol";
import { begin, targeting, type CastSourceZone } from "./targeting";
import { dockTestView } from "./test/dockView";
import { cleanup, flushSync, render } from "./test/render.svelte";

afterEach(() => {
  cleanup();
  targeting.set(null);
});

const card = (over: Partial<CardView> = {}): CardView =>
  ({
    instance_id: "c1",
    name: "Faithless Looting",
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Sorcery",
    mana_cost: "{R}",
    ...over,
  }) as CardView;

function open(zoneKind: "graveyard" | "exile" | "command", c: CardView, over = {}) {
  const view = dockTestView();
  const pile = { kind: zoneKind, count: 1, cards: [c] };
  if (zoneKind === "exile") view.exile = pile as GameView["exile"];
  else (view.seats[0] as unknown as Record<string, unknown>)[zoneKind] = pile;
  const cast: { id: string; zone: CastSourceZone; face?: number }[] = [];
  let closed = 0;
  const r = render(
    ZoneBrowserModal as never,
    {
      view,
      viewerID: "me",
      zoneKind,
      ownerSeat: { id: "me", name: "Me" },
      sendAction: () => {},
      onClose: () => closed++,
      onCastCard: (x: CardView, zone: CastSourceZone, face?: number) =>
        cast.push({ id: x.instance_id, zone, face }),
      ...over,
    } as never,
  );
  const enter = () => {
    const el = r.container.querySelector<HTMLElement>('.card[data-instance-id="c1"]')!;
    el.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    flushSync();
  };
  return { r, cast, enter, closed: () => closed };
}

describe("Enter on a card in the zone browser (#9272)", () => {
  it("casts a flashback card from the graveyard and closes", () => {
    const t = open("graveyard", card({ castable_here: true }));
    t.enter();
    expect(t.cast).toEqual([{ id: "c1", zone: "graveyard", face: undefined }]);
    expect(t.closed()).toBe(1);
  });

  it("plays an exiled card the viewer may play, with the granted face", () => {
    const t = open(
      "exile",
      card({ exile_play: { player: "me", faces: [1] }, castable_here: true } as Partial<CardView>),
    );
    t.enter();
    expect(t.cast).toEqual([{ id: "c1", zone: "exile", face: 1 }]);
  });

  it("casts the viewer's commander from the command tab", () => {
    const t = open("command", card({ is_commander: true } as Partial<CardView>));
    t.enter();
    expect(t.cast).toEqual([{ id: "c1", zone: "command", face: undefined }]);
  });

  it("does nothing on a card that cannot be cast from there", () => {
    for (const zone of ["graveyard", "exile"] as const) {
      const t = open(zone, card());
      t.enter();
      expect(t.cast).toEqual([]);
      expect(t.closed()).toBe(0);
    }
  });

  it("does nothing on someone else's commander", () => {
    const t = open("command", card({ owner: "opp", controller: "opp" }), {
      viewerID: "opp",
    });
    t.enter();
    expect(t.cast).toEqual([]);
  });

  it("is the target, or nothing, while a target is being chosen", () => {
    const offered: string[] = [];
    let legal = true;
    const t = open("graveyard", card({ castable_here: true }), {
      onTargetCard: (c: CardView) => {
        offered.push(c.instance_id);
        return legal;
      },
    });
    begin(
      card({
        instance_id: "w",
        name: "Regrowth",
        legal_targets: { cards: ["c1"], min: 1, max: 1 },
      } as Partial<CardView>),
      "card_in_graveyard" as never,
    );
    flushSync();
    t.enter();
    legal = false;
    t.enter();
    expect(offered).toEqual(["c1", "c1"]);
    expect(t.cast).toEqual([]);
  });
});
