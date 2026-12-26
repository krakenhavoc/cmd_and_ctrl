import { describe, expect, it } from "vitest";

import type { GameMeta, SeatInfo } from "./api";
import { canArrangeTeams, swapOptions, teamOfSeat } from "./teams";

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

  it("offers every other seat, in seat order, named by seat and team", () => {
    const g = table();
    expect(swapOptions(g, g.players[1]).map((o) => o.label)).toEqual([
      "Seat 2 · Team 1 · Bob",
      "Seat 3 · Team 2 · Carol",
    ]);
  });
});
