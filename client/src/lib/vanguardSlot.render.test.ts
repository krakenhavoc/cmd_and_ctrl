// @vitest-environment jsdom
//
// vanguardSlot.render.test.ts — #8970 (ADR 0232). A seat's vanguard and
// Rank card sit beside its commanders, face up for everyone, the vanguard
// with its hand and life modifiers. A row the server sent on
// `zone_abilities` is a button that hands Board's announce chain the card.

import { describe, it, expect, afterEach } from "vitest";

import VanguardSlot from "./components/board/VanguardSlot.svelte";
import type { CardView, PlayerView } from "./protocol";
import { render, click, cleanup } from "./test/render.svelte";

afterEach(() => cleanup());

const card = (id: string, name: string, extra: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name,
    owner: "me",
    controller: "me",
    known_by_you: true,
    ...extra,
  }) as CardView;

const row = { index: 0, label: "{2}: Draw a card." };
// A Rank card's ability word is not part of the cost.
const rankRow = { index: 0, label: "Hyper Thrusters — {1}: Put a flying counter on it." };

const seat = (extra: Partial<PlayerView> = {}) => ({
  id: "me",
  name: "Alice",
  vanguard: {
    card: card("v", "Titania", { zone_abilities: [row] }),
    hand_modifier: 2,
    life_modifier: -5,
  },
  rank: card("r", "Navigator (Rank)", { layout: "planar", zone_abilities: [rankRow] }),
  ...extra,
});

describe("VanguardSlot", () => {
  it("draws both cards, named, with the vanguard's modifiers", () => {
    const { container } = render(VanguardSlot as never, { seat: seat() } as never);
    const v = container.querySelector("[role='group'][aria-label='Alice vanguard, Titania']");
    expect([...(v?.querySelectorAll(".mod") ?? [])].map((m) => m.textContent)).toEqual([
      "+2 hand",
      "−5 life",
    ]);
    const r = container.querySelector("[role='group'][aria-label='Alice rank, Navigator (Rank)']");
    // Printed sideways, so drawn landscape, as a plane is.
    expect(r?.querySelector(".slot.sideways .turn")).not.toBeNull();
  });

  it("draws nothing at a table without the options", () => {
    const { container } = render(
      VanguardSlot as never,
      { seat: { id: "me", name: "Alice" } } as never,
    );
    expect(container.querySelector(".vanguard-slot")).toBeNull();
  });

  it("activates a card's own ability from the button under it", () => {
    const sent: [string, number][] = [];
    const { container } = render(
      VanguardSlot as never,
      {
        seat: seat(),
        hasPriority: true,
        onActivateAbility: (c: CardView, i: number) => sent.push([c.instance_id, i]),
      } as never,
    );
    for (const name of ["Titania: {2}", "Navigator (Rank): {1}"]) {
      click(
        container.querySelector<HTMLButtonElement>(
          `button[aria-label='Activate from the command zone ${name}']`,
        )!,
      );
    }
    expect(sent).toEqual([
      ["v", 0],
      ["r", 0],
    ]);
  });

  it("greys the buttons without priority, and draws none for a spectator or a summary", () => {
    const onActivateAbility = () => {};
    const buttons = (props: object) =>
      [
        ...render(
          VanguardSlot as never,
          { seat: seat(), ...props } as never,
        ).container.querySelectorAll<HTMLButtonElement>("button.activate"),
      ].map((b) => b.disabled);
    expect(buttons({ onActivateAbility })).toEqual([true, true]);
    cleanup();
    expect(buttons({ hasPriority: true })).toEqual([]);
    cleanup();
    expect(buttons({ onActivateAbility, hasPriority: true, compact: true })).toEqual([]);
  });
});
