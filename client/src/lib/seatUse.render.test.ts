// @vitest-environment jsdom
//
// #9317: what counts as using a page, and what the dock of a page that
// leaves the passing to another one says.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { flushSync } from "svelte";

import ActionDock from "./components/board/ActionDock.svelte";
import type { GameView, PlayerView, TurnView } from "./protocol";
import { onUse, PASSES_ELSEWHERE_TEXT } from "./seatUse";
import { defaultSettings, settings } from "./settings";
import { _resetForTests as resetStackHold, setStackHoldStatus } from "./stackHold";
import { cleanup, render } from "./test/render.svelte";

beforeEach(() => {
  settings.set(defaultSettings());
  resetStackHold();
});
afterEach(() => {
  cleanup();
  resetStackHold();
});

describe("onUse", () => {
  it("hears a press or a key even when the page stops it, until undone", () => {
    const used = vi.fn();
    const stop = onUse(window, used);
    const button = document.body.appendChild(document.createElement("button"));
    for (const t of ["pointerdown", "keydown"])
      button.addEventListener(t, (e) => e.stopPropagation());
    button.dispatchEvent(new Event("pointerdown", { bubbles: true }));
    button.dispatchEvent(new Event("keydown", { bubbles: true }));
    expect(used).toHaveBeenCalledTimes(2);
    // A script's click is not a person's.
    button.click();
    window.dispatchEvent(new Event("pointermove"));
    expect(used).toHaveBeenCalledTimes(2);
    stop();
    button.dispatchEvent(new Event("pointerdown", { bubbles: true }));
    expect(used).toHaveBeenCalledTimes(2);
    button.remove();
  });
});

describe("the dock's line", () => {
  const turn: TurnView = {
    seq: 5,
    number: 3,
    active_seat: 1,
    priority_holder: 0,
    phase: "precombat_main",
    step: "precombat_main",
  };
  const seats = [
    { id: "a", name: "Alice", seat: 0 },
    { id: "b", name: "Bob", seat: 1 },
  ] as unknown as PlayerView[];
  const status = (passesElsewhere: boolean): string => {
    const { container } = render(
      ActionDock as never,
      {
        view: { turn, seats, mulligans_open: false } as unknown as GameView,
        viewerHasPriority: true,
        viewerIsActive: false,
        autopassEnabled: false,
        passesElsewhere,
        onPassPriority: () => {},
        onPassTurn: () => {},
        onToggleAutopass: () => {},
      } as never,
    );
    flushSync();
    return container.querySelector(".dock-status")?.textContent?.trim() ?? "";
  };

  it("says auto-pass runs elsewhere only when it does", () => {
    expect(status(true)).toBe(PASSES_ELSEWHERE_TEXT);
    cleanup();
    expect(status(false)).toMatch(/^passing moves to/);
    cleanup();
    setStackHoldStatus({ passesAt: Date.now() + 1500 });
    expect(status(false)).toMatch(/auto-pass in/);
  });
});
