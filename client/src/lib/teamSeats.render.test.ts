// @vitest-environment jsdom
//
// #8521 (ADR 0248): a Two-Headed Giant table's lobby tile carries its
// team, and the host's seat picker swaps it with another seat. #10197:
// the team reads in its colour, "Your team" on the viewer's, and an
// emperor's tile is marked more strongly than a general's.

import { afterEach, describe, expect, it, vi } from "vitest";

import SeatTile from "./components/SeatTile.svelte";
import { L } from "./labels";
import { teamColor } from "./teams";
import { seatTileText } from "./tablesPage";
import { cleanup, flushSync, render } from "./test/render.svelte";

const seat = { player_id: "p1", name: "Bea", seat: 1, deck_uploaded: false };

afterEach(cleanup);

describe("a Two-Headed Giant seat tile", () => {
  it("shows its team and swaps through the picker", () => {
    const onswap = vi.fn();
    const { container } = render(
      SeatTile as never,
      {
        seat: 1,
        p: seat,
        text: seatTileText(seat as never, undefined),
        team: 1,
        swap: {
          options: [{ id: "p2", label: "Seat 3 · Team 2 · Cy" }],
          disabled: false,
          onswap,
        },
      } as never,
    );
    expect(container.querySelector(".seatno")?.textContent).toContain(L.teamName(1));
    const select = container.querySelector<HTMLSelectElement>(
      `select[aria-label="${L.seatSwap("Bea")}"]`,
    );
    expect(select).not.toBeNull();
    select!.value = "p2";
    select!.dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    expect(onswap).toHaveBeenCalledWith("p2");
    expect(select!.value).toBe("");
  });

  it("draws neither at a free-for-all table", () => {
    const { container } = render(
      SeatTile as never,
      { seat: 1, p: seat, text: seatTileText(seat as never, undefined) } as never,
    );
    expect(container.querySelector(".seatno")?.textContent).not.toContain("Team");
    expect(container.querySelector("select")).toBeNull();
  });

  it("draws the team in its colour, and Your team on the viewer's", () => {
    const theirs = render(
      SeatTile as never,
      {
        seat: 2,
        p: { ...seat, seat: 2 },
        text: seatTileText(seat as never, undefined),
        team: 2,
      } as never,
    ).container;
    const tile = theirs.querySelector<HTMLElement>(".tile")!;
    expect(tile.classList.contains("teamed")).toBe(true);
    expect(tile.style.getPropertyValue("--team")).toBe(teamColor(2));
    expect(theirs.querySelector(".team")?.textContent).toBe(L.teamName(2));
    expect(theirs.querySelector(".team.mine")).toBeNull();
    cleanup();

    const mine = render(
      SeatTile as never,
      {
        seat: 1,
        p: seat,
        text: seatTileText(seat as never, undefined),
        team: 1,
        teamMine: true,
      } as never,
    ).container;
    expect(mine.querySelector(".team.mine")?.textContent).toBe(L.yourTeam);
    expect(mine.querySelector(".seatno")?.textContent).not.toContain(L.teamName(1));
  });

  it("marks the first tile of the second team for the grid's gap", () => {
    const { container } = render(
      SeatTile as never,
      { seat: 2, p: null, team: 2, teamStart: true } as never,
    );
    expect(container.querySelector(".tile")?.classList.contains("team-start")).toBe(true);
  });

  it("gives an emperor's tile a filled role with a crown, and a general's none", () => {
    const emperor = render(
      SeatTile as never,
      {
        seat: 1,
        p: seat,
        text: seatTileText(seat as never, undefined),
        team: 1,
        role: L.emperorRole,
      } as never,
    ).container;
    const role = emperor.querySelector(".role");
    expect(role?.classList.contains("emperor")).toBe(true);
    expect(role?.textContent).toContain(L.emperorRole);
    expect(role?.querySelector("svg")).not.toBeNull();
    cleanup();

    const general = render(
      SeatTile as never,
      { seat: 0, p: null, team: 1, role: L.generalRole } as never,
    ).container;
    expect(general.querySelector(".role")?.classList.contains("emperor")).toBe(false);
    expect(general.querySelector(".role svg")).toBeNull();
  });
});
