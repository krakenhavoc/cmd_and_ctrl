// @vitest-environment jsdom
//
// shortcutLayer.render.test.ts: the one global key listener, against the DOM
// it listens to. Which key does what is shortcuts.test.ts.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import ShortcutLayer from "./components/ShortcutLayer.svelte";
import { defaultSettings, settings } from "./settings";
import {
  _resetForTests as resetShortcuts,
  registerShortcutHandlers,
  setShortcutContext,
} from "./shortcutRuntime";
import { idleContext, type ShortcutContext } from "./shortcuts";
import { cleanup, flushSync, render } from "./test/render.svelte";

let passes = 0;
const table = (over: Partial<ShortcutContext> = {}) =>
  setShortcutContext({ ...idleContext(), atTable: true, passLegal: true, ...over });
const press = (at: EventTarget) => {
  at.dispatchEvent(new KeyboardEvent("keydown", { key: " ", bubbles: true, cancelable: true }));
  flushSync();
};

beforeEach(() => {
  settings.set(defaultSettings());
  resetShortcuts();
  passes = 0;
  registerShortcutHandlers({ passPriority: () => passes++ });
  table();
});
afterEach(cleanup);

describe("ShortcutLayer", () => {
  it("says why a key did nothing in a region that was already there (#9266)", () => {
    const { container } = render(ShortcutLayer as never, {} as never);
    const region = container.querySelector('[role="status"]')!;
    expect(region.textContent).toBe("");
    table({ openChoice: "Finish or cancel the open choice first" });
    press(document.body);
    expect(passes).toBe(0);
    expect(region.textContent).toBe("Finish or cancel the open choice first");
  });
});
