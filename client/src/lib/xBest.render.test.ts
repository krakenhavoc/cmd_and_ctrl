// @vitest-environment jsdom
//
// xBest.render.test.ts — #7578. The X picker asks the auto-tap preview
// once for `x_best`, the largest X the auto-tapper can pay for, and
// opens there instead of at the caller's count of untapped sources
// (which knows nothing of the cost's pips or its {X} slots). A player
// who has typed an X keeps it.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

const preview = vi.hoisted(() => ({
  xBest: undefined as number | undefined,
  calls: [] as { xValue?: number; xBest?: boolean }[],
  hold: null as Promise<void> | null,
}));
vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(
    async (_g: string, _c: string, opts: { xValue?: number; xBest?: boolean }) => {
      preview.calls.push({ xValue: opts.xValue, xBest: opts.xBest });
      if (preview.hold) await preview.hold;
      return {
        ok: true,
        cost: "{X}{G}{U}",
        plan: [],
        x_best: opts.xBest ? preview.xBest : undefined,
      };
    },
  ),
}));

import XCostModal from "./components/board/XCostModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { defaultSettings, settings } from "./settings";
import { L } from "./labels";
import type { CardView } from "./protocol";
import { render, cleanup, flushSync } from "./test/render.svelte";
import { barPrimary, nameOf, sheetPanel } from "./test/dockView";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  settings.set(defaultSettings());
  resetDock();
  resetModals();
  preview.xBest = undefined;
  preview.calls = [];
  preview.hold = null;
});
afterEach(cleanup);

const krasis = {
  instance_id: "krasis-1",
  name: "Hydroid Krasis",
  owner: "me",
  controller: "me",
  mana_cost: "{X}{G}{U}",
} as CardView;

function mount(suggestedMax: number) {
  return render(
    DockHarness as never,
    {
      component: XCostModal,
      props: {
        gameID: "g1",
        card: krasis,
        suggestedMax,
        onConfirm: () => {},
        onCancel: () => {},
      },
    } as never,
  );
}

function field(): HTMLInputElement {
  return sheetPanel()!.querySelector('input[aria-label="X value"]') as HTMLInputElement;
}

async function settle(): Promise<void> {
  for (let i = 0; i < 4; i++) {
    await Promise.resolve();
    flushSync();
  }
}

describe("the X picker's opening number", () => {
  it("moves to the server's largest payable X and says so", async () => {
    // Seven untapped sources: the old guess is 6, but {G}{U} comes off.
    preview.xBest = 5;
    mount(6);
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 6");
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 5");
    expect(sheetPanel()!.textContent).toContain(L.xPickerManaCeiling(5));
  });

  it("asks for x_best once, not on every X change", async () => {
    preview.xBest = 5;
    mount(6);
    await settle();
    const input = field();
    input.value = "3";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    await settle();
    expect(preview.calls.filter((c) => c.xBest).length).toBe(1);
    expect(preview.calls.length).toBeGreaterThan(1);
  });

  it("keeps an X the player typed before the answer came", async () => {
    preview.xBest = 5;
    let release = () => {};
    preview.hold = new Promise<void>((r) => (release = r));
    mount(6);
    const input = field();
    input.value = "2";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    release();
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 2");
    expect(sheetPanel()!.textContent).toContain(L.xPickerManaCeiling(5));
  });

  it("stays at the estimate when no X can be paid", async () => {
    preview.xBest = undefined;
    mount(3);
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast with X = 3");
    expect(sheetPanel()!.textContent).not.toContain("You can pay for X up to");
  });
});
