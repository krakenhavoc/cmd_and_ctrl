// @vitest-environment jsdom
//
// tableAreas.render.test.ts: G and Shift+G, from one part of the table to the
// next (#9510).

import { afterEach, beforeEach, expect, it } from "vitest";

import { goToArea } from "./tableAreas";

const at = () => (document.activeElement as HTMLElement).id;
const el = (id: string) => document.getElementById(id)!;

beforeEach(() => {
  document.body.innerHTML = `
    <div data-area id="mara"><div data-seat-id="mara" id="mara-player"></div><button id="b"></button></div>
    <div data-area id="board"><button id="land"></button>
      <div data-area id="hand"><button id="card"></button></div></div>
    <section data-area id="actions"><button id="next"></button></section>`;
});
afterEach(() => (document.body.innerHTML = ""));

it("goes round the areas in the page's order, and back", () => {
  const seen: string[] = [];
  for (let i = 0; i < 5; i++) {
    goToArea(1);
    seen.push(at());
  }
  expect(seen).toEqual(["mara", "board", "hand", "actions", "mara"]);
  goToArea(-1);
  expect(at()).toBe("actions");
});

it("counts from the innermost area the focus is in", () => {
  el("card").focus();
  goToArea(1);
  expect(at()).toBe("actions");
  el("card").focus();
  goToArea(-1);
  expect(at()).toBe("board");
});

it("starts at either end from the page", () => {
  goToArea(-1);
  expect(at()).toBe("actions");
});

it("lands on a player who can be picked", () => {
  el("mara-player").tabIndex = 0;
  el("card").focus();
  goToArea(1);
  goToArea(1);
  expect(at()).toBe("mara-player");
});

it("leaves an area focusable only while it has the focus", () => {
  goToArea(1);
  expect(el("mara").getAttribute("tabindex")).toBe("-1");
  el("b").focus();
  expect(el("mara").hasAttribute("tabindex")).toBe(false);
});

it("does nothing with no areas", () => {
  document.body.innerHTML = "";
  expect(() => goToArea(1)).not.toThrow();
});
