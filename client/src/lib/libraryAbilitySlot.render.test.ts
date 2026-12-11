// @vitest-environment jsdom
//
// S82 GAP12 (#6479): your library cards with an ability that works from the
// library (_____'s "Activate anywhere, anytime", Stroopwafel Cafe's top-card
// Food) sit beside your hand with a button per row. An `any_time` row is
// live without priority; any other row still waits for it.

import { describe, it, expect, afterEach } from "vitest";

import LibraryAbilitySlot from "./components/board/LibraryAbilitySlot.svelte";
import type { ActivatedAbilityView, CardView } from "./protocol";
import { emblemAbilityBlocked } from "./emblemAbilities";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const anyTime: ActivatedAbilityView = {
  index: 0,
  label: "{1}: This card's name becomes the card name of your choice. Activate anywhere, anytime.",
  mana_cost: "{1}",
  any_time: true,
};

const blank: CardView = {
  instance_id: "c1",
  name: "_____",
  owner: "me",
  controller: "me",
  zone_abilities: [anyTime],
};

describe("LibraryAbilitySlot", () => {
  it("renders nothing without a library card", () => {
    const { container } = render(
      LibraryAbilitySlot as never,
      {
        seat: { id: "me", name: "Me", library_abilities: [] },
      } as never,
    );
    expect(container.querySelector(".library-slot")).toBeNull();
  });

  it("offers an any-time row without priority and sends the card and index", () => {
    const sent: [string, number][] = [];
    const { container } = render(
      LibraryAbilitySlot as never,
      {
        seat: { id: "me", name: "Me", library_abilities: [blank] },
        hasPriority: false,
        onActivateAbility: (card: CardView, i: number) => sent.push([card.instance_id, i]),
      } as never,
    );
    const group = container.querySelector(".library-slot");
    expect(group?.getAttribute("aria-label")).toBe(L.libraryAbilities("Me", 1));
    const button = container.querySelector<HTMLButtonElement>("button.activate");
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(false);
    expect(button!.getAttribute("aria-label")).toBe(L.libraryAbility("_____", "{1}"));
    button!.click();
    expect(sent).toEqual([["c1", 0]]);
  });

  it("greys an ordinary row until the viewer holds priority", () => {
    const row = { ...anyTime, any_time: false };
    expect(emblemAbilityBlocked(row, false)).not.toBe("");
    expect(emblemAbilityBlocked(row, true)).toBe("");
    expect(emblemAbilityBlocked(anyTime, false)).toBe("");
    expect(emblemAbilityBlocked({ ...anyTime, timing_closed: true }, false)).not.toBe("");
  });
});
