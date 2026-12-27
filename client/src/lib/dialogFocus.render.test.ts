// @vitest-environment jsdom
//
// #8780: a dialog that says aria-modal takes the keyboard, keeps it, and
// gives it back. jsdom does not move focus on Tab, so what is pinned here
// is the two edges, where the action moves it itself.
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { tick } from "svelte";
import { get } from "svelte/store";

import TokenGroupModal from "./components/board/TokenGroupModal.svelte";
import ZoneBrowserModal from "./components/board/ZoneBrowserModal.svelte";
import Settings from "./components/Settings.svelte";
import ShortcutsOverlay from "./components/ShortcutsOverlay.svelte";
import { dialogFocus, tabStops } from "./dialogFocus";
import { _resetForTests as resetModals } from "./modalLayers";
import { route } from "./router";
import { closeSettings, defaultSettings, openSettings, settings } from "./settings";
import { closeShortcutsHelp, openShortcutsHelp } from "./shortcutRuntime";
import { cleanup, flushSync, render } from "./test/render.svelte";

let opener: HTMLButtonElement;

beforeEach(() => {
  settings.set(defaultSettings());
  resetModals();
  location.hash = "#/lobby";
  window.dispatchEvent(new HashChangeEvent("hashchange"));
  document.body.innerHTML = '<button id="opener">open</button><button id="behind">behind</button>';
  opener = document.querySelector("#opener")!;
  opener.focus();
});
afterEach(() => {
  closeSettings();
  closeShortcutsHelp();
  cleanup();
  document.body.innerHTML = "";
});

function tab(shiftKey = false): KeyboardEvent {
  const e = new KeyboardEvent("keydown", { key: "Tab", shiftKey, bubbles: true, cancelable: true });
  (document.activeElement ?? document.body).dispatchEvent(e);
  return e;
}

function box(html: string): HTMLElement {
  const el = document.createElement("div");
  el.innerHTML = html;
  document.body.append(el);
  return el;
}

describe("dialogFocus", () => {
  it("wraps at both ends and pulls focus back in from the page", async () => {
    const el = box('<button id="a">a</button><input id="b" /><button id="c">c</button>');
    const { destroy } = dialogFocus(el);
    await tick();
    expect(document.activeElement?.id).toBe("a");
    expect(tab(true).defaultPrevented).toBe(true);
    expect(document.activeElement?.id).toBe("c");
    tab();
    expect(document.activeElement?.id).toBe("a");
    // Between two stops the browser does the moving.
    expect(tab().defaultPrevented).toBe(false);
    document.querySelector<HTMLElement>("#behind")!.focus();
    tab();
    expect(document.activeElement?.id).toBe("a");
    destroy();
    expect(document.activeElement).toBe(opener);
    expect(tab().defaultPrevented).toBe(false);
  });

  it("counts only what Tab stops at", () => {
    const el = box(
      '<button disabled>x</button><button tabindex="-1">x</button><input type="hidden" />' +
        '<input type="radio" name="r" id="r1" /><input type="radio" name="r" id="r2" checked />' +
        '<details><summary id="s">s</summary><button>x</button></details>' +
        "<fieldset disabled><button>x</button></fieldset>",
    );
    expect(tabStops(el).map((e) => e.id)).toEqual(["r2", "s"]);
  });

  it("leaves Tab to the newest dialog and hands back in order", async () => {
    const under = box('<button id="u">u</button>');
    const first = dialogFocus(under);
    await tick();
    const over = box('<button id="o">o</button>');
    const second = dialogFocus(over);
    await tick();
    tab();
    expect(document.activeElement?.id).toBe("o");
    second.destroy();
    expect(document.activeElement?.id).toBe("u");
    first.destroy();
    expect(document.activeElement).toBe(opener);
  });

  it("goes back past a dialog that closed as this one opened", async () => {
    const under = box('<button id="u">u</button>');
    const first = dialogFocus(under);
    await tick();
    const second = dialogFocus(box('<button id="o">o</button>'));
    await tick();
    under.remove();
    first.destroy();
    second.destroy();
    expect(document.activeElement).toBe(opener);
  });

  it("leaves a clicked button alone at the table, so Space still passes", async () => {
    location.hash = "#/games/g1";
    window.dispatchEvent(new HashChangeEvent("hashchange"));
    expect(get(route).name).toBe("game");
    const matches = opener.matches.bind(opener);
    opener.matches = (s: string) => (s === ":focus-visible" ? false : matches(s));
    const { destroy } = dialogFocus(box('<button id="a">a</button>'));
    await tick();
    destroy();
    expect(document.activeElement).not.toBe(opener);
  });
});

describe("the dialogs around a game", () => {
  it("Settings takes focus on its open tab and gives it back", async () => {
    render(Settings as never, {} as never);
    opener.focus();
    openSettings("display");
    flushSync();
    await tick();
    expect(document.activeElement?.textContent?.trim()).toBe("Display");
    closeSettings();
    flushSync();
    expect(document.activeElement).toBe(opener);
  });

  it("Keyboard shortcuts takes focus and gives it back", async () => {
    render(ShortcutsOverlay as never, {} as never);
    opener.focus();
    openShortcutsHelp();
    flushSync();
    await tick();
    expect(document.activeElement?.getAttribute("aria-label")).toBe("close keyboard shortcuts");
    closeShortcutsHelp();
    flushSync();
    expect(document.activeElement).toBe(opener);
  });

  const card = (id: string) => ({
    instance_id: id,
    name: "Lightning Bolt",
    owner: "me",
    controller: "me",
    type_line: "Instant",
    known_by_you: true,
  });
  const zone = (kind: string, cards: object[] = []) => ({ kind, count: cards.length, cards });
  const seat = {
    id: "me",
    name: "Me",
    seat: 0,
    life: 40,
    library: zone("library"),
    hand: zone("hand"),
    graveyard: zone("graveyard", [card("bolt")]),
    command: zone("command"),
  };
  const view = {
    seats: [seat],
    battlefield: zone("battlefield"),
    exile: zone("exile"),
    stack: zone("stack"),
  };

  it("a graveyard takes focus, keeps Tab in, and gives it back to the pile", async () => {
    const { destroy } = render(
      ZoneBrowserModal as never,
      {
        view,
        viewerID: "me",
        zoneKind: "graveyard",
        ownerSeat: { id: "me", name: "Me" },
        sendAction: () => {},
        onClose: () => {},
      } as never,
    );
    await tick();
    const dialog = document.querySelector<HTMLElement>('[role="dialog"]')!;
    expect(document.activeElement?.getAttribute("aria-label")).toBe("close");
    tabStops(dialog).at(-1)!.focus();
    tab();
    expect(document.activeElement?.getAttribute("aria-label")).toBe("close");
    destroy();
    expect(document.activeElement).toBe(opener);
  });

  it("the list of a pile's copies takes focus and gives it back", async () => {
    const members = [card("a"), card("b")];
    const { destroy } = render(
      TokenGroupModal as never,
      {
        groupKey: "g",
        members,
        attachmentsByHost: {},
        view,
        viewerID: "me",
        combatMode: null,
        canTap: true,
        onUse: () => {},
        onTarget: () => true,
        onTapToggle: () => {},
        onClose: () => {},
      } as never,
    );
    await tick();
    expect(document.querySelector('[role="dialog"]')?.contains(document.activeElement)).toBe(true);
    destroy();
    expect(document.activeElement).toBe(opener);
  });
});
