import { describe, expect, it } from "vitest";
import { reductionColorModeSpec } from "./costBranch";
import { applyCastChoices } from "./targeting";
import { castPreviewParams, castPreviewParamsFromPayload } from "./castPreview";

// S9-12: Lona, Tracker of the Known's "cost {W}, {U}, {B}, {R}, or {G}
// less". The picker offers one option per colour the server lists, and
// the choice rides cast_spell and the auto-tap preview as
// `reduction_color`.

describe("chosen-colour cost reduction", () => {
  it("asks one option per colour of the cost", () => {
    const spec = reductionColorModeSpec(["W", "U"]);
    expect(spec.min).toBe(1);
    expect(spec.max).toBe(1);
    expect(spec.options.map((o) => o.label)).toEqual(["{W} less", "{U} less"]);
  });

  it("rides cast_spell as reduction_color, omitted when unset", () => {
    const params: Record<string, unknown> = {};
    applyCastChoices(params, { reductionColor: "U" });
    expect(params.reduction_color).toBe("U");
    const none: Record<string, unknown> = {};
    applyCastChoices(none, {});
    expect(none).not.toHaveProperty("reduction_color");
  });

  it("is kept by the auto-tap preview, from choices and from a payload", () => {
    expect(castPreviewParams({ reductionColor: "W" }).reductionColor).toBe("W");
    expect(castPreviewParamsFromPayload({ reduction_color: "G" }).reductionColor).toBe("G");
  });
});
