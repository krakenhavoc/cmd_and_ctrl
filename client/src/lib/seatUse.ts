// seatUse.ts: #9317, ADR 0009's amendment of 2026-12-27. A seat open in
// several tabs or devices is passed for by the one a person used last.
//
// Each page decides its automatic passes from pins, a hold and an undo only
// it knows, so two of them used to pass through each other's. The server
// knows every connection of the seat and picks one; GameClient sends it
// what it needs and keeps its answer (`usedElsewhere`). A page passes until
// it is told that another one does, so a seat open once behaves as before,
// and so does a client on a server from before this.

/** What the dock says on a page that leaves the passing to another. */
export const PASSES_ELSEWHERE_TEXT = "auto-pass runs in your other tab or device";
export const PASSES_ELSEWHERE_TITLE =
  "This seat is open more than once, and auto-pass runs where you last clicked or pressed a key. Click here to use this one";

/**
 * onUse calls fn whenever a person does something on this page: a press of
 * the pointer or a key, before the page's own handlers act on it. A click
 * counts too, because assistive technology can send one with no press;
 * one a script made doesn't. Returns the undo.
 */
export function onUse(target: EventTarget, fn: () => void): () => void {
  const used = (ev: Event): void => {
    if (ev.type !== "click" || ev.isTrusted) fn();
  };
  const types = ["pointerdown", "keydown", "click"];
  for (const t of types) target.addEventListener(t, used, true);
  return () => {
    for (const t of types) target.removeEventListener(t, used, true);
  };
}
