// @vitest-environment jsdom
//
// #8913: a card's ability menu from the keyboard. Its first enabled row
// takes the focus, the arrow keys, Home and End move, and Escape, Tab and
// choosing a row give the focus back to the card. Opened with the mouse,
// the focus stays where it is until an arrow key is pressed.
//
// jsdom counts every focus as `:focus-visible`; `byMouse` says otherwise.

import { flushSync, tick } from "svelte";
import { afterEach, describe, expect, it } from "vitest";

import { openAbilityPopover } from "./abilityPopover";
import BattlefieldRow from "./components/board/BattlefieldRow.svelte";
import { _resetForTests as resetModals } from "./modalLayers";
import type { CardView } from "./protocol";
import { cleanup, click, render } from "./test/render.svelte";

afterEach(() => {
  cleanup();
  resetModals();
});

const jace: CardView = {
  instance_id: "jace",
  name: "Jace Beleren",
  owner: "me",
  controller: "me",
  type_line: "Legendary Planeswalker — Jace",
  activated_abilities: [
    { index: 0, label: "−10: Target player mills twenty cards.", cant_activate: "not enough" },
    { index: 1, label: "+2: Each player draws a card." },
    { index: 2, label: "−1: Target player draws a card." },
  ],
} as unknown as CardView;

async function open(mouse = false) {
  const fired: number[] = [];
  const { container } = render(
    BattlefieldRow as never,
    {
      label: "planeswalkers",
      cards: [jace],
      viewerID: "me",
      onCardClick: () => {},
      onActivateAbility: (_c: CardView, i: number) => fired.push(i),
    } as never,
  );
  const card = container.querySelector<HTMLElement>(".card")!;
  card.focus();
  if (mouse) {
    const matches = card.matches.bind(card);
    card.matches = (s: string) => (s === ":focus-visible" ? false : matches(s));
  }
  openAbilityPopover("jace");
  flushSync();
  await tick();
  return { card, fired };
}
const rows = () => [...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')];
const live = () => rows().filter((r) => !r.disabled);
function key(k: string): void {
  document.activeElement!.dispatchEvent(
    new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true }),
  );
  flushSync();
}

describe("a card's ability menu from the keyboard", () => {
  it("focuses the first enabled row, and moves with the arrows, Home and End", async () => {
    await open();
    expect(rows()[0].disabled).toBe(true);
    expect(document.activeElement).toBe(live()[0]);
    expect(document.activeElement?.textContent).toContain("+2");
    key("ArrowDown");
    expect(document.activeElement).toBe(live()[1]);
    key("End");
    expect(document.activeElement).toBe(live().at(-1));
    key("ArrowDown");
    expect(document.activeElement).toBe(live()[0]);
    key("ArrowUp");
    expect(document.activeElement).toBe(live().at(-1));
    key("Home");
    expect(document.activeElement).toBe(live()[0]);
  });

  it.each(["Escape", "Tab"])("%s closes it and returns the focus to the card", async (k) => {
    const { card } = await open();
    key(k);
    await tick();
    expect(rows()).toHaveLength(0);
    expect(document.activeElement).toBe(card);
  });

  it("choosing a row returns the focus to the card", async () => {
    const { card, fired } = await open();
    click(live()[0]);
    await tick();
    expect(fired).toEqual([1]);
    expect(rows()).toHaveLength(0);
    expect(document.activeElement).toBe(card);
  });

  it("opened with the mouse, the focus stays on the card until an arrow key", async () => {
    const { card } = await open(true);
    expect(rows().length).toBeGreaterThan(0);
    expect(document.activeElement).toBe(card);
    key("ArrowDown");
    expect(document.activeElement).toBe(live()[0]);
  });
});
