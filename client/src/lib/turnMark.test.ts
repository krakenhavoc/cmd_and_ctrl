import { describe, expect, it } from "vitest";
import type { GameView } from "./protocol";
import { inMarkedTurn, markTurn } from "./turnMark";

const view = (id: string, seq: number, step = "precombat_main") =>
  ({ id, turn: { seq, step } }) as unknown as GameView;

describe("turnMark (#9316, #9321)", () => {
  it("matches every step of the turn it was made in, and no other turn", () => {
    const mark = markTurn(view("g", 5));
    expect(inMarkedTurn(mark, view("g", 5, "end"))).toBe(true);
    expect(inMarkedTurn(mark, view("g", 6))).toBe(false);
    expect(inMarkedTurn(mark, view("g", 9))).toBe(false);
  });

  it("does not carry over to a rematch, which counts its turns afresh", () => {
    expect(inMarkedTurn(markTurn(view("g", 1)), view("g2", 1))).toBe(false);
  });

  it("is nothing without a turn", () => {
    expect(markTurn(null)).toBeNull();
    expect(markTurn({ id: "g" } as unknown as GameView)).toBeNull();
    expect(inMarkedTurn(null, view("g", 1))).toBe(false);
    expect(inMarkedTurn({ game: "g", seq: 1 }, null)).toBe(false);
  });
});
