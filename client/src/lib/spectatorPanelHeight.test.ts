// #1071 — spectator panels were capped at the opponent card ceiling
// (200px) even on a tall display, because Board mounts every
// spectator seat with isSelf=false and no `flipped`, which matches
// .panel.opponent's 200px --card-h-max rather than .panel's 240px.
// The reason for that lower ceiling — an opponent panel shares the
// screen with the viewer's own and shouldn't rival it — doesn't apply
// to a spectator, who has no panel of their own.
//
// A real browser is the only thing that resolves `cqh` (a container
// query length) and clamp() against actual layout, so — same posture
// as boardArtPip.test.ts — this reads the numbers out of the source
// files and does the cascade and the arithmetic by hand rather than
// mounting a DOM vitest/jsdom cannot lay out.
//
// If a regex here stops matching, the CSS moved: update the pattern,
// and keep the assertions.

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

const source = (rel: string) => readFileSync(fileURLToPath(new URL(rel, import.meta.url)), "utf8");
const panelSvelte = source("./components/board/PlayerPanel.svelte");
const boardSvelte = source("./components/board/Board.svelte");

// --- read every `.panel...` rule out of PlayerPanel.svelte's <style> ----
//
// Each rule is keyed by its full class list (["panel"], ["panel",
// "opponent"], ["panel", "opponent", "spectator"], …) so a resolver
// below can replay the cascade for a given element's classes instead
// of hardcoding which rule "wins" — the same kind of tie #1071's
// second comment found by hand when a cross-component :global()
// override turned out to tie with .panel.opponent.flipped on
// specificity.
interface Rule {
  classes: string[];
  props: Record<string, string>;
}

function parsePanelRules(css: string): Rule[] {
  const rules: Rule[] = [];
  const re = /(^|\n)\s*\.panel((?:\.[\w-]+)*)\s*\{([^}]*)\}/g;
  let m: RegExpExecArray | null;
  while ((m = re.exec(css))) {
    const classes = ["panel", ...(m[2].match(/[\w-]+/g) ?? [])];
    const props: Record<string, string> = {};
    for (const pm of m[3].matchAll(/(--[\w-]+):\s*([^;]+);/g)) {
      props[pm[1]] = pm[2].trim();
    }
    rules.push({ classes, props });
  }
  expect(rules.length, "no .panel rules parsed — did the CSS move?").toBeGreaterThan(3);
  return rules;
}

const rules = parsePanelRules(panelSvelte);

// resolve replays the cascade for an element carrying `target`'s
// classes: among every rule whose own classes are all present on the
// element and which declares `prop`, the one with the most classes
// wins; a tie goes to whichever is LAST in source order, matching a
// browser's tie-break for equal-specificity author rules. This is
// deliberately not "the rule that mentions `spectator`" — it is the
// same algorithm a browser runs, so a selector that LOOKS like it
// should win but doesn't (the bug this issue's second comment found)
// fails here too.
function resolve(target: string[], prop: string): string {
  const targetSet = new Set(target);
  let best: Rule | null = null;
  for (const r of rules) {
    if (!(prop in r.props)) continue;
    if (!r.classes.every((c) => targetSet.has(c))) continue;
    if (!best || r.classes.length >= best.classes.length) best = r;
  }
  expect(best, `no rule sets ${prop} for .${target.join(".")}`).not.toBeNull();
  return best!.props[prop];
}

// ceilingPx evaluates a --card-h-max value. #3028 took the fixed px
// ceilings away: your own board's (and a spectator's or an expanded
// panel's) is the panel's own height, `100cqh`, and an opponent's is
// `calc(max(Apx, Bvh) * var(--card-scale-opponent, 1))`, a px floor
// at a 1080px-tall screen that grows with the screen past it.
function ceilingPx(
  value: string,
  containerHeightPx: number,
  viewportHeightPx: number,
  scale = 1,
): number {
  const cqh = /^([\d.]+)cqh$/.exec(value);
  if (cqh) return (Number(cqh[1]) / 100) * containerHeightPx;
  const grow =
    /^calc\(max\(([\d.]+)px,\s*([\d.]+)vh\)\s*\*\s*var\(--card-scale-opponent, 1\)\)$/.exec(value);
  expect(grow, `could not parse --card-h-max ${value}`).not.toBeNull();
  return Math.max(Number(grow![1]), (Number(grow![2]) / 100) * viewportHeightPx) * scale;
}

// clampCardH evaluates .panel*'s `--card-h: clamp(floor, calc((C cqh
// - O) * scale), var(--card-h-max))` for a target class set, a
// container height in px (1cqh = 1% of it), a scale factor and the
// screen's height.
function clampCardH(
  target: string[],
  containerHeightPx: number,
  scale = 1,
  viewportHeightPx = 1080,
): number {
  const formula = resolve(target, "--card-h");
  const m = /^clamp\((-?[\d.]+)px,\s*calc\(\((-?[\d.]+)cqh\s*-\s*(-?[\d.]+)px\)/.exec(formula);
  expect(m, `could not parse --card-h clamp from ${formula}`).not.toBeNull();
  const [, floorStr, coeffStr, offsetStr] = m!;
  const floor = Number(floorStr);
  const coeff = Number(coeffStr);
  const offset = Number(offsetStr);
  const ceiling = ceilingPx(
    resolve(target, "--card-h-max"),
    containerHeightPx,
    viewportHeightPx,
    scale,
  );
  const raw = coeff * (containerHeightPx / 100) * scale - offset * scale;
  return Math.min(ceiling, Math.max(floor, raw));
}

describe("the .panel --card-h-max ceiling", () => {
  it("is only the panel's own height for the self panel (#3028)", () => {
    expect(resolve(["panel"], "--card-h-max")).toBe("100cqh");
  });

  it("is 200px for an ordinary opponent panel on a 1080px screen, and grows past it", () => {
    const max = resolve(["panel", "opponent"], "--card-h-max");
    expect(ceilingPx(max, 500, 1080)).toBeCloseTo(200, 0);
    expect(ceilingPx(max, 500, 1440)).toBeCloseTo(266.4, 1);
  });

  it("matches self's for an across-table (flipped) opponent, whose board is yours turned", () => {
    expect(resolve(["panel", "opponent", "flipped"], "--card-h-max")).toBe("100cqh");
    // The same slope as your own board's, so equal halves of the table
    // draw equal cards.
    expect(resolve(["panel", "opponent", "flipped"], "--card-h")).toContain("52cqh - 40px");
  });

  it("is scaled by the card-size setting, so large is larger even at the ceiling", () => {
    const max = resolve(["panel", "opponent"], "--card-h-max");
    expect(ceilingPx(max, 500, 1080, 1.1)).toBeCloseTo(220, 0);
  });

  it("matches self's for a spectator's opponent panel", () => {
    expect(resolve(["panel", "opponent", "spectator"], "--card-h-max")).toBe("100cqh");
  });

  it("stays raised even if a spectator panel is ever also flipped", () => {
    expect(resolve(["panel", "opponent", "flipped", "spectator"], "--card-h-max")).toBe("100cqh");
  });

  // ADR 0120 as amended 2026-10-18 (#4122, call 9): the expanded
  // overlay's copy of a board no longer takes a table panel's ceiling.
  // Its own rule sizes every group at one card size capped at 240px
  // times the card-size setting, for every seat; the opponent ceiling
  // and scale never reach it.
  it("is replaced by the expanded panel's own 240px cap", () => {
    const at = panelSvelte.indexOf("  .panel.expanded:not(.flipped) {");
    expect(at).toBeGreaterThan(0);
    const block = panelSvelte.slice(at, panelSvelte.indexOf("\n  }", at));
    expect(block).toMatch(/--card-h: clamp\(/);
    expect(block).toContain("calc(240px * var(--card-scale, 1))");
    expect(block).not.toContain("--card-h-max");
    expect(block).not.toContain("--card-scale-opponent");
  });

  it("fits a short panel's back row above the seat's name (#9135)", () => {
    const at = panelSvelte.indexOf(".panel.opponent.spectator:not(.flipped) {");
    expect(at).toBeGreaterThan(0);
    const block = panelSvelte.slice(at, panelSvelte.indexOf("\n    }", at));
    // Two seats at 1280x720: 302px of panel, and 154px of it is not cards.
    const m = /min\(52cqh - 33px, \(100cqh - (\d+)px\) \/ 1\.5\)/.exec(block);
    const small = /--card-h-sm: max\((\d+)px, calc\(var\(--card-h\) \* 0\.5\)\)/.exec(block);
    expect(m && small, "the card-size rules moved").toBeTruthy();
    const panel = 302;
    const card = Math.min(0.52 * panel - 33, (panel - Number(m![1])) / 1.5);
    const land = Math.max(Number(small![1]), card / 2);
    expect(card + land + 154).toBeLessThanOrEqual(panel + 0.5);
  });

  it("leaves the opponent formula's floor and slope untouched", () => {
    // Only the ceiling moves for a spectator, on a panel with the room. #2336 changed the
    // opponent formula itself (90px floor, "52cqh - 33px": the creature
    // card is what the panel has left once the back row and the hand
    // are placed); a spectator's panel still uses it as it is.
    const formula = resolve(["panel", "opponent", "spectator"], "--card-h");
    expect(formula).toBe(resolve(["panel", "opponent"], "--card-h"));
    expect(formula).toContain("clamp(90px,");
    expect(formula).toContain("52cqh - 33px");
  });
});

describe("the spectator card height at representative panel heights", () => {
  // #1071's story, on #2336's slope (52cqh - 33px): the two panels
  // agree until the raw slope value passes the opponent's 200px
  // ceiling (on a 1080px screen), at ~448px of content height, and a
  // spectator's keeps growing after it, with no fixed ceiling (#3028).
  it("is unaffected below the opponent's 200px ceiling (400px content height)", () => {
    const before = clampCardH(["panel", "opponent"], 400);
    const after = clampCardH(["panel", "opponent", "spectator"], 400);
    expect(before).toBeCloseTo(175, 1);
    expect(after).toBeCloseTo(before, 6);
  });

  it("diverges once the raw slope value passes 200px (483px content height)", () => {
    const before = clampCardH(["panel", "opponent"], 483);
    const after = clampCardH(["panel", "opponent", "spectator"], 483);
    expect(before).toBeCloseTo(200, 0); // clamped at the opponent ceiling
    expect(after).toBeCloseTo(218.16, 1); // the raw slope value, under the spectator ceiling
    expect(after).toBeGreaterThan(before);
  });

  it("keeps growing past 240px on a tall display (663px content height, #3028)", () => {
    const before = clampCardH(["panel", "opponent"], 663);
    const after = clampCardH(["panel", "opponent", "spectator"], 663);
    expect(before).toBeCloseTo(200, 0);
    expect(after).toBeCloseTo(311.76, 1); // the raw slope value: no fixed ceiling
  });

  it("the two ramps cross at ~448px content height, not before", () => {
    // 52% * 447 - 33 ≈ 199.4px — just under the opponent ceiling, so
    // before and after still agree one pixel below the crossover.
    const before = clampCardH(["panel", "opponent"], 447);
    const after = clampCardH(["panel", "opponent", "spectator"], 447);
    expect(after).toBeCloseTo(before, 6);
  });
});

describe("the spectator prop reaches PlayerPanel", () => {
  it("PlayerPanel's root element carries the spectator class from the prop", () => {
    expect(panelSvelte).toMatch(/class:spectator\b/);
  });

  // ADR 0120 §3: Board draws a seat's PlayerPanel from one snippet,
  // `seatPanel(seat, pos, expanded)`, so the expanded overlay gets the
  // same props as the table. Its `pos === null` branch is the spectator
  // grid's panel; the other is the seated table's.
  const snippet = boardSvelte.slice(
    boardSvelte.indexOf("{#snippet seatPanel"),
    boardSvelte.indexOf("{/snippet}"),
  );
  const [spectatorBranch, seatedBranch] = snippet.split("{:else}");

  it("Board's spectator grid passes spectator={true} to PlayerPanel", () => {
    expect(spectatorBranch, "no seatPanel snippet found in Board.svelte").toMatch(
      /\{#if pos === null\}/,
    );
    expect(spectatorBranch).toMatch(/spectator=\{true\}/);
    const spectatorBlock = boardSvelte.split("Spectator path")[1];
    expect(spectatorBlock, "no spectator-path section found in Board.svelte").toBeDefined();
    expect(spectatorBlock).toMatch(/seatPanel\(seat, null, false\)/);
  });

  it("Board's seated (non-spectator) PlayerPanel does not pass spectator={true}", () => {
    expect(seatedBranch).toBeDefined();
    expect(seatedBranch).not.toMatch(/spectator=\{true\}/);
    expect(boardSvelte.split("Spectator path")[0]).toMatch(/seatPanel\(seat, pos, false\)/);
  });
});
