import { describe, expect, it } from "vitest";
import { bucketForBattlefield, isTeamTable, seatIsFlipped, seatPlacements } from "./cardTypes";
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

// #9950: a team sits together (CR 810.3): the viewer's teammates take the
// bottom-row slots beside them and the opposing team the top row.
describe("seatPlacements at a team table", () => {
  const teamed = (n: number, per: number): PlayerView[] =>
    Array.from(
      { length: n },
      (_, i) => ({ id: `p${i}`, seat: i, team: i < per ? 1 : 2 }) as PlayerView,
    );
  const ids = (p: ReturnType<typeof seatPlacements>) =>
    Object.fromEntries(Object.entries(p).map(([k, v]) => [k, v?.id ?? null]));

  it("puts a Two-Headed Giant teammate beside every viewer", () => {
    const seats = teamed(4, 2);
    for (const [viewer, mate, opps] of [
      ["p0", "p1", ["p2", "p3"]],
      ["p1", "p0", ["p2", "p3"]],
      ["p2", "p3", ["p0", "p1"]],
      ["p3", "p2", ["p0", "p1"]],
    ] as const) {
      const p = ids(seatPlacements(seats, viewer));
      expect(p.next).toBe(mate);
      expect(new Set([p.across, p.across_next])).toEqual(new Set(opps));
    }
  });
  it("seats the opposing team in turn order", () => {
    expect(ids(seatPlacements(teamed(4, 2), "p1"))).toMatchObject({
      across: "p2",
      across_next: "p3",
    });
  });
  it("puts both Emperor teammates in the bottom row, the nearest beside you", () => {
    const seats = teamed(6, 3);
    expect(ids(seatPlacements(seats, "p0"))).toEqual({
      self: "p0",
      next: "p1",
      across: "p2",
      across_next: "p3",
      far: "p4",
      far_next: "p5",
    });
    // Seat 2 sits beside seat 1, not seat 0.
    const p2 = ids(seatPlacements(seats, "p2"));
    expect([p2.next, p2.across]).toEqual(["p1", "p0"]);
    // #10192: seat 3, beside you, is drawn above you, and seat 5 above
    // seat 0, whom it sits beside.
    expect([p2.across_next, p2.far, p2.far_next]).toEqual(["p5", "p4", "p3"]);
    const p4 = ids(seatPlacements(seats, "p4"));
    expect([p4.next, p4.across]).toEqual(["p5", "p3"]);
    expect([p4.across_next, p4.far, p4.far_next]).toEqual(["p2", "p0", "p1"]);
  });
  // #10192 (CR 809.3c): at an Emperor table a general may attack only the
  // opponent beside them, so that opponent is drawn in the column above
  // them, whichever seat you watch from.
  it("draws each Emperor general's attack neighbour above them, from every seat", () => {
    const emperor = teamed(6, 3).map((s, i) => ({
      ...s,
      emperor: i % 3 === 1,
      range_of_influence: i % 3 === 1 ? 2 : 1,
      // The cross-team neighbours: seats 2 and 3, and seats 5 and 0.
      attack_neighbours: (
        { 0: ["p5"], 2: ["p3"], 3: ["p2"], 5: ["p0"] } as Record<number, string[]>
      )[i],
    }));
    const above = { across: "across_next", next: "far", self: "far_next" } as const;
    for (const viewer of emperor) {
      const p = seatPlacements(emperor, viewer.id);
      const shown = Object.values(p).filter((s) => s !== null);
      expect(shown).toHaveLength(6);
      for (const bottom of ["across", "next", "self"] as const) {
        const seat = p[bottom]!;
        expect(seat.team).toBe(viewer.team);
        for (const id of seat.attack_neighbours ?? []) expect(p[above[bottom]]?.id).toBe(id);
      }
    }
  });
  it("tells a team table apart", () => {
    expect(isTeamTable(teamed(4, 2), "p0")).toBe(true);
    expect(isTeamTable(teamed(4, 2), null)).toBe(false);
    const plain = Array.from({ length: 4 }, (_, i) => ({ id: `p${i}`, seat: i }) as PlayerView);
    expect(isTeamTable(plain, "p0")).toBe(false);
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
