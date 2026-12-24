// @vitest-environment jsdom
//
// optionalBest.render.test.ts — #7760. The cost picker asks the auto-tap
// preview how many times each optional cost's mana can be paid
// (`optional_best`) and says so under the row: a kicker the sources can't
// fund, and how far a multikicker stepper can go. It is a hint: the row
// stays clickable, because manual and paper payment stay available.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

const preview = vi.hoisted(() => ({
  best: [] as { index: number; best: number }[],
  calls: [] as { optionalCosts?: number[]; optionalBest?: boolean }[],
}));
vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(
    async (
      _g: string,
      _c: string,
      opts: { optionalBest?: boolean; cast?: { optionalCosts?: number[] } },
    ) => {
      preview.calls.push({
        optionalCosts: opts.cast?.optionalCosts,
        optionalBest: opts.optionalBest,
      });
      return {
        ok: true,
        cost: "{1}{U}",
        plan: [],
        optional_best: opts.optionalBest ? preview.best : undefined,
      };
    },
  ),
}));

import AlternativeCostModal from "./components/board/AlternativeCostModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { L } from "./labels";
import type { CardView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

beforeEach(() => {
  preview.best = [];
  preview.calls = [];
});
afterEach(cleanup);

// Into the Roil: "Kicker {1}{U}". Everflowing-style multikicker {1}.
const roil = {
  instance_id: "roil",
  name: "Into the Roil",
  owner: "me",
  controller: "me",
  mana_cost: "{1}{U}",
  optional_costs: [{ index: 0, key: "kicker", label: "Kicker {1}{U}", mana_cost: "{1}{U}" }],
} as CardView;
const multi = {
  instance_id: "multi",
  name: "Joraga Warcaller",
  owner: "me",
  controller: "me",
  mana_cost: "{G}",
  optional_costs: [
    {
      index: 0,
      key: "multikicker",
      label: "Multikicker {1}{G}",
      mana_cost: "{1}{G}",
      max_times: 20,
    },
  ],
} as CardView;

function mount(c: CardView, gameID?: string) {
  return render(
    DockHarness as never,
    {
      component: AlternativeCostModal,
      props: { card: c, gameID, onConfirm: () => {}, onCancel: () => {} },
    } as never,
  ).container;
}

async function settle(): Promise<void> {
  for (let i = 0; i < 4; i++) {
    await Promise.resolve();
    flushSync();
  }
}

const sheet = (c: HTMLElement) => c.querySelector(".dock-sheet")?.textContent ?? "";

describe("the cost picker's mana hint", () => {
  it("says a kicker can't be paid, and leaves it clickable", async () => {
    preview.best = [{ index: 0, best: 0 }];
    const c = mount(roil, "g1");
    await settle();
    expect(preview.calls[0]?.optionalBest).toBe(true);
    expect(sheet(c)).toContain(L.optionalCostManaShort);
    const row = [...c.querySelectorAll<HTMLButtonElement>(".dock-sheet .prompt-opt")].find((b) =>
      b.textContent?.includes("Kicker {1}{U}"),
    )!;
    expect(row.disabled).toBe(false);
  });

  it("says nothing on a kicker the mana pays", async () => {
    preview.best = [{ index: 0, best: 1 }];
    const c = mount(roil, "g1");
    await settle();
    expect(sheet(c)).not.toContain(L.optionalCostManaShort);
  });

  it("says how far a multikicker can go, and asks again as kicks are added", async () => {
    preview.best = [{ index: 0, best: 2 }];
    const c = mount(multi, "g1");
    await settle();
    expect(sheet(c)).toContain(L.optionalCostManaCeiling(2));
    const plus = c.querySelector<HTMLButtonElement>(
      '.dock-sheet button[aria-label="Pay Multikicker {1}{G} one more time"]',
    )!;
    click(plus);
    await settle();
    expect(preview.calls.at(-1)).toEqual({ optionalCosts: [0], optionalBest: true });
  });

  it("asks nothing without a table", async () => {
    const c = mount(roil);
    await settle();
    expect(preview.calls.length).toBe(0);
    expect(sheet(c)).not.toContain(L.optionalCostManaShort);
  });
});
