// @vitest-environment jsdom
//
// signaturePairing.render.test.ts — #10199 (ADR 0249 §8). A partner
// Oathbreaker deck has two Oathbreakers and two signature spells, each
// castable only while its own Oathbreaker is on the battlefield. The
// server names that Oathbreaker on the spell (signature_for, and its
// name while it is public); the command zone draws each spell beside its
// own Oathbreaker, the SIG badge and the slot name it, and a greyed
// spell's reason says which Oathbreaker it waits for.

import { describe, it, expect, afterEach } from "vitest";

import CommandStrip from "./components/board/CommandStrip.svelte";
import { castStripLegality, commanderStripEntries } from "./castStrip";
import type { CardView, GameView } from "./protocol";
import { L } from "./labels";
import {
  pairCommandCards,
  signatureOathbreakerName,
  signatureWaitReason,
} from "./signaturePairing";
import { render, cleanup } from "./test/render.svelte";

afterEach(() => cleanup());

const ME = "me";

const walker = (id: string, name: string): CardView =>
  ({
    instance_id: id,
    name,
    owner: ME,
    controller: ME,
    is_commander: true,
    scryfall_id: `00000000-0000-0000-0000-00000000000${id.length}`,
    type_line: "Legendary Planeswalker",
  }) as CardView;

const sig = (id: string, name: string, forID?: string, forName?: string): CardView =>
  ({
    instance_id: id,
    name,
    owner: ME,
    controller: ME,
    is_commander: true,
    is_signature_spell: true,
    scryfall_id: "00000000-0000-0000-0000-000000000009",
    type_line: "Instant",
    ...(forID ? { signature_for: forID } : {}),
    ...(forName ? { signature_for_name: forName } : {}),
  }) as CardView;

// Listed the way a deck might be: both walkers, then both spells, the
// spells in the other order.
const will = walker("will", "Will Kenrith");
const rowan = walker("rowan", "Rowan Kenrith");
const bolt = sig("bolt", "Lightning Bolt", "rowan", "Rowan Kenrith");
const storm = sig("storm", "Brainstorm", "will", "Will Kenrith");

const seat = (cards: CardView[]) => ({
  id: ME,
  name: "Me",
  command: { kind: "command", count: cards.length, cards },
});

describe("pairCommandCards", () => {
  it("puts each signature spell right after its own Oathbreaker", () => {
    expect(pairCommandCards([will, rowan, bolt, storm]).map((c) => c.instance_id)).toEqual([
      "will",
      "storm",
      "rowan",
      "bolt",
    ]);
  });

  it("leaves a spell whose Oathbreaker has left among the rest", () => {
    expect(pairCommandCards([will, bolt, storm]).map((c) => c.instance_id)).toEqual([
      "will",
      "storm",
      "bolt",
    ]);
  });

  it("is the same list for a one-Oathbreaker deck", () => {
    const one = [walker("chandra", "Chandra"), sig("b", "Lightning Bolt")];
    expect(pairCommandCards(one)).toBe(one);
  });
});

describe("signatureOathbreakerName", () => {
  it("reads the server's name, else the card it names", () => {
    expect(signatureOathbreakerName(bolt)).toBe("Rowan Kenrith");
    expect(signatureOathbreakerName(sig("x", "X", "will"), [will])).toBe("Will Kenrith");
    expect(signatureOathbreakerName(sig("x", "X", "will"), [rowan])).toBeUndefined();
    expect(signatureOathbreakerName(sig("x", "X"), [will])).toBeUndefined();
  });
});

describe("the partner command zone (#10199)", () => {
  it("draws each spell beside its Oathbreaker, its SIG badge naming it", () => {
    const { container } = render(
      CommandStrip as never,
      {
        seat: seat([will, rowan, bolt, storm]),
      } as never,
    );
    const slots = [...container.querySelectorAll<HTMLElement>(".slot")];
    expect(slots.map((s) => s.title)).toEqual([
      "Will Kenrith · command zone",
      `Brainstorm · ${L.signatureSpellFor("Will Kenrith")} · command zone`,
      "Rowan Kenrith · command zone",
      `Lightning Bolt · ${L.signatureSpellFor("Rowan Kenrith")} · command zone`,
    ]);
    const badge = slots[3].querySelector<HTMLElement>(".badge.sig");
    expect(badge?.textContent).toBe("SIG");
    expect(badge?.title).toBe("signature spell for Rowan Kenrith");
    expect(badge?.getAttribute("aria-label")).toBe(L.signatureSpellFor("Rowan Kenrith"));
    expect(slots[3].dataset.signatureFor).toBe("Rowan Kenrith");
  });

  it("names the Oathbreaker after it has left the command zone", () => {
    const { container } = render(
      CommandStrip as never,
      { seat: seat([will, bolt, storm]) } as never,
    );
    const badges = [...container.querySelectorAll<HTMLElement>(".badge.sig")];
    expect(badges.map((b) => b.title)).toEqual([
      L.signatureSpellFor("Will Kenrith"),
      L.signatureSpellFor("Rowan Kenrith"),
    ]);
  });

  it("keeps the plain SIG title for a one-Oathbreaker deck", () => {
    const { container } = render(
      CommandStrip as never,
      {
        seat: seat([walker("chandra", "Chandra"), sig("b", "Lightning Bolt")]),
      } as never,
    );
    expect(container.querySelector<HTMLElement>(".badge.sig")?.title).toBe(L.signatureSpellBadge);
  });
});

describe("a greyed partner signature spell's reason (#10199)", () => {
  const view = (battlefield: CardView[], command: CardView[]): GameView =>
    ({
      seats: [{ ...seat(command), seat: 0, hand: { kind: "hand", count: 0, cards: [] } }],
      battlefield: { kind: "battlefield", count: battlefield.length, cards: battlefield },
      turn: { active_seat: 0, priority_holder: 0, phase: "precombat_main", step: "precombat_main" },
      // The server offers Brainstorm, whose Will is out, and not Bolt.
      legal_moves: [{ source: "storm", kind: "cast" }],
    }) as unknown as GameView;

  it("names the Oathbreaker it waits for", () => {
    const v = view([will], [rowan, bolt, storm]);
    expect(signatureWaitReason(bolt, v, ME)).toBe(
      "You can cast Lightning Bolt only while Rowan Kenrith is on the battlefield under your control",
    );
    const entry = commanderStripEntries(v, ME).find((e) => e.card.instance_id === "bolt")!;
    const verdict = castStripLegality(entry, v, ME);
    expect(verdict.legal).toBe(false);
    expect(verdict.reason).toContain("only while Rowan Kenrith is on the battlefield");
  });

  it("leaves the reason alone once its Oathbreaker is out under your control", () => {
    const v = view([will], [rowan, bolt, storm]);
    expect(signatureWaitReason(storm, v, ME)).toBeUndefined();
    const entry = commanderStripEntries(v, ME).find((e) => e.card.instance_id === "storm")!;
    expect(castStripLegality(entry, v, ME).legal).toBe(true);
  });

  it("says it when an opponent controls the Oathbreaker", () => {
    const stolen = { ...rowan, controller: "them" };
    expect(signatureWaitReason(bolt, view([stolen], [bolt]), ME)).toContain("Rowan Kenrith");
  });

  it("says nothing for a one-Oathbreaker deck's spell", () => {
    const plain = sig("b", "Lightning Bolt");
    expect(signatureWaitReason(plain, view([], [plain]), ME)).toBeUndefined();
  });
});
