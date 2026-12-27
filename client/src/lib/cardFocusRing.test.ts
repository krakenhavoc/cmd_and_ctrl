// #8913: a focused card shows its focus ring in every state. The ring is
// an outline, and so are the ready ring and the `outline: none` that takes
// the ready ring off a target, a pick, an attacker or a blocker, so a
// state rule that is stronger than `.card:focus-visible` hid the focus.
// jsdom draws nothing, so this reads the rules out of Card.svelte.

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

const source = readFileSync(
  fileURLToPath(new URL("./components/board/Card.svelte", import.meta.url)),
  "utf8",
);
const css = source.slice(source.indexOf("<style>")).replace(/\/\*[\s\S]*?\*\//g, "");

interface Rule {
  selector: string;
  body: string;
  at: number;
}
const rules: Rule[] = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({
  selector: m[1].replace(/\s+/g, " ").replace("<style>", "").trim(),
  body: m[2],
  at: m.index,
}));
const ring = rules.find((r) => r.selector === ".card:focus-visible")!;

// Rules on the card itself that set the outline's style or remove it.
const outlines = rules.filter(
  (r) =>
    /(?:^|[\s;])outline(?:-style|-color)?:/.test(r.body) &&
    r !== ring &&
    /^\.card(?![-\w])[^ ]*$/.test(r.selector.replace(/\([^)]*\)/g, "")),
);

describe("the focus ring on a board card", () => {
  it("is an outline in the focus colour, clear of the ring a state draws", () => {
    expect(ring.body).toMatch(/outline: 2px solid var\(--accent-strong\)/);
    expect(ring.body).toMatch(/outline-offset: 4px/);
  });

  it("is beaten by no state's outline", () => {
    expect(outlines.length).toBeGreaterThanOrEqual(5);
    for (const r of outlines) {
      // Two classes tie with .card:focus-visible, and the later one wins.
      const classes = (r.selector.replace(/:(is|not)\([^)]*\)/g, ".x").match(/\./g) ?? []).length;
      const loses = classes <= 2 && r.at < ring.at;
      expect(loses || r.selector.includes(":focus-visible"), r.selector).toBe(true);
    }
  });
});
