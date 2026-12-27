// @vitest-environment jsdom
//
// The hover zoom is one shared slot that a Card fills while the mouse
// rests on it. Only pointerleave used to empty it, and a removed element
// never fires one: when the card under a resting mouse died, was
// sacrificed or bounced, its zoom stayed over the top right of the board
// until another card was hovered. The slot also held the card as it was
// when the hover began, so counters added since were missing.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

import Card from "./components/board/Card.svelte";
import { hoveredCard } from "./cardTypes";
import type { CardView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
});

afterEach(() => {
  cleanup();
  hoveredCard.set(null);
  vi.useRealTimers();
});

const bear = (id: string, more: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name: "Runeclaw Bear",
    owner: "p2",
    controller: "p2",
    scryfall_id: "aaaa-bbbb",
    type_line: "Creature — Bear",
    ...more,
  }) as unknown as CardView;

function tile(card: CardView) {
  const view = render(Card as never, { card } as never) as unknown as {
    container: HTMLElement;
    setProps(next: { card: CardView }): void;
    destroy(): void;
  };
  const root = view.container.querySelector<HTMLElement>(".card")!;
  return { view, root };
}

function mouse(el: Element, type: "pointerenter" | "pointerleave"): void {
  const ev = new MouseEvent(type, { bubbles: true });
  Object.defineProperty(ev, "pointerType", { value: "mouse" });
  el.dispatchEvent(ev);
  flushSync();
}

function rest(el: Element): void {
  mouse(el, "pointerenter");
  vi.advanceTimersByTime(1000);
  flushSync();
}

describe("the hover zoom of a card that changes or leaves", () => {
  it("closes when the hovered card leaves the board", () => {
    const { view, root } = tile(bear("c1"));
    rest(root);
    expect(get(hoveredCard)?.instance_id).toBe("c1");
    view.destroy();
    flushSync();
    expect(get(hoveredCard)).toBeNull();
  });

  it("does not open for a card that left before the hover delay ran out", () => {
    const { view, root } = tile(bear("c1"));
    mouse(root, "pointerenter");
    view.destroy();
    vi.advanceTimersByTime(1000);
    expect(get(hoveredCard)).toBeNull();
  });

  it("leaves another card's zoom alone", () => {
    const first = tile(bear("c1"));
    const second = tile(bear("c2"));
    rest(first.root);
    rest(second.root);
    first.view.destroy();
    flushSync();
    expect(get(hoveredCard)?.instance_id).toBe("c2");
  });

  it("shows counters added while the mouse rests on the card", () => {
    const { view, root } = tile(bear("c1"));
    rest(root);
    view.setProps({ card: bear("c1", { counters: { "+1/+1": 3 } }) });
    expect(get(hoveredCard)?.counters).toEqual({ "+1/+1": 3 });
    mouse(root, "pointerleave");
    expect(get(hoveredCard)).toBeNull();
    view.setProps({ card: bear("c1", { counters: { "+1/+1": 4 } }) });
    expect(get(hoveredCard)).toBeNull();
  });

  it("closes when the card is turned face down", () => {
    const { view, root } = tile(bear("c1"));
    rest(root);
    view.setProps({ card: bear("c1", { name: "", face_down: true, known_by_you: false }) });
    expect(get(hoveredCard)).toBeNull();
  });
});
