// payToPrevent.test.ts — S82 (#5458): Guardian Angel's "pay {1}: prevent the
// next 1 damage" buttons are live exactly when the viewer's legal_moves
// carry the server's pay_to_prevent move for that recipient, and send its
// params.

import { describe, expect, it } from "vitest";
import { payToPreventButtons } from "./payToPrevent";
import type { GameView, PayToPreventView } from "./protocol";

const ME = "me";
const row: PayToPreventView = {
  target: "bear1",
  target_name: "Grizzly Bears",
  cost: "{1}",
  amount: 1,
  source_name: "Guardian Angel",
};
const move = {
  type: "special_action",
  player: ME,
  kind: "special_action",
  label: "Pay {1}: prevent the next 1 damage to Grizzly Bears",
  params: { card_id: "bear1", kind: "pay_to_prevent", strict: true, auto_tap: true },
};

const viewWith = (moves: unknown[]): GameView => ({ legal_moves: moves }) as unknown as GameView;

describe("pay-to-prevent buttons (S82, Guardian Angel)", () => {
  it("is live with the server's move, and sends its params", () => {
    const [b] = payToPreventButtons(viewWith([move]), ME, [row]);
    expect(b.enabled).toBe(true);
    expect(b.text).toBe("Pay {1}: prevent 1 to Grizzly Bears");
    expect(b.what).toBe("Grizzly Bears ({1}, Guardian Angel)");
    expect(b.params).toEqual(move.params);
    expect(b.title).toContain("prevent the next 1 damage");
  });

  it("is greyed without it", () => {
    const [b] = payToPreventButtons(viewWith([]), ME, [row]);
    expect(b.enabled).toBe(false);
    expect(b.params).toBeNull();
    expect(b.title).toContain("could cast an instant");
  });

  it("does not take another recipient's move", () => {
    const other = { ...move, params: { ...move.params, card_id: "bear2" } };
    const [b] = payToPreventButtons(viewWith([other]), ME, [row]);
    expect(b.enabled).toBe(false);
  });

  it("shows nothing with no payment or no viewer", () => {
    expect(payToPreventButtons(viewWith([move]), ME, undefined)).toEqual([]);
    expect(payToPreventButtons(viewWith([move]), null, [row])).toEqual([]);
  });
});
