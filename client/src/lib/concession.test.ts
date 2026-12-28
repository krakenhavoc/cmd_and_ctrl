import { describe, it, expect } from "vitest";
import { concessionUndoable } from "./concession";

type View = Parameters<typeof concessionUndoable>[0];
type Seat = View["seats"][number];

const seat = (id: string, over: Partial<Seat> = {}): Seat => ({ id, undos_remaining: 1, ...over });
const view = (seats: Seat[], over: Partial<View> = {}): View => ({
  state: "active",
  seats,
  ...over,
});
const out = { eliminated: true };

describe("concessionUndoable (#9505)", () => {
  it("is true while the game would go on without the viewer", () => {
    expect(concessionUndoable(view([seat("a"), seat("b"), seat("c")]), "a")).toBe(true);
    expect(
      concessionUndoable(view([seat("a", { undos_remaining: -1 }), seat("b"), seat("c")]), "a"),
    ).toBe(true);
  });

  it("is false when the concession ends the game", () => {
    expect(concessionUndoable(view([seat("a"), seat("b")]), "a")).toBe(false);
    expect(concessionUndoable(view([seat("a"), seat("b"), seat("c", out)]), "a")).toBe(false);
  });

  it("is false in a match, during the opening roll, with no undo left and for anyone not playing", () => {
    const three = [seat("a"), seat("b"), seat("c")];
    expect(concessionUndoable(view(three, { match: {} as View["match"] }), "a")).toBe(false);
    expect(concessionUndoable(view(three, { opening_roll: { rounds: [] } }), "a")).toBe(false);
    expect(concessionUndoable(view(three, { state: "ended" }), "a")).toBe(false);
    expect(concessionUndoable(view(three), null)).toBe(false);
    for (const none of [0, undefined]) {
      const v = view([seat("a", { undos_remaining: none }), seat("b"), seat("c")]);
      expect(concessionUndoable(v, "a")).toBe(false);
    }
    expect(concessionUndoable(view([seat("a", out), seat("b"), seat("c")]), "a")).toBe(false);
  });

  it("counts sides, not seats: a Two-Headed Giant team concedes together", () => {
    const v = view(
      [1, 1, 2, 2].map((team, i) => seat("abcd"[i], { team })),
      {
        teams: [{ team: 1 }, { team: 2 }] as View["teams"],
      },
    );
    expect(concessionUndoable(v, "a")).toBe(false);
  });

  it("lets an Emperor general go alone, and an emperor take the team along", () => {
    const seats = (gone: string[]) =>
      [..."abcdef"].map((id, i) =>
        seat(id, { team: i < 3 ? 1 : 2, emperor: i % 3 === 1, eliminated: gone.includes(id) }),
      );
    expect(concessionUndoable(view(seats([])), "a")).toBe(true);
    expect(concessionUndoable(view(seats([])), "b")).toBe(false);
    // Down to the two emperors and one general: he still leaves two sides.
    expect(concessionUndoable(view(seats(["c", "d", "f"])), "a")).toBe(true);
  });

  it("is false at a Star table when it leaves somebody without enemies", () => {
    const seats = (gone: string[]) =>
      [..."abcde"].map((id, i) =>
        seat(id, {
          star_enemies: ["abcde"[(i + 2) % 5], "abcde"[(i + 3) % 5]],
          eliminated: gone.includes(id),
        }),
      );
    expect(concessionUndoable(view(seats([])), "a")).toBe(true);
    // a and b are d's two enemies.
    expect(concessionUndoable(view(seats(["b"])), "a")).toBe(false);
    expect(concessionUndoable(view(seats(["c"])), "a")).toBe(true);
  });
});
