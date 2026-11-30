import { describe, expect, it } from "vitest";
import type { GameView } from "./protocol";
import {
  attachOptionIDs,
  specialActionNeedsAttach,
  specialActionNeedsSacrifice,
  withAttach,
  withSacrifice,
} from "./specialActionSacrificeAttach";

// S82: Gift of Doom's turn face up — "Morph—Sacrifice another creature"
// (CR 702.37e) and "As this Aura is turned face up, you may attach it to a
// creature" (CR 708.11).
function view(): GameView {
  return {
    battlefield: {
      cards: [
        {
          instance_id: "gift",
          name: "Gift of Doom",
          special_actions: [
            {
              kind: "turn_face_up",
              label: "Turn face up — sacrifice another creature",
              sacrifice_options: ["ox", "bear"],
              attach_options: ["ox", "bear"],
            },
          ],
        },
        { instance_id: "ox", name: "Ox" },
        { instance_id: "bear", name: "Bear" },
      ],
    },
    seats: [],
  } as unknown as GameView;
}

describe("Gift of Doom's turn face up", () => {
  const params = { card_id: "gift", kind: "turn_face_up" };

  it("asks for the creature to sacrifice first", () => {
    expect(specialActionNeedsSacrifice(view(), params)?.card.instance_id).toBe("gift");
    expect(specialActionNeedsSacrifice(view(), withSacrifice(params, "ox"))).toBeNull();
  });

  it("then offers every host but the creature sacrificed", () => {
    const paid = withSacrifice(params, "ox");
    const need = specialActionNeedsAttach(view(), paid);
    expect(need).not.toBeNull();
    expect(attachOptionIDs(need!.row, paid)).toEqual(["bear"]);
  });

  it("sends no attach_id for none, and stops asking once answered", () => {
    expect(withAttach(params, null)).not.toHaveProperty("attach_id");
    expect(specialActionNeedsAttach(view(), withAttach(params, "bear"))).toBeNull();
  });
});
