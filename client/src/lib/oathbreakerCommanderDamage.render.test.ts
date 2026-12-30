// @vitest-environment jsdom
//
// oathbreakerCommanderDamage.render.test.ts — #10219. The Oathbreaker
// format has commanders and no commander damage (the server's
// NoCommanderDamage), so at an Oathbreaker table the card preview draws
// no commander damage meter or line, and the table settings offer no
// commander damage control, topic or summary. A Commander table keeps
// them, at its own threshold, naming players as the board does.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import HoverZoomOverlay from "./components/board/HoverZoomOverlay.svelte";
import TableSettingsPanel from "./components/TableSettingsPanel.svelte";
import { hoveredCard } from "./cardTypes";
import { countsCommanderDamage, formatOf } from "./formats";
import type { CardView, GameView, TableSettingsView } from "./protocol";
import { DEFAULT_TABLE_SETTINGS, settingsSummary, settingsTopics } from "./tableSettings";
import { cleanup, flushSync, render } from "./test/render.svelte";
import { togglePinnedZoom, unpinZoom } from "./touchInspect";

function tableView(settings: Partial<TableSettingsView>, damage = 0): GameView {
  return {
    id: "g",
    state: "active",
    settings: { ...DEFAULT_TABLE_SETTINGS, ...settings },
    seats: [
      { id: "me", name: "alice", display_name: "Alice", seat: 0 },
      {
        id: "bob",
        name: "bob42",
        display_name: "Bob",
        seat: 1,
        commander_damage: damage ? { walker: damage } : undefined,
      },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
  } as unknown as GameView;
}

let realFetch: typeof fetch;

beforeEach(() => {
  hoveredCard.set(null);
  realFetch = globalThis.fetch;
  globalThis.fetch = (() =>
    Promise.resolve({ ok: true, json: () => Promise.resolve({}) })) as unknown as typeof fetch;
});

afterEach(() => {
  cleanup();
  globalThis.fetch = realFetch;
});

function hoverWalker(view: GameView): HTMLElement {
  const { container } = render(HoverZoomOverlay as never, { view } as never);
  hoveredCard.set({
    instance_id: "walker",
    name: "Chandra, Torch of Defiance",
    owner: "me",
    controller: "me",
    known_by_you: true,
    is_commander: true,
    type_line: "Legendary Planeswalker — Chandra",
  } as CardView);
  flushSync();
  return container;
}

describe("the card preview's commander damage (#10219)", () => {
  it("an Oathbreaker has none at an Oathbreaker table", () => {
    const c = hoverWalker(tableView({ format: "oathbreaker" }, 5));
    expect(c.querySelector(".cmdr-dmg")).toBeNull();
    expect(c.textContent).not.toMatch(/commander damage|lethal at/i);
  });

  it("a commander keeps it at a Commander table, at the table's threshold", () => {
    const c = hoverWalker(tableView({ commander_damage: 15 }, 5));
    expect(c.querySelector(".cmdr-dmg")).not.toBeNull();
    expect(c.querySelector(".cmdr-empty")?.textContent).toBe("lethal at 15");
    // Named as the board names them, display name first.
    expect(c.querySelector(".cmdr-name-text")?.textContent).toBe("Bob");
  });
});

describe("the card zoom, read out (#10219)", () => {
  const walker = {
    instance_id: "walker",
    name: "Chandra, Torch of Defiance",
    owner: "me",
    controller: "me",
    known_by_you: true,
    is_commander: true,
    type_line: "Legendary Planeswalker — Chandra",
  } as CardView;
  const said = async (view: GameView): Promise<string> => {
    const { container } = render(HoverZoomOverlay as never, { view } as never);
    togglePinnedZoom(walker);
    for (let i = 0; i < 6; i++) {
      await Promise.resolve();
      flushSync();
    }
    const text = container.querySelector("[data-zoom-announcer]")?.textContent ?? "";
    unpinZoom();
    return text;
  };

  it("says no commander damage at an Oathbreaker table", async () => {
    expect(await said(tableView({ format: "oathbreaker" }, 5))).not.toContain("Commander damage");
  });

  it("says it at a Commander table, by display name", async () => {
    expect(await said(tableView({}, 5))).toContain("Commander damage dealt: 5 to Bob");
  });
});

describe("the table settings at an Oathbreaker table (#10219)", () => {
  const mount = (format?: string) =>
    render(
      TableSettingsPanel as never,
      {
        settings: { ...DEFAULT_TABLE_SETTINGS, format },
        canManage: true,
        gameState: "active",
        onpatch: () => {},
        commanders: true,
      } as never,
    ).container;

  it("offers no commander damage control", () => {
    expect(mount("oathbreaker").querySelector('[data-field="commander_damage"]')).toBeNull();
  });

  it("a Commander table still offers it", () => {
    expect(mount(undefined).querySelector('[data-field="commander_damage"]')).not.toBeNull();
  });

  it("the topics and the summary leave it out", () => {
    expect(countsCommanderDamage("oathbreaker")).toBe(false);
    expect(countsCommanderDamage(undefined)).toBe(true);
    expect(settingsTopics(formatOf("oathbreaker").commanderDamage)).not.toContain(
      "commander damage",
    );
    expect(settingsTopics(formatOf("commander").commanderDamage)).toContain("commander damage");
    const summary = (format?: string) =>
      settingsSummary({ ...DEFAULT_TABLE_SETTINGS, format, commander_damage: 15 });
    expect(summary("oathbreaker")).not.toContain("commander damage");
    expect(summary(undefined)).toContain("15 commander damage");
  });
});
