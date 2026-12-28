// @vitest-environment jsdom
//
// #9285: a − or + that its own press switches off lost the keyboard focus
// to the page, where the next Enter is the sheet's confirm. The focus goes
// to the other button of its row.

import { tick } from "svelte";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import AttackLifeStepper from "./components/board/AttackLifeStepper.svelte";
import DamageStepper from "./components/board/DamageStepper.svelte";
import DivideDamageModal from "./components/board/DivideDamageModal.svelte";
import { _resetForTests as resetDock } from "./dock";
import { L } from "./labels";
import { _resetForTests as resetModals } from "./modalLayers";
import type { GameView } from "./protocol";
import { defaultSettings, settings } from "./settings";
import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { dockTestView } from "./test/dockView";
import { cleanup, click, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  const d = defaultSettings();
  settings.set({ ...d, gameplay: { ...d.gameplay, autoAssignCombatDamage: false } });
  resetDock();
  resetModals();
});
afterEach(cleanup);

/** Enter on the named button, as a keyboard player presses it. */
async function press(name: string, root: ParentNode = document): Promise<HTMLButtonElement> {
  const b = root.querySelector<HTMLButtonElement>(`button[aria-label="${name}"]`)!;
  b.focus();
  click(b);
  await tick();
  await tick();
  return b;
}
const focusedName = () => document.activeElement?.getAttribute("aria-label");

describe("a − or + that switches off (#9285)", () => {
  it("divided damage", async () => {
    render(
      DockHarness as never,
      {
        component: DivideDamageModal,
        props: {
          sourceName: "Fury",
          targets: [
            { id: "a", name: "Ox" },
            { id: "b", name: "Elk" },
          ],
          total: 4,
          onConfirm: () => {},
          onCancel: () => {},
        },
      } as never,
    );
    expect((await press("one less to Elk")).disabled).toBe(true);
    expect(focusedName()).toBe("one more to Elk");
    expect((await press("one more to Ox")).disabled).toBe(true);
    expect(focusedName()).toBe("one less to Ox");
  });

  it("life for Phyrexian mana", async () => {
    let r: ReturnType<typeof render>;
    // eslint-disable-next-line prefer-const -- the callback needs it first
    r = render(
      AttackLifeStepper as never,
      {
        symbols: 1,
        value: 0,
        life: 40,
        onChange: (n: number) => r.setProps({ value: n } as never),
      } as never,
    );
    expect((await press("one more symbol")).disabled).toBe(true);
    expect(focusedName()).toBe("one fewer symbol");
  });

  it("combat damage, in the sheet and on the card", async () => {
    const view = dockTestView({
      pending_choices: [
        {
          id: "c1",
          kind: "damage_assignment",
          chooser: "me",
          from_player: "me",
          count: 2,
          damage_assignment: {
            attacker_card_id: "ox",
            blocker_card_ids: ["elk", "bear"],
            attacker_power: 2,
            allow_trample: false,
            lethal: [1, 1],
            covers_lethal: true,
            suggested: {
              assignments: [
                { blocker_id: "elk", amount: 1 },
                { blocker_id: "bear", amount: 1 },
              ],
            },
          },
        },
      ],
    } as unknown as Partial<GameView>);
    render(ChoiceDockHarness as never, { snap: view, viewerID: "me", sendAction: () => {} });
    const sheet = document.querySelector<HTMLElement>(".dock-sheet")!;
    const minus = [...sheet.querySelectorAll<HTMLButtonElement>("button")].find((b) =>
      /^(−|-)$/.test(b.textContent?.trim() ?? ""),
    )!;
    const plus = [...minus.parentElement!.querySelectorAll<HTMLButtonElement>("button")].at(-1)!;
    minus.focus();
    click(minus);
    await tick();
    await tick();
    expect(minus.disabled).toBe(true);
    expect(document.activeElement).toBe(plus);
    click(plus);
    await tick();
    await tick();
    expect(plus.disabled).toBe(true);
    expect(document.activeElement).toBe(minus);

    const onCard = render(DamageStepper as never, { cardID: "elk", name: "Elk" }).container;
    expect((await press(L.removeDamage("Elk"), onCard)).disabled).toBe(true);
    expect(focusedName()).toBe(L.addDamage("Elk"));
  });
});
