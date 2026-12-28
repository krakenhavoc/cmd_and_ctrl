// keepFocus.ts — the keyboard focus, kept when the control that has it is
// taken off the page (#8912). A tapped land moves to another pile and a
// scried card to the other list; the element is destroyed, the focus falls
// to the page, and there the same key is a bigger thing: Space is Pass and
// Enter is the dock's Done.
//
// Only a focus the player can see is kept (`:focus-visible`, as
// dialogFocus.ts). One that a mouse click left behind is let go: a focused
// button takes Space for itself, and Enter after a click is the dock's
// (#8787).
//
// Each of these is called BEFORE the change. The focus is read then and
// put back after Svelte's update, never from a focusout, which fires in
// the middle of it (#8772).

import { tick } from "svelte";
import { findCardAnchor } from "./boardAnchor";

const usable = (el: HTMLElement | null | undefined): el is HTMLElement =>
  !!el && el.isConnected && !el.matches(":disabled");

/** The element with a visible keyboard focus, or null. */
export function keyboardFocus(): HTMLElement | null {
  const at = document.activeElement;
  if (!(at instanceof HTMLElement) || at === document.body) return null;
  return at.matches(":focus-visible") ? at : null;
}

/**
 * keepFocus puts the focus back after the coming update: on the control
 * that has it now if it is still there and enabled, else on `next()`. It
 * does nothing when the focus was not lost, or something else took it.
 */
export function keepFocus(next: () => HTMLElement | null | undefined): void {
  const had = keyboardFocus();
  if (!had) return;
  void tick().then(() => {
    const at = document.activeElement;
    if (at && at !== document.body && at !== had) return;
    if (at === had && usable(had)) return;
    (usable(had) ? had : next())?.focus();
  });
}

/**
 * cardTile is the drawn card for an instance ID: its own tile, or
 * the group's, which holds an anchor for every member (BattlefieldRow).
 */
export function cardTile(root: ParentNode, instanceID: string): HTMLElement | null {
  const el = findCardAnchor(root, instanceID);
  if (!el || el.matches(".card")) return el;
  return el.closest(".host")?.querySelector<HTMLElement>(".card") ?? null;
}

/**
 * keepListFocus is keepFocus for a button in a list row whose press takes
 * the row to another list, or up its own. The focus goes to the same
 * button of the row now in that place, else to the moved row's last button
 * (`data-row` on the row names it), else to the list's last row.
 */
export function keepListFocus(ev: MouseEvent): void {
  const button = ev.currentTarget as HTMLElement;
  const row = button.closest("li");
  const list = row?.parentElement;
  if (!row || !list) return;
  const lists = list.closest("[role=dialog]") ?? document;
  const place = [...list.children].indexOf(row);
  const which = [...row.querySelectorAll("button")].indexOf(button as HTMLButtonElement);
  const moved = row.dataset.row;
  const same = (r: Element | null | undefined): HTMLElement | null =>
    r?.querySelectorAll<HTMLElement>("button")[which] ?? null;
  keepFocus(() => {
    const at = moved
      ? [...lists.querySelectorAll<HTMLElement>("li[data-row]")].find(
          (r) => r.dataset.row === moved,
        )
      : null;
    return [
      same(list.children[place]),
      [...(at?.querySelectorAll<HTMLElement>("button") ?? [])].at(-1),
      same(list.lastElementChild),
    ].find(usable);
  });
}

/**
 * keepStepFocus is keepFocus for a − or + that its own press may switch
 * off (the last point, the floor): the focus goes to the other button of
 * its row (#9285). On the page, the next Enter was the sheet's confirm.
 */
export function keepStepFocus(ev: Event): void {
  const button = ev.currentTarget as HTMLElement;
  const row = button.parentElement;
  keepFocus(() =>
    [...(row?.querySelectorAll<HTMLElement>("button") ?? [])].find(
      (b) => b !== button && usable(b),
    ),
  );
}
