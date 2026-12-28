// @vitest-environment jsdom
//
// #4111: a row a pixel short of fitting must settle on one card size.
// fitRow used to read the piles' rounded offsetWidth, so a shrink of
// under 1% (45.67px cards read back as 46px, then 45.33px as 45px) moved
// the scale by more than its 0.005 tolerance every frame, and the row
// flipped between three sizes forever, holding the page's main thread.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fitRow } from "./rowFit";

const CARD_W = 46;
const CARD_H = 64;
const GAP = 8;
// Three 46px cards and two 8px gaps need 154px; the row has 153.
const ROOM = 153;

let frames: FrameRequestCallback[] = [];
let resized: (() => void)[] = [];

class FakeResizeObserver {
  constructor(cb: () => void) {
    resized.push(cb);
  }
  observe(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  frames = [];
  resized = [];
  vi.stubGlobal("ResizeObserver", FakeResizeObserver);
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => frames.push(cb));
  vi.stubGlobal("cancelAnimationFrame", () => {});
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

// A row's card list with a stubbed layout: each pile is one card wide at
// the list's --card-w (fractional, as the browser draws it), and
// offsetWidth rounds it, as the browser does.
// `padding` is each side's padding on a tapped pile as the browser reads
// it now, which eases and so is not yet the padding at rest.
function stubRow(
  fullW = CARD_W,
  fullH = CARD_H,
  room = ROOM,
  padding = (): number => 0,
): HTMLElement {
  const row = document.createElement("div");
  row.className = "row";
  row.dataset.zone = "artifacts";
  const probeWrap = document.createElement("div");
  probeWrap.className = "fit-probe";
  const probe = document.createElement("div");
  probe.className = "fit-probe-card";
  probeWrap.append(probe);
  const list = document.createElement("div");
  list.className = "row-cards";
  row.append(probeWrap, list);
  document.body.append(row);

  const cardW = (): number => parseFloat(list.style.getPropertyValue("--card-w")) || fullW;
  const cardH = (): number => parseFloat(list.style.getPropertyValue("--card-h")) || fullH;
  for (let i = 0; i < 3; i++) {
    const pile = document.createElement("div");
    Object.defineProperty(pile, "offsetWidth", { get: () => Math.round(cardW()) });
    Object.defineProperty(pile, "offsetHeight", { get: () => Math.round(cardH()) });
    pile.getBoundingClientRect = () => {
      const pads = pile.classList.contains("tapped") ? 2 * padding() : 0;
      return new DOMRect(0, 0, cardW() + pads, cardH());
    };
    list.append(pile);
  }
  Object.defineProperty(probe, "offsetWidth", { get: () => Math.round(fullW) });
  Object.defineProperty(probe, "offsetHeight", { get: () => Math.round(fullH) });
  Object.defineProperty(list, "clientWidth", { get: () => room });

  const real = window.getComputedStyle.bind(window);
  vi.spyOn(window, "getComputedStyle").mockImplementation((el: Element) => {
    if (el === probe) {
      return { width: `${fullW}px`, height: `${fullH}px` } as unknown as CSSStyleDeclaration;
    }
    if (el.classList.contains("tapped")) {
      return {
        paddingLeft: `${padding()}px`,
        paddingRight: `${padding()}px`,
      } as unknown as CSSStyleDeclaration;
    }
    if (el !== list && el !== row) return real(el);
    return {
      columnGap: el === list ? `${GAP}px` : "0px",
      paddingTop: "0px",
      paddingBottom: "0px",
      paddingLeft: "0px",
      paddingRight: "0px",
      getPropertyValue: () => "",
    } as unknown as CSSStyleDeclaration;
  });
  return list;
}

// Runs frames as the browser would: a frame measures, and a change of
// card size resizes the piles, which the ResizeObserver reports. Returns
// every card width the row was given ("" is full size).
function settle(list: HTMLElement): string[] {
  const sizes: string[] = [];
  for (let i = 0; i < 12 && frames.length > 0; i++) {
    const before = list.style.getPropertyValue("--card-w");
    const run = frames;
    frames = [];
    run.forEach((cb) => cb(0));
    const after = list.style.getPropertyValue("--card-w");
    if (after !== before) {
      sizes.push(after);
      resized.forEach((cb) => cb());
    }
  }
  return sizes;
}

// The land strip: six piles, each after the first overlapping the last by
// up to 60% of a card (--strip-k), and padding of 28% of a card on the
// right. Offsets are whole pixels, as the browser reports them.
function stubStrip(fullW: number, room: number): HTMLElement {
  const list = stubRow(fullW, fullW * 1.4, room);
  list.replaceChildren();
  const cardW = (): number => parseFloat(list.style.getPropertyValue("--card-w")) || fullW;
  const k = (): number => parseFloat(list.style.getPropertyValue("--strip-k") || "1");
  const margin = (i: number): number => (i === 0 ? 0 : cardW() * -0.6 * k() + 6 * (1 - k()));
  const base = vi.mocked(window.getComputedStyle).getMockImplementation()!;
  const piles: HTMLElement[] = [];
  for (let i = 0; i < 6; i++) {
    const pile = document.createElement("div");
    Object.defineProperty(pile, "offsetLeft", { get: () => Math.round(i * (cardW() + margin(i))) });
    Object.defineProperty(pile, "offsetWidth", { get: () => Math.round(cardW()) });
    Object.defineProperty(pile, "offsetHeight", { get: () => Math.round(cardW() * 1.4) });
    pile.getBoundingClientRect = () => new DOMRect(0, 0, cardW(), cardW() * 1.4);
    piles.push(pile);
    list.append(pile);
  }
  vi.mocked(window.getComputedStyle).mockImplementation((el: Element, pseudo?: string | null) => {
    const i = piles.indexOf(el as HTMLElement);
    if (i >= 0) return { marginLeft: `${margin(i)}px` } as unknown as CSSStyleDeclaration;
    if (el === list) {
      return {
        columnGap: "0px",
        paddingRight: `${cardW() * 0.28}px`,
      } as unknown as CSSStyleDeclaration;
    }
    return base(el, pseudo);
  });
  return list;
}

describe("fitRow (#4111)", () => {
  it("settles a row a pixel short on one card size instead of oscillating", () => {
    const list = stubRow();
    const fit = fitRow(list, { budget: 0 });
    const sizes = settle(list);
    fit.destroy();

    // Shrunk once, to the size that fits 153px exactly, and no more.
    expect(sizes).toHaveLength(1);
    expect(parseFloat(sizes[0])).toBeCloseTo((CARD_W * (ROOM - 2 * GAP)) / (3 * CARD_W), 2);
    expect(frames).toHaveLength(0);
  });

  // The card's own size is a share of the panel, so it is rarely whole.
  // Shrunk from the rounded size, 57px for a 57.34px card, the piles came
  // out under the share they were measured at, and the row grew back.
  it("shrinks a card of a fractional size from that size, and settles", () => {
    const list = stubRow(57.34, 80.27, 187);
    const fit = fitRow(list, { budget: 0 });
    const sizes = settle(list);
    fit.destroy();

    expect(sizes).toHaveLength(1);
    expect(parseFloat(sizes[0])).toBeCloseTo((187 - 2 * GAP) / 3, 2);
    expect(frames).toHaveLength(0);
  });

  it("settles the land strip in every width of room", () => {
    const restless: string[] = [];
    for (const fullW of [45.45, 57.34]) {
      for (let room = 100; room <= 200; room++) {
        frames = [];
        resized = [];
        const list = stubStrip(fullW, room);
        const fit = fitRow(list, { strip: true });
        const sizes = settle(list);
        fit.destroy();
        if (frames.length > 0 || sizes.length > 1) restless.push(`${fullW} in ${room}px`);
        list.parentElement?.remove();
        vi.restoreAllMocks();
      }
    }
    expect(restless).toEqual([]);
  });
});

// A tapped pile's side padding eases over 180ms, and a ResizeObserver
// does not report it: neither the tap nor the padding coming to rest
// measured the row again.
describe("fitRow with tapped piles", () => {
  const run = (): void => {
    for (let i = 0; i < 12 && frames.length > 0; i++) {
      const now = frames;
      frames = [];
      now.forEach((cb) => cb(0));
    }
  };

  it("fits the row again when cards tap, though no pile's content box changed", () => {
    // 154px of cards and gaps in 160px: they fit until they turn.
    const list = stubRow(CARD_W, CARD_H, 160);
    const fit = fitRow(list, { tapped: "000" });
    run();
    expect(list.style.getPropertyValue("--card-w")).toBe("");

    for (const p of list.children) p.classList.add("tapped");
    fit.update({ tapped: "111" });
    run();
    fit.destroy();
    // Three turned cards are 64px wide each, plus the two gaps.
    const scale = (160 - 2 * GAP) / (3 * CARD_H);
    const minScale = 56 / CARD_H;
    expect(parseFloat(list.style.getPropertyValue("--card-w"))).toBeCloseTo(
      CARD_W * Math.max(scale, minScale),
      2,
    );
  });

  it("does not size a row by padding still easing down from a larger card", () => {
    const settled = stubRow(CARD_W, CARD_H, 190, () => (CARD_H - CARD_W) / 2);
    for (const p of settled.children) p.classList.add("tapped");
    const a = fitRow(settled, { tapped: "111" });
    run();
    a.destroy();
    vi.restoreAllMocks();

    const easing = stubRow(CARD_W, CARD_H, 190, () => 40);
    for (const p of easing.children) p.classList.add("tapped");
    const b = fitRow(easing, { tapped: "111" });
    run();
    b.destroy();
    for (const prop of ["--card-w", "--fit-overlap"]) {
      expect(easing.style.getPropertyValue(prop)).toBe(settled.style.getPropertyValue(prop));
    }
  });
});
