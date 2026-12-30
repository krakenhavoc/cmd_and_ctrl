// #10191: Star seats five players and Emperor six. Every seat wears a
// player's colour, never the spectator grey, and no seat wears the
// other team's colour.

import { describe, expect, it } from "vitest";

import { seatColor } from "./colors";
import type { PlayerView } from "./protocol";
import { emperorTeamOfSeat, seatTeamColor, teamColor, teamOfSeat, teamPlates } from "./teams";

const SPECTATOR = seatColor(-1);

describe("seat colours", () => {
  it("gives each of six seats its own player colour", () => {
    const six = [0, 1, 2, 3, 4, 5].map(seatColor);
    for (const c of six) expect(c).not.toBe(SPECTATOR);
    expect(new Set(six).size).toBe(6);
  });

  it("still greys a spectator and a seat past the sixth", () => {
    expect(seatColor(6)).toBe(SPECTATOR);
    expect(seatColor(1.5)).toBe(SPECTATOR);
  });
});

describe("team colours", () => {
  it("never gives an Emperor seat the other team's colour", () => {
    for (let seat = 0; seat < 6; seat++) {
      const other = emperorTeamOfSeat(seat) === 1 ? 2 : 1;
      expect(seatColor(seat)).not.toBe(teamColor(other, true));
    }
  });

  it("never gives a Two-Headed Giant seat the other team's colour", () => {
    for (let seat = 0; seat < 4; seat++) {
      const other = teamOfSeat(seat) === 1 ? 2 : 1;
      expect(seatColor(seat)).not.toBe(teamColor(other));
    }
  });

  it("takes an Emperor team's colour from its emperor", () => {
    expect(teamColor(1, true)).toBe(seatColor(1));
    expect(teamColor(2, true)).toBe(seatColor(4));
    expect(teamColor(1)).toBe(seatColor(0));
    expect(teamColor(2)).toBe(seatColor(2));
  });

  it("reads the table from the seat and the plate", () => {
    const emperor = [0, 1, 2, 3, 4, 5].map(
      (i) =>
        ({
          id: `p${i}`,
          name: `P${i}`,
          seat: i,
          team: emperorTeamOfSeat(i),
          emperor: i % 3 === 1,
          range_of_influence: i % 3 === 1 ? 2 : 1,
          life: 30,
        }) as PlayerView,
    );
    expect(seatTeamColor(emperor[2]!)).toBe(seatColor(1));
    expect(teamPlates(emperor, undefined, "p0", undefined).map((p) => p.color)).toEqual([
      seatColor(1),
      seatColor(4),
    ]);
    const giant = { id: "g", name: "G", seat: 2, team: 2, life: 30 } as PlayerView;
    expect(seatTeamColor(giant)).toBe(seatColor(2));
    expect(seatTeamColor({ ...giant, team: undefined })).toBeUndefined();
  });
});
