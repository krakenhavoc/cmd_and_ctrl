// @vitest-environment jsdom
//
// #8521 (ADR 0248 §6): a Two-Headed Giant table shows each team's shared
// life once in the command bar (CR 810.4, 810.10), and the turn names the
// active team (CR 805.4a), whose two players are both active.

import { afterEach, describe, expect, it } from "vitest";

import PhaseDisplay from "./components/board/PhaseDisplay.svelte";
import TeamLife from "./components/board/TeamLife.svelte";
import { L } from "./labels";
import type { PlayerView, TeamView, TurnView } from "./protocol";
import { activeTeamSeats, teamReadouts } from "./teams";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const seats = [
  { id: "a", name: "Alice", seat: 0, team: 1, life: 24 },
  { id: "b", name: "Bob", seat: 1, team: 1, life: 24 },
  { id: "c", name: "Cy", seat: 2, team: 2, life: 30 },
  { id: "d", name: "Dee", seat: 3, team: 2, life: 30 },
] as unknown as PlayerView[];

const teams: TeamView[] = [
  { team: 2, players: ["c", "d"], life: 30, poison: 3 },
  { team: 1, players: ["a", "b"], life: 24 },
];

const turn = {
  seq: 5,
  number: 3,
  active_seat: 2,
  active_team: 2,
  priority_holder: 2,
  phase: "precombat_main",
  step: "precombat_main",
} as unknown as TurnView;

describe("teamReadouts", () => {
  it("is one entry per team in team order, names in seat order", () => {
    expect(teamReadouts(teams, seats, 2)).toEqual([
      { team: 1, names: ["Alice", "Bob"], life: 24, poison: 0, lost: false, active: false },
      { team: 2, names: ["Cy", "Dee"], life: 30, poison: 3, lost: false, active: true },
    ]);
  });

  it("is empty at a table without teams", () => {
    expect(teamReadouts(undefined, seats, undefined)).toEqual([]);
    expect(teamReadouts([], seats, undefined)).toEqual([]);
  });

  it("finds both active teammates and nothing without a team", () => {
    expect(activeTeamSeats(1, seats).map((s) => s.id)).toEqual(["a", "b"]);
    expect(activeTeamSeats(undefined, seats)).toEqual([]);
  });
});

describe("the command bar's team life", () => {
  it("shows each team's shared life once and marks the active team", () => {
    const c = render(TeamLife as never, { teams, seats, activeTeam: 2 } as never).container;
    const group = c.querySelector(`[role="group"][aria-label="${L.teamLife}"]`);
    expect(group).not.toBeNull();
    const entries = [...group!.querySelectorAll<HTMLElement>(".team")];
    expect(entries.map((e) => e.dataset.team)).toEqual(["1", "2"]);
    expect(entries[0].textContent).toContain(L.teamName(1));
    expect(entries[0].textContent).toContain("24");
    expect(entries[0].getAttribute("aria-current")).toBeNull();
    expect(entries[1].textContent).toContain("30");
    expect(entries[1].querySelector(".poison")?.textContent).toContain("3");
    expect(entries[1].getAttribute("aria-current")).toBe("true");
  });

  it("reads a team that lost as out", () => {
    const c = render(
      TeamLife as never,
      { teams: [{ ...teams[1], life: 0, lost: true }], seats } as never,
    ).container;
    expect(c.querySelector(".team.lost")?.textContent).toContain(L.teamLost);
  });
});

describe("the turn under shared team turns", () => {
  const mount = (t: TurnView) =>
    render(PhaseDisplay as never, { turn: t, seats, mulligansOpen: false } as never).container;

  it("names the active team and both its players", () => {
    const c = mount(turn);
    expect(c.querySelector(".active-team")?.textContent).toBe(L.teamName(2));
    expect(c.querySelector(".active-name")?.textContent).toBe("Cy & Dee");
  });

  it("names the one active player at a table without teams", () => {
    const c = mount({ ...turn, active_team: undefined });
    expect(c.querySelector(".active-team")).toBeNull();
    expect(c.querySelector(".active-name")?.textContent).toBe("Cy");
  });
});
