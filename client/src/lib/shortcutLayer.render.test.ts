// @vitest-environment jsdom
//
// shortcutLayer.render.test.ts: the one global key listener, against the DOM
// it listens to. Which key does what is shortcuts.test.ts.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import ShortcutLayer from "./components/ShortcutLayer.svelte";
import type { PlayerView } from "./protocol";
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
  // #9285: the pick closes the prompt, so by the time the key reaches the
  // window the player is no longer a button and the focus is on the page.
  it("does not pass on the Space that picked a player", () => {
    render(ShortcutLayer as never, {} as never);
    let picks = 0;
    const r = render(
      PlayerIdentity as never,
      {
        seat: { id: "dev", name: "Dev", seat: 1, life: 40, mana_pool: [] } as unknown as PlayerView,
        attackTargetable: true,
        onDeclareAttack: () => {
          picks++;
          (document.activeElement as HTMLElement).blur();
        },
      } as never,
    );
    const avatar = r.container.querySelector<HTMLElement>('[aria-label="attack Dev"]')!;
    avatar.focus();
    press(avatar);
    expect([picks, passes]).toEqual([1, 0]);
    press(document.body);
    expect(passes).toBe(1);
  });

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
