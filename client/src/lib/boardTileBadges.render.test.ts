// @vitest-environment jsdom
//
// A battlefield art tile's bottom edge holds the keyword and ability chips
// on the left and the power/toughness badge on the right. The AUTO badge is
// not drawn there (it covered the chips), and the chip row is told how wide
// the corner badge is so it wraps before it. A full card keeps AUTO.
//
// The reduced-motion rules are checked in the stylesheet's text: jsdom runs
// no transitions, and any duration above 0 makes fitRow measure old widths.

import { readFileSync } from "node:fs";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));

import BattlefieldRow from "./components/board/BattlefieldRow.svelte";
import { defaultSettings, updateSettings } from "./settings";
import type { CardView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";

const dragon = (extra: Partial<CardView> = {}): CardView => ({
  instance_id: "dragon",
  name: "Goldspan Dragon",
  owner: "me",
  controller: "me",
  type_line: "Creature — Dragon",
  power: 4,
  toughness: 4,
  scryfall_id: "11111111-1111-1111-1111-111111111111",
  known_by_you: true,
  auto: true,
  abilities: ["flying", "haste"],
  ...extra,
});

function row(card: CardView, art: boolean): HTMLElement {
  updateSettings("display", "battlefieldArt", art);
  flushSync();
  return render(
    BattlefieldRow as never,
    {
      label: "creatures",
      cards: [card],
      viewerID: "me",
      attachmentsByHost: {},
      onCardClick: () => {},
    } as never,
  ).container;
}

beforeEach(() => localStorage.clear());
afterEach(() => {
  updateSettings("display", "battlefieldArt", defaultSettings().display.battlefieldArt);
  cleanup();
});

describe("battlefield tile badges", () => {
  it("leaves AUTO off an art tile and keeps it on a full card", () => {
    expect(row(dragon(), true).querySelector(".badge.auto")).toBeNull();
    cleanup();
    expect(row(dragon(), false).querySelector(".badge.auto")).not.toBeNull();
  });

  it("leaves room on the chips' last line for the power/toughness badge, by its length", () => {
    const chips = (c: HTMLElement) => c.querySelector<HTMLElement>(".keyword-row")!;
    expect(chips(row(dragon(), true)).style.getPropertyValue("--corner-chars")).toBe("3");
    cleanup();
    const big = row(dragon({ power: 12, toughness: 12 }), true);
    expect(chips(big).style.getPropertyValue("--corner-chars")).toBe("5");
    cleanup();
    const rock = row(dragon({ type_line: "Artifact", power: 0, toughness: 0 }), true);
    expect(chips(rock).classList.contains("beside-corner")).toBe(false);
  });
});

describe("reduced motion", () => {
  it("turns transitions off rather than making them very short", () => {
    const css = readFileSync("src/app.css", "utf8");
    const durations = [...css.matchAll(/transition-duration:\s*([^;]+);/g)].map((m) => m[1]);
    expect(durations).toEqual(["0s !important", "0s !important"]);
  });
});
