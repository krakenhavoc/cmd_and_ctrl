// Small words on the table keep 4.5:1 in every skin a player can pick
// (WCAG AA, DESIGN.md §2 and §8). The colours are read out of app.css and
// each component's own rule, so a new skin or a faded word fails here.
// If a rule can't be found, the CSS moved: update the selector.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { COUNTER_STYLES, counterStyle, pipInk } from "./counterTypes";
import { PICKER_SKINS } from "./skins";

type RGB = [number, number, number];
const read = (rel: string) =>
  readFileSync(resolve(__dirname, rel), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
const appCss = read("../app.css");

/** The declarations of the rule whose selector is exactly `selector`. */
function rule(css: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const m = new RegExp(`(?:^|[};>])\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(css);
  if (!m) throw new Error(`no rule for ${selector}`);
  return m[1];
}
function decl(body: string, name: string): string | undefined {
  return new RegExp(`(?:^|;)\\s*${name}:\\s*([^;]+)`).exec(body)?.[1].trim();
}
function token(skin: string, name: string): string {
  const own = skin === "warroom" ? "" : rule(appCss, `:root[data-theme="${skin}"]`);
  const value = decl(own, name) ?? decl(rule(appCss, ":root"), name);
  if (!value) throw new Error(`no ${name}`);
  return value;
}
/** A hex, rgb(a) or var() colour painted over `under`. */
function paint(value: string, skin: string, under: RGB, opacity = 1): RGB {
  const v = /^var\((--[\w-]+)\)$/.exec(value);
  if (v) return paint(token(skin, v[1]), skin, under, opacity);
  let rgb: number[];
  let alpha = opacity;
  if (value.startsWith("#")) {
    const full = value.length === 4 ? value.replace(/[0-9a-f]/gi, "$&$&") : value;
    rgb = [1, 3, 5].map((i) => parseInt(full.slice(i, i + 2), 16));
  } else {
    const n = /^rgba?\(([^)]+)\)$/.exec(value)?.[1].split(",").map(Number);
    if (!n) throw new Error(`can't read colour ${value}`);
    rgb = n.slice(0, 3);
    alpha *= n[3] ?? 1;
  }
  return rgb.map((c, i) => c * alpha + under[i] * (1 - alpha)) as RGB;
}
function luminance(c: RGB): number {
  const [r, g, b] = c.map((n) => {
    const s = n / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
function ratio(a: RGB, b: RGB): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}
const skins = PICKER_SKINS.map((s) => s.id as string);

/** The skins where `selector`'s words fall under 4.5:1 on `ground`. */
function faint(
  css: string,
  selector: string,
  ground: (skin: string) => RGB,
  colour = decl(rule(css, selector), "color"),
): string[] {
  const opacity = Number(decl(rule(css, selector), "opacity") ?? 1);
  return skins
    .map((s) => ({ s, r: ratio(paint(colour!, s, ground(s), opacity), ground(s)) }))
    .filter(({ r }) => r < 4.5)
    .map(({ s, r }) => `${s} ${r.toFixed(2)}`);
}

describe("counter pips", () => {
  const pips = read("./components/board/CounterPips.svelte");
  const names = [...Object.keys(COUNTER_STYLES), "+2/+2", "-2/-1", "something else"];

  it("are lettered in the ink picked for their colour", () => {
    expect(pips).toContain("style:color={pipInk(style.color)}");
    expect(decl(rule(pips, ".pip"), "color")).toBeUndefined();
  });

  it.each(names)("%s: its letters and its count both read", (name) => {
    const { color } = counterStyle(name);
    const pip = paint(color, "warroom", [0, 0, 0]);
    const letters = Number(decl(rule(pips, ".pip-abbr"), "opacity") ?? 1);
    expect(ratio(paint(pipInk(color), "warroom", pip, letters), pip)).toBeGreaterThanOrEqual(4.5);
    const count = rule(pips, ".pip-count");
    const ground = paint(decl(count, "background")!, "warroom", pip);
    const ink = paint(decl(count, "color")!, "warroom", ground);
    expect(ratio(ink, ground)).toBeGreaterThanOrEqual(4.5);
  });
});

describe("the dock's orange button", () => {
  const dock = read("./components/board/ActionDock.svelte");
  const accent = (s: string) => paint("var(--accent)", s, [0, 0, 0]);

  it.each([".cap", ".dock-btn.request-primary .note"])("%s reads on the accent", (selector) => {
    expect(faint(dock, selector, accent, "var(--accent-fg)")).toEqual([]);
  });
});

describe("small accent tags on the table", () => {
  // A seat's 13% wash over the page ground, the lightest seat colour.
  const table = (s: string) =>
    paint("rgba(255, 180, 95, 0.13)", s, paint("var(--bg)", s, [0, 0, 0]));

  it("the COMMANDER tag beside the hand", () => {
    expect(faint(read("./components/board/ExileStrip.svelte"), ".strip-tag", table)).toEqual([]);
  });

  it("the host tag", () => {
    const css = read("./components/board/PlayerIdentity.svelte");
    const own = decl(rule(css, ".tag.host"), "background")!;
    expect(faint(css, ".tag.host", (s) => paint(own, s, table(s)))).toEqual([]);
  });

  it("the AUTO badge, over mid-grey art", () => {
    const css = read("./components/board/Card.svelte");
    const own = decl(rule(css, ".badge.auto"), "background")!;
    expect(faint(css, ".badge.auto", (s) => paint(own, s, [128, 128, 128]))).toEqual([]);
  });
});

describe("the card menus", () => {
  const ability = read("./components/board/ManaAbilityMenu.svelte");
  const context = read("./components/board/CardContextMenu.svelte");
  const ground = (css: string, menu: string) => {
    const body = decl(rule(css, menu), "background")!;
    return (s: string) => paint(body, s, [0, 0, 0]);
  };

  it.each([".section-label", ".cost"])("ability menu %s", (selector) => {
    expect(faint(ability, selector, ground(ability, ".mana-menu"), "var(--accent)")).toEqual([]);
  });

  it("right-click menu: the back row is not faded", () => {
    expect(context).toMatch(/\.ctx-item\s*\{/);
    expect(context).not.toMatch(/\.ctx-item\.back\s*\{[^}]*opacity/);
  });

  it.each([".ctx-zone", ".ctx-label", ".ctx-empty", ".ctx-field span"])(
    "right-click menu %s",
    (selector) => {
      expect(faint(context, selector, ground(context, ".ctx-menu"), "var(--accent)")).toEqual([]);
    },
  );
});

describe("the shortcuts list", () => {
  const css = read("./components/ShortcutsOverlay.svelte");
  const row = Number(/\.sc-group li\.off\s*\{[^}]*opacity:\s*([\d.]+)/.exec(css)?.[1] ?? 1);

  it.each([".sc-hint", ".sc-why"])("%s reads on a row that can't be used now", (selector) => {
    const colour = decl(rule(css, selector), "color")!;
    for (const s of skins) {
      const ground = paint("var(--surface)", s, [0, 0, 0]);
      expect(ratio(paint(colour, s, ground, row), ground), s).toBeGreaterThanOrEqual(4.5);
    }
  });
});
