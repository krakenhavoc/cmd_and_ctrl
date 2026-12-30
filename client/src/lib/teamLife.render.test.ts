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
      {
        team: 1,
        mine: false,
        names: ["Alice", "Bob"],
        life: 24,
        poison: 0,
        lost: false,
        active: false,
      },
      {
        team: 2,
        mine: false,
        names: ["Cy", "Dee"],
        life: 30,
        poison: 3,
        lost: false,
        active: true,
      },
    ]);
  });

  // #10194: the viewer's team first, as on the board's team plates; a
  // spectator keeps team order.
  it("puts the viewer's team first and keeps team order for a spectator", () => {
    expect(teamReadouts(teams, seats, 2, "d").map((t) => [t.team, t.mine])).toEqual([
      [2, true],
      [1, false],
    ]);
    expect(teamReadouts(teams, seats, 2, "a").map((t) => [t.team, t.mine])).toEqual([
      [1, true],
      [2, false],
    ]);
    expect(teamReadouts(teams, seats, 2, null).map((t) => t.team)).toEqual([1, 2]);
    expect(teamReadouts(teams, seats, 2, "spectator").map((t) => t.mine)).toEqual([false, false]);
  });

  it("names players by the name the board shows", () => {
    const shown = seats.map((s) => (s.id === "a" ? { ...s, display_name: "Al" } : s));
    expect(teamReadouts(teams, shown, 2)[0].names).toEqual(["Al", "Bob"]);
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

  it("reads the viewer's team as 'Your team', first, in its team colour (#10194)", () => {
    const c = render(
      TeamLife as never,
      { teams, seats, activeTeam: 2, viewerID: "c" } as never,
    ).container;
    const entries = [...c.querySelectorAll<HTMLElement>(".team")];
    expect(entries.map((e) => e.dataset.team)).toEqual(["2", "1"]);
    expect(entries[0].querySelector(".name")?.textContent).toBe(L.yourTeam);
    expect(entries[0].hasAttribute("data-mine")).toBe(true);
    expect(entries[0].title).toBe(`${L.teamName(2)}, your team: Cy & Dee — their turn`);
    expect(entries[1].querySelector(".name")?.textContent).toBe(L.teamName(1));
    expect(entries[1].hasAttribute("data-mine")).toBe(false);
    expect(entries[1].title).toBe(`${L.teamName(1)}: Alice & Bob`);
    for (const e of entries) {
      expect(e.style.getPropertyValue("--team-color")).not.toBe("");
      expect(e.querySelector(".dot")).not.toBeNull();
    }
    expect(entries[0].style.getPropertyValue("--team-color")).not.toBe(
      entries[1].style.getPropertyValue("--team-color"),
    );
  });

  it("names no team 'Your team' for a spectator", () => {
    const c = render(TeamLife as never, { teams, seats, activeTeam: 2 } as never).container;
    expect(c.textContent).not.toContain(L.yourTeam);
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

  // #10221: the turn line uses the names the seats and team plates show.
  it("names the active players by their display names", () => {
    const named = seats.map((p) => (p.name === "Cy" ? { ...p, display_name: "Cyrus" } : p));
    const at = (t: TurnView) =>
      render(PhaseDisplay as never, { turn: t, seats: named, mulligansOpen: false } as never)
        .container;
    expect(at(turn).querySelector(".active-name")?.textContent).toBe("Cyrus & Dee");
    cleanup();
    expect(at({ ...turn, active_team: undefined }).querySelector(".active-name")?.textContent).toBe(
      "Cyrus",
    );
  });
});
