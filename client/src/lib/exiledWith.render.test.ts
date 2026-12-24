// @vitest-environment jsdom
//
// exiledWith.render.test.ts — #7670: the exile browser says which permanent
// a card is exiled with, from what this viewer's frame carries.

import { afterEach, describe, expect, it } from "vitest";

import ZoneBrowserModal from "./components/board/ZoneBrowserModal.svelte";
import { L } from "./labels";
import type { CardView, GameView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const card = (id: string, extras: Partial<CardView> = {}): CardView => ({
  instance_id: id,
  name: id,
  owner: "me",
  controller: "me",
  type_line: "Artifact",
  ...extras,
});

function lines(exile: CardView[], battlefield: CardView[]): string[] {
  const view = {
    id: "g",
    state: "active",
    seats: [{ id: "me", name: "Me", hand: { kind: "hand", count: 0, cards: [] } }],
    battlefield: { kind: "battlefield", count: battlefield.length, cards: battlefield },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: exile.length, cards: exile },
    turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
  } as unknown as GameView;
  const { container } = render(
    ZoneBrowserModal as never,
    {
      view,
      viewerID: "me",
      zoneKind: "exile",
      ownerSeat: { id: "me", name: "Me" },
      sendAction: () => {},
      onClose: () => {},
    } as never,
  );
  return [...container.querySelectorAll("li.cell")].map(
    (cell) => cell.querySelector(".grant-holder")?.textContent?.trim() ?? "",
  );
}

describe("the exile browser's exiled-with line", () => {
  it("names each card's own permanent, and nothing for an unlinked card", () => {
    expect(
      lines(
        [
          card("Shock", { exiled_with: "bag" }),
          card("Opt", { exiled_with: "hearse" }),
          card("Duress"),
        ],
        [card("bag", { name: "Bag of Holding" }), card("hearse", { name: "Unlicensed Hearse" })],
      ),
    ).toEqual([L.exiledWith("Bag of Holding"), L.exiledWith("Unlicensed Hearse"), ""]);
  });

  it("does not name a face-down permanent, and shows nothing once it is gone", () => {
    expect(
      lines(
        [card("Shock", { exiled_with: "morph" }), card("Opt", { exiled_with: "gone" })],
        [card("morph", { name: "", face_down: true })],
      ),
    ).toEqual([L.exiledWith("a face-down permanent"), ""]);
  });
});
