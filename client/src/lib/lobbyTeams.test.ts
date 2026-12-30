// #10197: how a team table's lobby tiles group by team and which are the
// viewer's. #10195: what a Star table's tiles say about enemies.

import { describe, expect, it } from "vitest";

import type { SeatInfo } from "./api";
import { L } from "./labels";
import {
  lobbyStarSeat,
  lobbyTeamLayout,
  onMyLobbyTeam,
  starEnemySeatsOf,
  startsLobbyTeam,
} from "./lobbyTeams";

const twoHG = { two_headed_giant: true };
const emperor = { emperor: true };
const ffa = {};

describe("lobbyTeamLayout", () => {
  it("lays a Two-Headed Giant table out in pairs and an Emperor table in rows of three", () => {
    expect(lobbyTeamLayout(twoHG)).toBe("pairs");
    expect(lobbyTeamLayout(emperor)).toBe("trios");
    expect(lobbyTeamLayout(ffa)).toBeUndefined();
    expect(lobbyTeamLayout({ star: true } as never)).toBeUndefined();
  });
});

describe("onMyLobbyTeam", () => {
  it("is the viewer's seat and their teammates' at Two-Headed Giant", () => {
    expect([0, 1, 2, 3].map((s) => onMyLobbyTeam(twoHG, s, 1))).toEqual([true, true, false, false]);
    expect([0, 1, 2, 3].map((s) => onMyLobbyTeam(twoHG, s, 3))).toEqual([false, false, true, true]);
  });

  it("is the viewer's three at Emperor", () => {
    expect([0, 1, 2, 3, 4, 5].map((s) => onMyLobbyTeam(emperor, s, 4))).toEqual([
      false,
      false,
      false,
      true,
      true,
      true,
    ]);
  });

  it("is never true for a spectator or at a table without teams", () => {
    expect(onMyLobbyTeam(twoHG, 0, null)).toBe(false);
    expect(onMyLobbyTeam(twoHG, 0, undefined)).toBe(false);
    expect(onMyLobbyTeam(ffa, 0, 0)).toBe(false);
  });
});

describe("startsLobbyTeam", () => {
  it("is the second team's first seat", () => {
    expect([0, 1, 2, 3].map((s) => startsLobbyTeam(twoHG, s))).toEqual([false, false, true, false]);
    expect([0, 1, 2, 3, 4, 5].map((s) => startsLobbyTeam(emperor, s))).toEqual([
      false,
      false,
      false,
      true,
      false,
      false,
    ]);
    expect([0, 1, 2, 3].map((s) => startsLobbyTeam(ffa, s))).toEqual([false, false, false, false]);
  });
});

describe("a Star lobby (#10195, ADR 0252 §2)", () => {
  const star = { star: true };
  const taken = (seat: number, name: string): SeatInfo =>
    ({ player_id: `p${seat}`, name, seat, deck_uploaded: false }) as SeatInfo;
  // Seats 1, 2 and 4 (0-based 0, 1, 3) taken; 3 and 5 open.
  const slots = [taken(0, "Ann"), taken(1, "Bo"), null, taken(3, "Di"), null];

  it("gives seat s the two seats not beside it, s+2 and s+3 around five", () => {
    expect([0, 1, 2, 3, 4].map(starEnemySeatsOf)).toEqual([
      [2, 3],
      [3, 4],
      [4, 0],
      [0, 1],
      [1, 2],
    ]);
  });

  it("names your enemies on your own tile, an open one by its seat", () => {
    expect(lobbyStarSeat(star, slots, 0, 0)).toEqual({
      enemies: L.yourStarEnemies("seat 3 and Di"),
    });
    expect(lobbyStarSeat(star, slots, 3, 3)).toEqual({ enemies: L.yourStarEnemies("Ann and Bo") });
  });

  it("tags every other seat Enemy or Ally to you", () => {
    expect([1, 2, 3, 4].map((s) => lobbyStarSeat(star, slots, s, 0)?.mark)).toEqual([
      "ally",
      "enemy",
      "enemy",
      "ally",
    ]);
  });

  it("names each seat's enemies for someone with no seat there", () => {
    expect(lobbyStarSeat(star, slots, 1, null)).toEqual({
      enemies: L.starSeatEnemies("Di and seat 5"),
    });
    expect(lobbyStarSeat(star, slots, 4, undefined)?.mark).toBeUndefined();
  });

  it("says nothing at any other table", () => {
    expect(lobbyStarSeat({}, slots, 0, 0)).toBeUndefined();
    expect(lobbyStarSeat({ star: false }, slots, 0, 0)).toBeUndefined();
  });
});
