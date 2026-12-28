// @vitest-environment jsdom
//
// #9286: Z reads a card in a prompt, as it does on the board: on a pick,
// and on the buttons of a scry or look row, which are all such a card has.
// Escape or Z closes the zoom and leaves the prompt and the focus alone.
// A card the player may not see is not read. The cost pickers' half is in
// costSheets.render.test.ts.

import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { get } from "svelte/store";

import DiscardPromptModal from "./components/board/DiscardPromptModal.svelte";
import { hoveredCard } from "./cardTypes";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import type { CardView, GameView, PendingChoiceView } from "./protocol";
import { defaultSettings, settings } from "./settings";
import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { dockDialog, dockTestView, pressKey, sheetPanel } from "./test/dockView";
import { cleanup, render } from "./test/render.svelte";
import { isZoomPinned, unpinZoom } from "./touchInspect";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  settings.set(defaultSettings());
  resetDock();
  resetModals();
});
afterEach(() => {
  unpinZoom();
  cleanup();
});

const card = (id: string, name: string, over: Partial<CardView> = {}): CardView =>
  ({ instance_id: id, name, owner: "me", controller: "me", ...over }) as CardView;
const blade = card("blade", "Doom Blade");
const bolt = card("bolt", "Lightning Bolt");

/** The prompt arrives on a table already drawn, as a snapshot brings it. */
function ask(choice: Partial<PendingChoiceView>) {
  const sent: unknown[] = [];
  const r = render(
    ChoiceDockHarness as never,
    {
      snap: dockTestView(),
      viewerID: "me",
      sendAction: (type: unknown) => sent.push(type),
      lastError: null,
    } as never,
  );
  const show = (options: CardView[]) =>
    r.setProps({
      snap: dockTestView({
        pending_choices: [
          { id: "c1", chooser: "me", from_player: "me", reason: "", options, ...choice },
        ],
      } as unknown as Partial<GameView>),
    } as never);
  show([blade, bolt]);
  return { sent, show };
}

const button = (name: RegExp): HTMLButtonElement =>
  [...sheetPanel()!.querySelectorAll<HTMLButtonElement>("button")].find((b) =>
    name.test(b.getAttribute("aria-label") ?? b.textContent ?? ""),
  )!;
const armed = () => new Promise((r) => setTimeout(r));

describe("Z in a prompt (#9286)", () => {
  it("reads a pick, and Escape or Z closes it with the focus where it was", async () => {
    const { sent } = ask({ kind: "search_library", search_max: 1 } as Partial<PendingChoiceView>);
    const pick = button(/Doom Blade/);
    pick.focus();
    pressKey("z", pick);
    expect(isZoomPinned("blade")).toBe(true);
    expect(get(hoveredCard)?.instance_id).toBe("blade");
    await armed();
    pressKey("Escape", pick);
    expect(isZoomPinned()).toBe(false);
    expect(document.activeElement).toBe(pick);

    pressKey("Z", pick);
    expect(isZoomPinned("blade")).toBe(true);
    pressKey("z", pick);
    expect(isZoomPinned()).toBe(false);
    expect(sent).toEqual([]);
    expect(dockDialog()).not.toBeNull();
  });

  it("reads a scry row from any of its buttons", () => {
    ask({ kind: "scry" });
    const move = button(/put Lightning Bolt on the bottom/);
    move.focus();
    pressKey("z", move);
    expect(isZoomPinned("bolt")).toBe(true);
  });

  it("reads a card at the discard to hand size", () => {
    const view = dockTestView();
    view.seats[0].hand = { kind: "hand", count: 2, cards: [blade, bolt] } as never;
    const props = (snap: GameView) => ({ snap, viewerID: "me", sendAction: () => {} });
    const r = render(
      DockHarness as never,
      { component: DiscardPromptModal, props: props(view) } as never,
    );
    r.setProps({
      props: props({ ...view, discard_pending: { me: 1 } } as unknown as GameView),
    } as never);
    const pick = button(/select Doom Blade/);
    pick.focus();
    pressKey("z", pick);
    expect(isZoomPinned("blade")).toBe(true);
  });

  it("does not read a face-down card, or one the player may not see", () => {
    for (const hidden of [
      card("blade", "", { face_down: true }),
      card("blade", "Doom Blade", { known_by_you: false }),
    ]) {
      const { show } = ask({ kind: "reveal_pick" } as never);
      show([hidden]);
      const pick = sheetPanel()?.querySelector<HTMLElement>(".card-pick");
      expect(pick, "a pick for the hidden card").toBeTruthy();
      pressKey("z", pick!);
      expect(isZoomPinned()).toBe(false);
      cleanup();
      resetDock();
      resetModals();
    }
  });

  it("closes the zoom when its card leaves the prompt", () => {
    const { show } = ask({ kind: "scry" });
    pressKey("z", button(/put Lightning Bolt on the bottom/));
    expect(isZoomPinned("bolt")).toBe(true);
    show([blade]);
    expect(isZoomPinned()).toBe(false);
  });
});
