import { describe, expect, it } from "vitest";
import {
  bucketForBattlefield,
  OPPONENT_POSITIONS,
  seatIsFlipped,
  seatPlacements,
  type SeatPosition,
} from "./cardTypes";
import type { CardView, PlayerView } from "./protocol";

const card = (type_line: string): CardView =>
  ({ instance_id: type_line, name: type_line, owner: "a", controller: "a", type_line }) as CardView;

// #4087: one group per permanent type. A permanent lands in exactly one,
// the first that applies in: creature > planeswalker > battle > land >
// artifact > enchantment.
describe("bucketForBattlefield", () => {
  it("gives each permanent type its own group", () => {
    expect(bucketForBattlefield(card("Creature — Elf"))).toBe("creature");
    expect(bucketForBattlefield(card("Basic Land — Forest"))).toBe("land");
    expect(bucketForBattlefield(card("Legendary Planeswalker — Sorin"))).toBe("planeswalker");
    expect(bucketForBattlefield(card("Battle — Siege"))).toBe("battle");
    expect(bucketForBattlefield(card("Legendary Artifact — Equipment"))).toBe("artifact");
    expect(bucketForBattlefield(card("Enchantment — Aura"))).toBe("enchantment");
  });

  it("puts a permanent with several types in the first group that applies", () => {
    expect(bucketForBattlefield(card("Artifact Creature — Golem"))).toBe("creature");
    expect(bucketForBattlefield(card("Enchantment Creature — Satyr"))).toBe("creature");
    expect(bucketForBattlefield(card("Land Creature — Forest Dryad"))).toBe("creature");
    expect(bucketForBattlefield(card("Planeswalker Creature — Gideon"))).toBe("creature");
    expect(bucketForBattlefield(card("Artifact Land"))).toBe("land");
    expect(bucketForBattlefield(card("Enchantment Land"))).toBe("land");
    expect(bucketForBattlefield(card("Legendary Enchantment Artifact"))).toBe("artifact");
    expect(bucketForBattlefield(card("Artifact Vehicle — Crew 3"))).toBe("artifact");
  });

  it("does not match a word that merely contains a type", () => {
    expect(bucketForBattlefield(card("Enchantment — Saga"))).toBe("enchantment");
    expect(bucketForBattlefield(card("Planeswalkers' Rest"))).toBe("other");
  });

  it("keeps a card that names no type in the other group", () => {
    expect(bucketForBattlefield({ ...card(""), type_line: undefined } as CardView)).toBe("other");
    expect(bucketForBattlefield(card("Kindred"))).toBe("other");
  });
});

// #8605 (ADR 0250 §7): an Emperor table seats six, so the viewer sees
// five opponents, each in its own slot in turn order after the viewer.
describe("seatPlacements", () => {
  const seats = (n: number): PlayerView[] =>
    Array.from({ length: n }, (_, i) => ({ id: `p${i}`, seat: i }) as PlayerView);
  const ids = (p: ReturnType<typeof seatPlacements>) =>
    Object.fromEntries(Object.entries(p).map(([k, v]) => [k, v?.id ?? null]));

  it("places five opponents clockwise from the viewer", () => {
    expect(ids(seatPlacements(seats(6), "p4"))).toEqual({
      self: "p4",
      next: "p5",
      across: "p0",
      across_next: "p1",
      far: "p2",
      far_next: "p3",
      sixth: null,
      seventh: null,
      eighth: null,
      ninth: null,
    });
  });
  it("places four opponents, leaving far_next empty", () => {
    const p = ids(seatPlacements(seats(5), "p0"));
    expect(p.far).toBe("p4");
    expect(p.far_next).toBeNull();
  });
  it("keeps the four-seat placement", () => {
    expect(ids(seatPlacements(seats(4), "p1"))).toEqual({
      self: "p1",
      next: "p2",
      across: "p3",
      across_next: "p0",
      far: null,
      far_next: null,
      sixth: null,
      seventh: null,
      eighth: null,
      ninth: null,
    });
  });
  it("seats a spectator in seat order across all six slots", () => {
    const p = ids(seatPlacements(seats(6), null));
    expect([p.self, p.next, p.across, p.across_next, p.far, p.far_next]).toEqual([
      "p0",
      "p1",
      "p2",
      "p3",
      "p4",
      "p5",
    ]);
  });
});

// #9491 (ADR 0250 §12): a larger Emperor table, on a Casual table, seats
// eight to ten, so the viewer sees seven to nine opponents in turn order.
describe("seatPlacements at a larger Emperor table", () => {
  const seats = (n: number): PlayerView[] =>
    Array.from({ length: n }, (_, i) => ({ id: `p${i}`, seat: i }) as PlayerView);
  it("places nine opponents clockwise from the viewer", () => {
    const p = seatPlacements(seats(10), "p7");
    expect(OPPONENT_POSITIONS.map((pos) => p[pos]?.id ?? null)).toEqual([
      "p8",
      "p9",
      "p0",
      "p1",
      "p2",
      "p3",
      "p4",
      "p5",
      "p6",
    ]);
    expect(p.self?.id).toBe("p7");
  });
  it("places seven opponents, leaving eighth and ninth empty", () => {
    const p = seatPlacements(seats(8), "p0");
    expect(p.seventh?.id).toBe("p7");
    expect(p.eighth).toBeNull();
    expect(p.ninth).toBeNull();
  });
  it("seats a spectator in seat order across all ten slots", () => {
    const p = seatPlacements(seats(10), null);
    expect(["self", ...OPPONENT_POSITIONS].map((pos) => p[pos as SeatPosition]?.id)).toEqual(
      Array.from({ length: 10 }, (_, i) => `p${i}`),
    );
  });
  it("draws every opponent across the table from six opponents", () => {
    for (const n of [6, 7, 8, 9]) {
      for (const pos of OPPONENT_POSITIONS) expect(seatIsFlipped(pos, n, false)).toBe(true);
      expect(seatIsFlipped("self", n, false)).toBe(false);
    }
  });
});

describe("seatIsFlipped", () => {
  it("flips every opponent in one row", () => {
    for (const pos of ["next", "across", "far_next"] as const) {
      expect(seatIsFlipped(pos, 5, true)).toBe(true);
    }
    expect(seatIsFlipped("self", 5, true)).toBe(false);
  });
  it("flips the quadrant layout's top row only", () => {
    expect(seatIsFlipped("next", 3, false)).toBe(false);
    expect(seatIsFlipped("across", 3, false)).toBe(true);
    expect(seatIsFlipped("far", 4, false)).toBe(true);
    // Six seats: across moves down beside next.
    expect(seatIsFlipped("across", 5, false)).toBe(false);
    expect(seatIsFlipped("across_next", 5, false)).toBe(true);
    expect(seatIsFlipped("far_next", 5, false)).toBe(true);
  });
});
