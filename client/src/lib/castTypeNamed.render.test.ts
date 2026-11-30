// @vitest-environment jsdom
//
// #5458 — the creature type a spell with no target names as it is cast
// (Caller of the Hunt's "As an additional cost to cast this spell, choose a
// creature type"). The same BeholdTypeModal as Selective Snare's, with
// purpose "named": the hint says no word about targets, each row counts the
// creatures of that type on the battlefield, and the dock's primary sends
// the chosen type.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import BeholdTypeModal from "./components/board/BeholdTypeModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import type { BeholdTypeOption, CardView } from "./protocol";
import { cleanup, click, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  resetDock();
  resetModals();
});
afterEach(cleanup);

const caller = {
  instance_id: "caller",
  name: "Caller of the Hunt",
  type_line: "Creature — Human",
  owner: "me",
  controller: "me",
} as CardView;

const types: BeholdTypeOption[] = [
  { type: "Elf", cards: ["e1", "e2", "e3"] },
  { type: "Human", cards: [] },
];

describe("a cast-time creature type with no target", () => {
  it("counts each type on the battlefield and sends the chosen one", () => {
    const chosen: string[] = [];
    render(
      DockHarness as never,
      {
        component: BeholdTypeModal,
        props: {
          card: caller,
          types,
          count: 0,
          purpose: "named",
          onConfirm: (t: string) => chosen.push(t),
          onCancel: () => {},
        },
      } as never,
    );
    const text = document.body.textContent ?? "";
    expect(text).toContain("Choose a creature type as you cast this spell.");
    expect(text).not.toContain("targets");
    expect(text).toContain("3 on the battlefield");
    expect(text).toContain("0 on the battlefield");
    // The type with the most creatures starts selected.
    const primary = Array.from(document.querySelectorAll("button")).find((b) =>
      (b.textContent ?? "").trim().startsWith("Choose Elf"),
    );
    expect(primary, "the dock's primary names the suggested type").toBeDefined();
    click(primary!);
    expect(chosen).toEqual(["Elf"]);
  });
});
