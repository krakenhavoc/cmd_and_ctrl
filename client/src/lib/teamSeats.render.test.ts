// @vitest-environment jsdom
//
// #8521 (ADR 0248): a Two-Headed Giant table's lobby tile carries its
// team, and the host's seat picker swaps it with another seat.

import { afterEach, describe, expect, it, vi } from "vitest";

import SeatTile from "./components/SeatTile.svelte";
import { L } from "./labels";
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
});
