// dialogFocus.ts — a Svelte action for a dialog that says
// aria-modal="true" (#8780): focus goes in when it opens, Tab and
// Shift+Tab stay in it, and closing it puts focus back where it was.
// Escape and the shortcut layer are not its business: the dialog closes
// itself, and <ModalLayer /> stands the shortcuts down.
//
//     <div role="dialog" aria-modal="true" use:dialogFocus={"button.close"}>
//
// The parameter picks what takes focus first; without one, or when it
// matches nothing, the first control does.
//
// Give a menu's button focus back before it opens a dialog: a menu item
// is gone by the time the dialog closes, and cannot take focus.
//
// At the table, focus goes back only to a control that was reached by
// keyboard. A focused button takes Space for itself, so handing focus to
// the gear someone clicked would make their next Space open Settings
// again instead of passing priority.

import { tick } from "svelte";
import { get } from "svelte/store";
import { route } from "./router";

interface Trap {
  node: HTMLElement;
  opener: HTMLElement | null;
}

// Dialogs open now, the newest last. Only the newest acts on Tab.
const open: Trap[] = [];

const FOCUSABLE =
  "a[href], button, input, select, textarea, summary, [tabindex], [contenteditable='true']";

/** The controls Tab would stop at inside root, in order. */
export function tabStops(root: HTMLElement): HTMLElement[] {
  const all = [...root.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => {
    if (el.matches(":disabled") || el.tabIndex < 0) return false;
    if (el instanceof HTMLInputElement && el.type === "hidden") return false;
    if (el.closest("[hidden], [inert]")) return false;
    const shut = el.closest("details:not([open])");
    if (shut && !(el.tagName === "SUMMARY" && el.parentElement === shut)) return false;
    return el.checkVisibility?.({ visibilityProperty: true }) ?? true;
  });
  // A radio group is one stop: its checked radio, or its first.
  return all.filter((el) => {
    if (!(el instanceof HTMLInputElement) || el.type !== "radio" || !el.name) return true;
    const group = all.filter(
      (o): o is HTMLInputElement =>
        o instanceof HTMLInputElement &&
        o.type === "radio" &&
        o.name === el.name &&
        o.form === el.form,
    );
    return el === (group.find((o) => o.checked) ?? group[0]);
  });
}

function onKeydown(e: KeyboardEvent): void {
  const top = open[open.length - 1];
  if (e.key !== "Tab" || e.defaultPrevented || !top) return;
  const stops = tabStops(top.node);
  if (stops.length === 0) {
    e.preventDefault();
    return;
  }
  const at = document.activeElement;
  const first = stops[0];
  const last = stops[stops.length - 1];
  const inside = top.node.contains(at);
  if (e.shiftKey && (!inside || at === first || at === top.node)) {
    e.preventDefault();
    last.focus();
  } else if (!e.shiftKey && (!inside || at === last)) {
    e.preventDefault();
    first.focus();
  }
}

/** The control to hand focus back to, or null when it should stay put. */
function openerNow(): HTMLElement | null {
  const at = document.activeElement;
  if (!(at instanceof HTMLElement) || at === document.body) return null;
  if (get(route).name === "game" && !at.matches(":focus-visible")) return null;
  return at;
}

export function dialogFocus(node: HTMLElement, first?: string) {
  let opener = openerNow();
  // Opened from a dialog that closes as this one opens (the shortcuts
  // list's link to Settings): go back to that dialog's opener.
  const from = open.find((t) => opener !== null && t.node.contains(opener));
  const beneath = from?.opener ?? null;
  const trap: Trap = { node, opener };
  if (open.length === 0) window.addEventListener("keydown", onKeydown);
  open.push(trap);

  // After a tick: Settings settles on the section it was asked for only
  // once it is up. A dialog that placed focus itself keeps it there.
  void tick().then(() => {
    if (!open.includes(trap) || node.contains(document.activeElement)) return;
    const start = first ? node.querySelector<HTMLElement>(first) : null;
    (start ?? tabStops(node)[0])?.focus();
  });

  return {
    destroy() {
      const wasTop = open[open.length - 1] === trap;
      open.splice(open.indexOf(trap), 1);
      if (open.length === 0) window.removeEventListener("keydown", onKeydown);
      if (!wasTop) return;
      if (opener && !opener.isConnected) opener = beneath;
      if (opener?.isConnected) opener.focus();
    },
  };
}
