// @vitest-environment jsdom
//
// #9950: a team table shows each team together. The board draws a plate
// per team in the team's colour, "Your team" for the viewer's, and at a
// Two-Headed Giant table the team's shared life and poison once on it
// (CR 810.3, 810.4, 810.9, 810.10); the pickers group a team's players
// under the team's lead and life (CR 805.10b).

import { afterEach, describe, expect, it, vi } from "vitest";

import TeamPlateView from "./components/board/TeamPlate.svelte";
import { L } from "./labels";
import type { PlayerView, TeamView } from "./protocol";
import {
  groupByTeam,
  lifeOnTeamPlate,
  onViewersTeam,
  teamColor,
  teamGroupLead,
  teamPlates,
} from "./teams";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const seats = [
  { id: "a", name: "Alice", seat: 0, team: 1, life: 24 },
  { id: "b", name: "Bob", seat: 1, team: 1, life: 24 },
  { id: "c", name: "Cy", seat: 2, team: 2, life: 30, poison: 3 },
  { id: "d", name: "Dee", seat: 3, team: 2, life: 30, poison: 3 },
] as unknown as PlayerView[];

const teams: TeamView[] = [
  { team: 2, players: ["c", "d"], life: 30, poison: 3 },
  { team: 1, players: ["a", "b"], life: 24 },
];

describe("teamPlates", () => {
  it("is the viewer's team first, each team's shared totals once", () => {
    expect(teamPlates(seats, teams, "c", 1)).toEqual([
      {
        team: 2,
        mine: true,
        color: teamColor(2),
        names: ["Cy", "Dee"],
        life: 30,
        poison: 3,
        lost: false,
        active: false,
      },
      {
        team: 1,
        mine: false,
        color: teamColor(1),
        names: ["Alice", "Bob"],
        life: 24,
        poison: 0,
        lost: false,
        active: true,
      },
    ]);
  });

  it("has no totals at an Emperor table, which shares none (CR 809.4)", () => {
    const emperor = [0, 1, 2, 3, 4, 5].map(
      (i) => ({ id: `p${i}`, name: `P${i}`, seat: i, team: i < 3 ? 1 : 2, life: 30 }) as PlayerView,
    );
    const plates = teamPlates(emperor, undefined, "p4", undefined);
    expect(plates.map((p) => [p.team, p.mine, p.life])).toEqual([
      [2, true, undefined],
      [1, false, undefined],
    ]);
  });

  it("is empty for a spectator and at a table without teams", () => {
    expect(teamPlates(seats, teams, null, 1)).toEqual([]);
    const plain = seats.map((s) => ({ ...s, team: undefined }));
    expect(teamPlates(plain, undefined, "a", undefined)).toEqual([]);
  });
});

describe("the seat's own life at a team table", () => {
  it("moves to the plate for a player of a Two-Headed Giant table", () => {
    for (const s of seats) expect(lifeOnTeamPlate(seats, teams, "a", s)).toBe(true);
  });
  it("stays on the seat for a spectator and at an Emperor table", () => {
    expect(lifeOnTeamPlate(seats, teams, null, seats[0]!)).toBe(false);
    expect(lifeOnTeamPlate(seats, undefined, "a", seats[0]!)).toBe(false);
  });
  it("knows the viewer's team", () => {
    expect(seats.map((s) => onViewersTeam(seats, "a", s))).toEqual([true, true, false, false]);
    expect(onViewersTeam(seats, null, seats[0]!)).toBe(false);
  });
});

describe("the pickers' team groups", () => {
  it("leads a team with its name and shared life", () => {
    expect(teamGroupLead(teams, seats[2]!)).toBe(L.teamLifeLead(2, 30));
    expect(teamGroupLead(undefined, seats[2]!)).toBe(L.teamName(2));
    expect(teamGroupLead(teams, { ...seats[2]!, team: undefined })).toBeUndefined();
  });
  it("keeps each team together, in seat order", () => {
    const mixed = [seats[3]!, seats[0]!, seats[2]!, seats[1]!];
    expect(groupByTeam(mixed).map((s) => s.id)).toEqual(["a", "b", "c", "d"]);
    const plain = mixed.map((s) => ({ ...s, team: undefined }));
    expect(groupByTeam(plain)).toBe(plain);
  });
  it("gives the two teams two colours", () => {
    expect(teamColor(1)).not.toBe(teamColor(2));
  });
});

describe("TeamPlate", () => {
  it("names your team and says its shared life once, with steppers", () => {
    const onChangeLife = vi.fn();
    const [mine] = teamPlates(seats, teams, "a", 1);
    const { container } = render(TeamPlateView, { plate: mine!, onChangeLife });
    const plate = container.querySelector(`[aria-label="${L.teamPlate(1)}"]`)!;
    expect(plate.textContent).toContain(L.yourTeam);
    expect(plate.getAttribute("aria-current")).toBe("true");
    expect(plate.querySelector(".life")?.textContent).toBe("24");
    (plate.querySelector('[aria-label="lose 1 life"]') as HTMLButtonElement).click();
    expect(onChangeLife).toHaveBeenCalledWith(-1);
  });

  it("names the other team, with its poison and no steppers", () => {
    const other = teamPlates(seats, teams, "a", 1)[1]!;
    const { container } = render(TeamPlateView, { plate: other });
    const plate = container.querySelector(`[aria-label="${L.teamPlate(2)}"]`)!;
    expect(plate.textContent).toContain(L.teamName(2));
    expect(plate.querySelector(".poison")?.getAttribute("aria-label")).toBe("3 shared poison");
    expect(plate.querySelector("button")).toBeNull();
  });

  it("shows a change to the shared life once, on the plate", () => {
    const [mine] = teamPlates(seats, teams, "a", 1);
    const r = render(TeamPlateView, { plate: mine! });
    expect(r.container.querySelector("[data-life-change]")).toBeNull();
    r.setProps({ plate: { ...mine!, life: 19 } });
    expect(r.container.querySelector("[data-life-change]")?.textContent).toBe("−5");
  });
});

// #10198: an Emperor team loses when its emperor does (CR 809.5b), so its
// plate names the emperor and says their life, and fades a general who is
// out.
describe("an Emperor team's plate", () => {
  const emperorTable = (over: Partial<Record<number, Partial<PlayerView>>> = {}) =>
    [0, 1, 2, 3, 4, 5].map(
      (i) =>
        ({
          id: `p${i}`,
          name: ["Al", "Bo", "Cy", "Di", "Ed", "Fa"][i],
          seat: i,
          team: i < 3 ? 1 : 2,
          emperor: i % 3 === 1,
          range_of_influence: i % 3 === 1 ? 2 : 1,
          life: 40 - i,
          ...over[i],
        }) as PlayerView,
    );

  it("names each team's emperor and their life", () => {
    const plates = teamPlates(emperorTable(), undefined, "p0", undefined);
    expect(plates.map((p) => [p.team, p.emperor, p.generalsOut, p.lost])).toEqual([
      [1, { name: "Bo", life: 39 }, [], false],
      [2, { name: "Ed", life: 36 }, [], false],
    ]);
    const { container } = render(TeamPlateView, { plate: plates[1]! });
    const plate = container.querySelector(`[aria-label="${L.teamPlate(2)}"]`)!;
    expect(plate.querySelector("[data-emperor]")?.textContent).toBe(L.emperorOnPlate("Ed"));
    expect(plate.querySelector(".life")?.textContent).toBe("36");
    expect(plate.querySelector("button")).toBeNull();
    expect(plate.getAttribute("title")).toContain("the team loses if they lose");
  });

  it("fades a general who is out while the emperor plays on", () => {
    const seats = emperorTable({ 3: { eliminated: true } });
    const other = teamPlates(seats, undefined, "p0", undefined)[1]!;
    expect(other.generalsOut).toEqual(["Di"]);
    expect(other.lost).toBe(false);
    const { container } = render(TeamPlateView, { plate: other });
    const out = container.querySelectorAll("[data-general-out]");
    expect([...out].map((e) => e.textContent)).toEqual(["Di"]);
  });

  it("is lost once the emperor is, whatever the generals", () => {
    const seats = emperorTable({ 4: { eliminated: true, life: -2 } });
    const other = teamPlates(seats, undefined, "p0", undefined)[1]!;
    expect(other.lost).toBe(true);
    const { container } = render(TeamPlateView, { plate: other });
    expect(container.textContent).toContain(L.teamLost);
    expect(container.querySelector("[data-emperor]")).toBeNull();
  });

  it("adds nothing at a Two-Headed Giant table", () => {
    for (const p of teamPlates(seats, teams, "a", 1)) {
      expect(p.emperor).toBeUndefined();
      expect(p.generalsOut).toBeUndefined();
    }
  });
});
