import { describe, expect, it } from "vitest";
import type { GameView } from "./protocol";
import {
  handCards,
  specialActionNeedsCopy,
  specialActionNeedsDiscard,
  specialActionNeedsReturn,
  withCopy,
  withDiscard,
  withReturn,
} from "./specialActionMorphCosts";

// S82: Gathan Raiders' discard, Fathom Seer's two Islands (CR 702.37e) and
// Vesuvan Shapeshifter's copy choice (CR 708.11) as each turns face up.
function view(): GameView {
  return {
    battlefield: {
      cards: [
        {
          instance_id: "raiders",
          name: "",
          special_actions: [
            {
              kind: "turn_face_up",
              label: "Turn face up — discard a card",
              discard_options: ["c1", "c2"],
            },
          ],
        },
        {
          instance_id: "seer",
          name: "",
          special_actions: [
            {
              kind: "turn_face_up",
              label: "Turn face up — return two Islands you control to their owner's hand",
              return_options: ["i1", "i2", "i3"],
              return_count: 2,
            },
          ],
        },
        {
          instance_id: "shifter",
          name: "",
          special_actions: [
            {
              kind: "turn_face_up",
              label: "Turn face up {1}{U}",
              cost: "{1}{U}",
              copy_options: ["ogre"],
            },
          ],
        },
        { instance_id: "ogre", name: "Ogre" },
      ],
    },
    seats: [
      {
        id: "me",
        hand: { cards: [{ instance_id: "c1" }, { instance_id: "c2" }, { instance_id: "c3" }] },
      },
    ],
  } as unknown as GameView;
}

describe("S82 turn-face-up picks", () => {
  it("asks for a discard until one is named", () => {
    const params = { card_id: "raiders", kind: "turn_face_up" };
    expect(specialActionNeedsDiscard(view(), params)?.card.instance_id).toBe("raiders");
    expect(specialActionNeedsDiscard(view(), withDiscard(params, "c1"))).toBeNull();
    expect(withDiscard(params, "c2")).toEqual({ ...params, discard_id: "c2" });
    expect(handCards(view(), "me", ["c2", "c1"]).map((c) => c.instance_id)).toEqual(["c1", "c2"]);
    expect(handCards(view(), null, ["c1"])).toEqual([]);
  });

  it("asks for the returned Islands until they are named", () => {
    const params = { card_id: "seer", kind: "turn_face_up" };
    const found = specialActionNeedsReturn(view(), params);
    expect(found?.row.return_count).toBe(2);
    expect(specialActionNeedsReturn(view(), withReturn(params, ["i1", "i2"]))).toBeNull();
    expect(withReturn(params, ["i1", "i3"]).return_ids).toEqual(["i1", "i3"]);
  });

  it("asks for a copy, none allowed, until answered", () => {
    const params = { card_id: "shifter", kind: "turn_face_up" };
    expect(specialActionNeedsCopy(view(), params)?.row.copy_options).toEqual(["ogre"]);
    expect(specialActionNeedsCopy(view(), withCopy(params, null))).toBeNull();
    expect(withCopy(params, "ogre").copy_id).toBe("ogre");
    expect(withCopy(params, null).copy_id).toBe("");
  });

  it("leaves other rows alone", () => {
    const params = { card_id: "raiders", kind: "turn_face_up" };
    expect(specialActionNeedsReturn(view(), params)).toBeNull();
    expect(specialActionNeedsCopy(view(), params)).toBeNull();
    expect(specialActionNeedsDiscard(view(), { card_id: "ogre", kind: "turn_face_up" })).toBeNull();
  });
});
