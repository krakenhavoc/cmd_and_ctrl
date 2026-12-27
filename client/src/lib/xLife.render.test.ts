// @vitest-environment jsdom
//
// xLife.render.test.ts — #8887. An X paid in life (Toxic Deluge, Krumar
// Initiate) opens at the least the player may pay, says the life they have,
// and stops at the ceiling the server sends. It used to open at a count of
// untapped lands and let the player ask for more life than they had.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

const preview = vi.hoisted(() => ({ xBest: undefined as number | undefined }));
vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(async () => ({
    ok: true,
    cost: "{2}{B}",
    plan: [],
    x_best: preview.xBest,
  })),
}));

import XCostModal from "./components/board/XCostModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { defaultSettings, settings } from "./settings";
import { L } from "./labels";
import { payLifeXMax } from "./targeting";
import type { CardView } from "./protocol";
import { render, cleanup, flushSync } from "./test/render.svelte";
import { barPrimary, nameOf, sheetPanel } from "./test/dockView";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  settings.set(defaultSettings());
  resetDock();
  resetModals();
  preview.xBest = undefined;
});
afterEach(cleanup);

const deluge = {
  instance_id: "deluge",
  name: "Toxic Deluge",
  owner: "me",
  controller: "me",
  mana_cost: "{2}{B}",
  additional_cost: { demands_x: true, pay_life_x: true, pay_life_x_max: 7, label: "Pay X life" },
} as CardView;

function mount(props: Record<string, unknown>) {
  render(
    DockHarness as never,
    {
      component: XCostModal,
      props: {
        gameID: "g1",
        card: deluge,
        suggestedMax: 6,
        maxX: 7,
        maxXUnit: "life",
        life: 7,
        onConfirm: () => {},
        onCancel: () => {},
        ...props,
      },
    } as never,
  );
}

const field = () => sheetPanel()!.querySelector('input[aria-label="X value"]') as HTMLInputElement;

function type(value: string): void {
  field().value = value;
  field().dispatchEvent(new Event("input", { bubbles: true }));
  flushSync();
}

async function settle(): Promise<void> {
  for (let i = 0; i < 4; i++) {
    await Promise.resolve();
    flushSync();
  }
}

describe("the X picker for an X paid in life", () => {
  it("opens at 0 and shows the life total", async () => {
    mount({});
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 0");
    expect(sheetPanel()!.textContent).toContain(L.xPickerLife(0, 7, 7));
  });

  it("stops at the server's ceiling", async () => {
    mount({});
    type("12");
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 7");
    expect(sheetPanel()!.textContent).toContain("You'll pay 7 life. You have 7.");
  });

  it("says the ceiling when it is under the life total", () => {
    mount({ life: 20, maxX: 0 });
    expect(sheetPanel()!.textContent).toContain("You have 20. You can pay up to 0 for X.");
  });

  it("is not moved by the mana's largest X, and says the smaller of the two", async () => {
    // Bond of Agony, {X}{B}: X is in the mana as well.
    preview.xBest = 9;
    mount({});
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 0");
    expect(sheetPanel()!.textContent).toContain(L.xPickerManaCeiling(7));
  });

  it("does not call another X life", () => {
    const blight = {
      ...deluge,
      additional_cost: { demands_x: true, blight_x: true, blight_x_max: 4, label: "Blight X" },
    } as CardView;
    mount({ card: blight, maxX: undefined, maxXUnit: undefined, life: 20 });
    expect(sheetPanel()!.textContent).not.toContain("life");
    expect(sheetPanel()!.textContent).toContain("Blight X as an additional cost.");
  });
});

describe("payLifeXMax", () => {
  it("reads the server's ceiling, 0 when it is absent", () => {
    expect(payLifeXMax(deluge)).toBe(7);
    expect(
      payLifeXMax({
        ...deluge,
        additional_cost: { demands_x: true, pay_life_x: true },
      } as CardView),
    ).toBe(0);
    expect(
      payLifeXMax({ ...deluge, additional_cost: { demands_x: true, discard_x: true } } as CardView),
    ).toBeUndefined();
  });
});
