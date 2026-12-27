// commanderPortrait.test.ts — #8855: a seat keeps one face, one of its own
// commanders, wherever they are.
import { describe, it, expect } from "vitest";

import { commanderPortraitID } from "./commanderPortrait";
import type { CardView, GameView, PlayerView } from "./protocol";

const card = (id: string, over: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name: id,
    owner: "bob",
    controller: "bob",
    scryfall_id: `art-${id}`,
    type_line: "Legendary Creature — Human",
    is_commander: true,
    ...over,
  }) as CardView;

const zone = (cards: CardView[]) => ({ cards, count: cards.length });
const seat = (id: string, command: CardView[], graveyard: CardView[] = []) =>
  ({ id, command: zone(command), graveyard: zone(graveyard) }) as unknown as PlayerView;
const view = (battlefield: CardView[] = [], stack: CardView[] = []) =>
  ({ battlefield: zone(battlefield), stack: zone(stack), exile: zone([]) }) as unknown as GameView;

describe("commanderPortraitID", () => {
  const a = card("a");
  const b = card("b");

  it("keeps the same partner as they are cast and come back", () => {
    const want = "art-a";
    expect(commanderPortraitID(seat("bob", [a, b]), view())).toBe(want);
    expect(commanderPortraitID(seat("bob", [b]), view([], [a]))).toBe(want);
    expect(commanderPortraitID(seat("bob", [b]), view([a]))).toBe(want);
    // Returning, it goes to the end of the zone.
    expect(commanderPortraitID(seat("bob", [b, a]), view())).toBe(want);
    expect(commanderPortraitID(seat("bob", [b], [a]), view())).toBe(want);
  });

  it("draws the creature, not its Background", () => {
    const bg = card("a", { type_line: "Legendary Enchantment — Background" });
    expect(commanderPortraitID(seat("bob", [bg, b]), view())).toBe("art-b");
  });

  it("draws the Oathbreaker, never its signature spell (#8972)", () => {
    const spell = card("a", { type_line: "Instant", is_signature_spell: true });
    expect(commanderPortraitID(seat("bob", [spell, b]), view())).toBe("art-b");
    expect(commanderPortraitID(seat("bob", [spell]), view([b]))).toBe("art-b");
    expect(commanderPortraitID(seat("bob", [spell]), view())).toBeNull();
  });

  it("leaves a stolen commander to its owner", () => {
    const stolen = card("a", { controller: "cara" });
    expect(commanderPortraitID(seat("cara", []), view([stolen]))).toBeNull();
    expect(commanderPortraitID(seat("bob", []), view([stolen]))).toBe("art-a");
  });

  it("ignores a command-zone card that is not a commander", () => {
    const dungeon = card("a", { is_commander: undefined });
    expect(commanderPortraitID(seat("bob", [dungeon]), view())).toBeNull();
  });
});
