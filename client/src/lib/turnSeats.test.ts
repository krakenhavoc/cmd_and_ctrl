import { describe, expect, it } from "vitest";
import type { GameView } from "./protocol";
import { activeSeatIDs, prioritySeatID } from "./turnSeats";

function view(state: GameView["state"], priority = 1): GameView {
  return {
    state,
    seats: [{ id: "ann" }, { id: "ben" }],
    turn: { active_seat: 0, priority_holder: priority },
  } as unknown as GameView;
}

describe("the seats the board marks", () => {
  it("marks both in play, and nobody for parked priority", () => {
    expect([...activeSeatIDs(view("active"))]).toEqual(["ann"]);
    expect(prioritySeatID(view("active"))).toBe("ben");
    expect(prioritySeatID(view("active", -1))).toBeNull();
  });

  it("marks nobody before the game starts (#8829)", () => {
    expect([...activeSeatIDs(view("lobby"))]).toEqual([]);
    expect(prioritySeatID(view("lobby"))).toBeNull();
  });

  it("gives nobody priority once the game is over (#8830)", () => {
    expect([...activeSeatIDs(view("ended"))]).toEqual(["ann"]);
    expect(prioritySeatID(view("ended"))).toBeNull();
  });
});
