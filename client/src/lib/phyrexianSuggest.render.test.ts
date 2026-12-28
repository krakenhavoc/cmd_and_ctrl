// @vitest-environment jsdom
//
// phyrexianSuggest.render.test.ts — #7796. A printed Phyrexian symbol opens
// the stepper with `suggest` set (suggestPhyrexianLife), so it steps up from
// 0 to the smallest count whose mana half the auto-tap preview pays: a
// Dismember on a board that can pay only its {1} opens on two symbols
// bought with life, not on a red 0. When 0 pays it stays at 0, and without
// `suggest` it opens at 0 whatever the mana says.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

const preview = vi.hoisted(() => ({ need: 0, owed: 0, calls: [] as number[] }));
vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(async (_g: string, _c: string, opts: { phyrexianLife?: number }) => {
    const n = opts.phyrexianLife ?? 0;
    preview.calls.push(n);
    return n >= preview.need
      ? { ok: true, cost: "{1}{B/P}{B/P}", plan: [], life_owed: preview.owed }
      : { ok: false, cost: "{1}{B/P}{B/P}", plan: [], missing: ["{B}"], life_owed: preview.owed };
  }),
}));

import PhyrexianCostModal from "./components/board/PhyrexianCostModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { defaultSettings, settings } from "./settings";
import type { CardView } from "./protocol";
import { render, cleanup, flushSync } from "./test/render.svelte";
import { barPrimary, nameOf } from "./test/dockView";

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
  preview.need = 0;
  preview.owed = 0;
  preview.calls = [];
});
afterEach(cleanup);

const dismember = {
  instance_id: "dm-1",
  name: "Dismember",
  owner: "me",
  controller: "me",
  mana_cost: "{1}{B/P}{B/P}",
} as CardView;

function mount(suggest: boolean) {
  return render(
    DockHarness as never,
    {
      component: PhyrexianCostModal,
      props: {
        gameID: "g1",
        card: dismember,
        symbols: 2,
        suggest,
        life: 20,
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

describe("the Phyrexian stepper's opening count", () => {
  it("steps up to the smallest count the mana half pays", async () => {
    preview.need = 2;
    mount(true);
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast for 4 life");
    expect(preview.calls).toEqual([0, 1, 2]);
  });

  it("stays at 0 when the mana pays the whole cost", async () => {
    preview.need = 0;
    mount(true);
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast");
    expect(preview.calls).toEqual([0]);
  });

  it("opens at 0 without suggest, as with strict payment off", async () => {
    preview.need = 2;
    mount(false);
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast");
  });

  // #9403, CR 119.4: with 17 of the 20 life owed to the rest of the cost,
  // only one symbol can be bought, however short the mana is.
  it("stops at the life the rest of the cost leaves", async () => {
    preview.need = 2;
    preview.owed = 17;
    const { container } = mount(true);
    await settle();
    expect(preview.calls).toEqual([0, 1]);
    // #9660: the hint gives the reason, and the button counts all of it.
    expect(nameOf(barPrimary()!)).toBe("Cast for 19 life");
    expect(container.textContent?.replace(/\s+/g, " ")).toContain(
      "You have 20 life and the rest of the cost takes 17, so you can buy at most 1.",
    );
  });

  // #9660: with nothing left to buy symbols with, the cast still costs life.
  it("names the life the rest of the cost takes when no symbol is bought", async () => {
    preview.owed = 19;
    const { container } = mount(true);
    await settle();
    expect(nameOf(barPrimary()!)).toBe("Cast for 19 life");
    expect(container.textContent).toContain("so you can buy at most 0.");
  });

  it("says nothing of other life when the rest of the cost takes none", async () => {
    const { container } = mount(false);
    await settle();
    expect(container.textContent).not.toContain("the rest of the cost takes");
  });
});
