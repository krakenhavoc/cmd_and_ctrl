// ransom.test.ts — S9-12: the seat's ransom buttons (Frogkin Kidnapper's
// "Its owner may pay {3} at any time to return it to their hand") are live
// exactly when the viewer's legal_moves carry the server's ransom move for
// that card, and send its params.

import { describe, expect, it } from "vitest";
import { ransomButtons } from "./ransom";
import type { GameView, RansomView } from "./protocol";

const ME = "me";
const row: RansomView = { id: "bolt", name: "Lightning Bolt", cost: "{3}" };
const move = {
  type: "special_action",
  player: ME,
  kind: "special_action",
  label: "Pay {3}: return Lightning Bolt to hand (ransom)",
  params: { card_id: "bolt", kind: "ransom", strict: true, auto_tap: true },
};

const viewWith = (moves: unknown[]): GameView => ({ legal_moves: moves }) as unknown as GameView;

describe("ransom buttons (S9-12)", () => {
  it("is live with the server's move, and sends its params", () => {
    const [b] = ransomButtons(viewWith([move]), ME, [row]);
    expect(b.enabled).toBe(true);
    expect(b.text).toBe("Ransom {3}: Lightning Bolt");
    expect(b.params).toEqual(move.params);
  });

  it("is greyed without it", () => {
    const [b] = ransomButtons(viewWith([]), ME, [row]);
    expect(b.enabled).toBe(false);
    expect(b.params).toBeNull();
    expect(b.title).toContain("when you have priority");
  });

  it("renders nothing with no ransom", () => {
    expect(ransomButtons(viewWith([move]), ME, undefined)).toEqual([]);
  });
});
