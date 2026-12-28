// @vitest-environment jsdom
//
// tapCostShape.render.test.ts — #9407. The convoke picker greys out a
// creature that would pay for nothing beside the ones already chosen, by
// what the server's preview says the taps may pay. Until it answers, the
// snapshot's cap alone holds.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

import type { CastTapShape } from "./api";

const preview = vi.hoisted(() => ({ taps: undefined as unknown }));
vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(async () => ({ ok: false, cost: "{2}{R}{R}", taps: preview.taps })),
}));

import TapCostModal from "./components/board/TapCostModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { defaultSettings, settings } from "./settings";
import type { CardView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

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
});
afterEach(cleanup);

const bear = (id: string, name: string, color: string) =>
  ({ instance_id: id, name, owner: "me", controller: "me", colors: [color] }) as CardView;

function mount(taps: CastTapShape | undefined) {
  preview.taps = taps;
  return render(
    DockHarness as never,
    {
      component: TapCostModal,
      props: {
        gameID: "g1",
        card: { instance_id: "stoke", name: "Stoke the Flames", owner: "me", controller: "me" },
        cost: { key: "convoke", label: "Convoke", color_clause: true, max: 4 },
        options: [
          bear("w1", "White One", "W"),
          bear("w2", "White Two", "W"),
          bear("w3", "White Three", "W"),
          bear("r1", "Red One", "R"),
        ],
        limit: 4,
        onConfirm: () => {},
        onCancel: () => {},
      },
    } as never,
  );
}

async function settle(): Promise<void> {
  for (let i = 0; i < 8; i++) {
    await Promise.resolve();
    flushSync();
  }
}

function option(name: string): HTMLButtonElement {
  const all = [...document.querySelectorAll<HTMLButtonElement>("button.prompt-opt")];
  return all.find((b) => b.textContent?.includes(name))!;
}

describe("the convoke picker", () => {
  it("greys out a creature with nothing left to pay", async () => {
    mount({ max: 4, generic: 2, symbols: [["R"], ["R"]] });
    await settle();
    click(option("White One"));
    click(option("White Two"));
    await settle();
    expect(option("White Three").disabled).toBe(true);
    expect(option("Red One").disabled).toBe(false);
  });

  it("holds the snapshot's cap when the preview says nothing", async () => {
    mount(undefined);
    await settle();
    click(option("White One"));
    click(option("White Two"));
    await settle();
    expect(option("White Three").disabled).toBe(false);
  });
});
