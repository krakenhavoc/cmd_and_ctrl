import { describe, expect, it } from "vitest";

import type { GameMeta, SeatInfo } from "./api";
import type { PlayerView } from "./protocol";
import {
  canArrangeTeams,
  goesOutWith,
  influenceMark,
  inRangeNames,
  playerNames,
  starEnemyNames,
  starMark,
  swapOptions,
  teamOfSeat,
} from "./teams";
import { teamView } from "./test/teamView";

const seat = (n: number, name: string, extra: Partial<SeatInfo> = {}): SeatInfo =>
  ({ player_id: `p${n}`, name, seat: n, ...extra }) as SeatInfo;

const table = (extra: Partial<GameMeta> = {}): GameMeta =>
  ({
    id: "g",
    name: "giants",
    created_at: "",
    state: "lobby",
    two_headed_giant: true,
    players: [seat(2, "Carol"), seat(0, "Alice", { is_host: true }), seat(1, "Bob")],
    ...extra,
  }) as GameMeta;

describe("teams (#8521, ADR 0248)", () => {
  it("pairs the first two seats and the last two", () => {
    expect([0, 1, 2, 3].map(teamOfSeat)).toEqual([1, 1, 2, 2]);
  });

  it("lets the host, the creator or an admin arrange an unstarted Two-Headed Giant table", () => {
    const g = table();
    const host = g.players[1];
    const bob = g.players[2];
    expect(canArrangeTeams(g, { isAdmin: false, mySeat: host })).toBe(true);
    expect(canArrangeTeams(g, { isAdmin: false, mySeat: bob })).toBe(false);
    expect(canArrangeTeams(g, { isAdmin: true, mySeat: null })).toBe(true);
    expect(canArrangeTeams({ ...g, is_creator: true }, { isAdmin: false, mySeat: null })).toBe(
      true,
    );
    expect(canArrangeTeams({ ...g, state: "active" }, { isAdmin: true, mySeat: null })).toBe(false);
    expect(
      canArrangeTeams({ ...g, two_headed_giant: false }, { isAdmin: true, mySeat: null }),
    ).toBe(false);
  });

  it("lets them arrange an unstarted Star table too, whose seats fix the enemies (#10195)", () => {
    const g = table({ two_headed_giant: false, star: true });
    expect(canArrangeTeams(g, { isAdmin: false, mySeat: g.players[1] })).toBe(true);
    expect(canArrangeTeams(g, { isAdmin: false, mySeat: g.players[2] })).toBe(false);
    expect(canArrangeTeams({ ...g, state: "active" }, { isAdmin: true, mySeat: null })).toBe(false);
    expect(canArrangeTeams({ ...g, star: false }, { isAdmin: true, mySeat: null })).toBe(false);
  });

  it("names a Star table's swap options by seat and name, with no team (#10195)", () => {
    const g = table({ two_headed_giant: false, star: true });
    expect(swapOptions(g, g.players[1]).map((o) => o.label)).toEqual([
      "Seat 2 · Bob",
      "Seat 3 · Carol",
    ]);
  });

  it("offers every other seat, in seat order, named by seat and team", () => {
    const g = table();
    expect(swapOptions(g, g.players[1]).map((o) => o.label)).toEqual([
      "Seat 2 · Team 1 · Bob",
      "Seat 3 · Team 2 · Carol",
    ]);
  });
});

// #9352: who a concession puts out besides the player it is for.
describe("goesOutWith (#9352)", () => {
  const names = (view: { seats: PlayerView[] }, i: number) =>
    playerNames(goesOutWith(view.seats, view.seats[i]));

  it("is the teammate at a Two-Headed Giant table (CR 810.8b)", () => {
    const v = teamView("2hg");
    expect([0, 1, 2, 3].map((i) => names(v, i))).toEqual(["Ben", "Ann", "Dee", "Cy"]);
    v.seats[1].display_name = "Benny";
    expect(names(v, 0)).toBe("Benny");
  });
  it("is an emperor's generals still in the game, and nobody for a general (CR 809.5b)", () => {
    const seats = [0, 1, 2, 3, 4, 5].map(
      (i) =>
        ({
          id: `p${i}`,
          name: `P${i}`,
          seat: i,
          team: i < 3 ? 1 : 2,
          ...(i % 3 === 1 ? { emperor: true, range_of_influence: 2 } : { range_of_influence: 1 }),
        }) as PlayerView,
    );
    expect([0, 1, 2, 3, 4, 5].map((i) => names({ seats }, i))).toEqual([
      "",
      "P0 and P2",
      "",
      "",
      "P3 and P5",
      "",
    ]);
    seats[0].eliminated = true;
    expect(names({ seats }, 1)).toBe("P2");
  });
  it("is nobody at a table without teams", () => {
    const v = teamView("ffa");
    expect(v.seats.flatMap((s) => goesOutWith(v.seats, s))).toEqual([]);
  });
});

// #8605 (ADR 0250 §7): the Emperor board marks each opponent against the
// viewer's range of influence (CR 801.2) and attackable neighbours (CR
// 809.3c), as the server lists them.
describe("influenceMark (#8605)", () => {
  // Seats 0–2 team 1, 3–5 team 2; seat 1 and 4 the emperors.
  const p = (i: number): PlayerView =>
    ({
      id: `p${i}`,
      name: `P${i}`,
      seat: i,
      team: i < 3 ? 1 : 2,
      emperor: i % 3 === 1,
      range_of_influence: i % 3 === 1 ? 2 : 1,
    }) as PlayerView;
  const seats = [0, 1, 2, 3, 4, 5].map(p);
  seats[2].in_range = ["p1", "p3"];
  seats[2].attack_neighbours = ["p3"];
  seats[1].in_range = ["p0", "p2", "p3", "p5"];
  seats[1].attack_neighbours = [];

  it("marks a general's neighbour attackable and the far emperor out of range", () => {
    expect(influenceMark(seats, "p2", seats[3])).toBe("attackable");
    expect(influenceMark(seats, "p2", seats[4])).toBe("out-of-range");
  });
  it("marks an emperor's reach without any attack", () => {
    expect(influenceMark(seats, "p1", seats[3])).toBe("in-range");
    expect(influenceMark(seats, "p1", seats[4])).toBe("out-of-range");
  });
  it("marks nothing on yourself, a teammate, for a spectator or off the variant", () => {
    expect(influenceMark(seats, "p2", seats[2])).toBeNull();
    expect(influenceMark(seats, "p2", seats[1])).toBeNull();
    expect(influenceMark(seats, null, seats[3])).toBeNull();
    const ffa = [
      { id: "a", seat: 0 },
      { id: "b", seat: 1 },
    ] as PlayerView[];
    expect(influenceMark(ffa, "a", ffa[1])).toBeNull();
  });
  it("names who is in a player's range, in seat order", () => {
    expect(inRangeNames(seats, seats[1])).toEqual(["P0", "P2", "P3", "P5"]);
  });
  it("names them as the board does, by display name (#10242)", () => {
    const shown = seats.map((s) => (s.seat === 3 ? { ...s, display_name: "Dee" } : s));
    expect(inRangeNames(shown, shown[1])).toEqual(["P0", "P2", "Dee", "P5"]);
  });
});

describe("starMark (#8524, ADR 0252)", () => {
  // Seat s's enemies are s+2 and s+3 (mod 5).
  const ids = ["p0", "p1", "p2", "p3", "p4"];
  const seats = ids.map(
    (id, s) =>
      ({
        id,
        name: id.toUpperCase(),
        seat: s,
        star_enemies: [ids[(s + 2) % 5], ids[(s + 3) % 5]],
      }) as PlayerView,
  );

  it("marks the viewer's two enemies and its two allies", () => {
    expect(seats.map((s) => starMark(seats, "p0", s))).toEqual([
      null,
      "ally",
      "enemy",
      "enemy",
      "ally",
    ]);
  });

  it("marks nobody for a spectator, a departed ally or a table without Star", () => {
    expect(starMark(seats, null, seats[2])).toBeNull();
    expect(starMark(seats, "p0", { ...seats[1], eliminated: true })).toBeNull();
    // #10193: an enemy who is out stays marked.
    expect(starMark(seats, "p0", { ...seats[2], eliminated: true })).toBe("enemy");
    const plain = seats.map((s) => ({ ...s, star_enemies: undefined }));
    expect(starMark(plain, "p0", plain[2])).toBeNull();
  });

  it("names a seat's enemies", () => {
    expect(starEnemyNames(seats, seats[1])).toEqual(["P3", "P4"]);
  });

  it("names them as the board does, by display name (#10242)", () => {
    const shown = seats.map((s) => (s.id === "p4" ? { ...s, display_name: "Ed" } : s));
    expect(starEnemyNames(shown, shown[1])).toEqual(["P3", "Ed"]);
  });
});
