import { describe, expect, it } from "vitest";
import type { AutoTapPreview } from "./api";
import { castPreviewParams, castPreviewParamsFromPayload } from "./castPreview";
import {
  hasLoyaltyChoice,
  loyaltyChoices,
  loyaltyLimit,
  loyaltyTotal,
  loyaltyWalkers,
  stepLoyalty,
} from "./loyaltyPay";
import type { CardView } from "./protocol";
import { applyCastChoices } from "./targeting";

// loyaltyPay.test.ts — S82 GAP12 (#6479): the loyalty picker's pure half,
// and the loyalty_payments field on the cast payload and the preview query.

function stolen(walkers: { id: string; loyalty: number }[], max = 4): CardView {
  return {
    instance_id: "stolen",
    name: "Their Insight",
    loyalty_pay: { walkers, max },
  } as unknown as CardView;
}

describe("loyalty picker", () => {
  it("reads the server's walkers, skipping any with no loyalty", () => {
    const card = stolen([
      { id: "a", loyalty: 4 },
      { id: "b", loyalty: 0 },
    ]);
    expect(loyaltyWalkers(card).map((w) => w.id)).toEqual(["a"]);
    expect(hasLoyaltyChoice(card)).toBe(true);
    expect(hasLoyaltyChoice(stolen([]))).toBe(false);
    expect(hasLoyaltyChoice({ instance_id: "x" } as unknown as CardView)).toBe(false);
  });

  it("caps by the preview's budget, and by the loyalty there is", () => {
    const card = stolen([{ id: "a", loyalty: 3 }], 9);
    const preview = { ok: true, cost: "{2}{W}{R}", loyalty_budget: 4 } as AutoTapPreview;
    expect(loyaltyLimit(preview, card)).toBe(3);
    expect(loyaltyLimit({ ...preview, loyalty_budget: 2 }, card)).toBe(2);
    expect(loyaltyLimit(null, card)).toBe(3);
    expect(loyaltyLimit({ ok: true, cost: "{0}" } as AutoTapPreview, card)).toBe(0);
  });

  it("steps one walker within its loyalty and the whole within the cap", () => {
    const a = { id: "a", loyalty: 2 };
    const b = { id: "b", loyalty: 5 };
    let amounts: Record<string, number> = {};
    amounts = stepLoyalty(amounts, a, 1, 3);
    amounts = stepLoyalty(amounts, a, 1, 3);
    amounts = stepLoyalty(amounts, a, 1, 3);
    expect(amounts.a).toBe(2);
    amounts = stepLoyalty(amounts, b, 5, 3);
    expect(amounts.b).toBe(1);
    expect(loyaltyTotal(amounts)).toBe(3);
    amounts = stepLoyalty(amounts, a, -5, 3);
    expect(amounts.a).toBe(0);
    expect(loyaltyChoices([a, b], amounts)).toEqual([{ permanentID: "b", amount: 1 }]);
  });
});

describe("loyalty on the wire", () => {
  it("rides cast_spell as loyalty_payments, and is omitted when nothing is paid", () => {
    const params: Record<string, unknown> = {};
    applyCastChoices(params, {
      loyaltyPayments: [
        { permanentID: "a", amount: 2 },
        { permanentID: "b", amount: 0 },
      ],
    });
    expect(params.loyalty_payments).toEqual([{ permanent_id: "a", amount: 2 }]);
    const none: Record<string, unknown> = {};
    applyCastChoices(none, { loyaltyPayments: [{ permanentID: "a", amount: 0 }] });
    expect(none.loyalty_payments).toBeUndefined();
  });

  it("reaches the preview from the choices and from a stashed payload", () => {
    expect(
      castPreviewParams({ loyaltyPayments: [{ permanentID: "a", amount: 1 }] }).loyaltyPayments,
    ).toEqual([{ permanentID: "a", amount: 1 }]);
    expect(
      castPreviewParamsFromPayload({
        loyalty_payments: [{ permanent_id: "a", amount: 2 }, { permanent_id: "b" }, "x"],
      }).loyaltyPayments,
    ).toEqual([{ permanentID: "a", amount: 2 }]);
  });
});
