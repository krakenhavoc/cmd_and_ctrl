// #10197: how a team table's lobby tiles group by team and which are the
// viewer's.

import { describe, expect, it } from "vitest";

import { lobbyTeamLayout, onMyLobbyTeam, startsLobbyTeam } from "./lobbyTeams";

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
