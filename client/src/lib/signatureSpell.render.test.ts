// @vitest-environment jsdom
//
// signatureSpell.render.test.ts — #8522. An Oathbreaker deck's signature
// spell sits in the command zone beside its Oathbreaker. It carries
// is_commander too (the engine casts and taxes it as one), and wears a
// SIG badge in place of CMD, named by
// L.signatureSpellBadge, and the command-zone slot's title says so. The
// badges ride on the card's art, as CMD does, so each card has a picture.

import { describe, it, expect, afterEach } from "vitest";

import CommandStrip from "./components/board/CommandStrip.svelte";
import type { CardView } from "./protocol";
import { L } from "./labels";
import { render, cleanup } from "./test/render.svelte";

afterEach(() => cleanup());

const THEM = "them";

const oathbreaker: CardView = {
  instance_id: "walker",
  name: "Chandra, Torch of Defiance",
  owner: THEM,
  controller: THEM,
  is_commander: true,
  scryfall_id: "00000000-0000-0000-0000-000000000001",
  type_line: "Legendary Planeswalker — Chandra",
} as CardView;

const spell: CardView = {
  instance_id: "bolt",
  name: "Lightning Bolt",
  owner: THEM,
  controller: THEM,
  is_commander: true,
  is_signature_spell: true,
  scryfall_id: "00000000-0000-0000-0000-000000000002",
  type_line: "Instant",
} as CardView;

const seat = {
  id: THEM,
  name: "Them",
  command: { kind: "command", count: 2, cards: [oathbreaker, spell] },
};

describe("the signature spell in the command zone (#8522)", () => {
  it("tags the spell SIG and the Oathbreaker CMD", () => {
    const { container } = render(CommandStrip as never, { seat } as never);
    const slots = [...container.querySelectorAll<HTMLElement>(".slot")];
    expect(slots).toHaveLength(2);
    const [walkerSlot, spellSlot] = slots;
    expect(walkerSlot.querySelector(".badge.cmd:not(.sig)")?.textContent).toBe("CMD");
    expect(walkerSlot.querySelector(".badge.sig")).toBeNull();
    const sig = spellSlot.querySelector<HTMLElement>(".badge.sig");
    expect(sig?.textContent).toBe("SIG");
    expect(sig?.getAttribute("aria-label")).toBe(L.signatureSpellBadge);
    expect(spellSlot.querySelector(".badge.cmd:not(.sig)")).toBeNull();
    expect(spellSlot.title).toBe(`Lightning Bolt · ${L.signatureSpellBadge} · command zone`);
    expect(walkerSlot.title).toBe("Chandra, Torch of Defiance · command zone");
  });
});
