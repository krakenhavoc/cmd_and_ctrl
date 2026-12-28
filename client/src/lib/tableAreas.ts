// tableAreas: the keyboard's way from one part of the table to the next
// (#9510, ADR 0047). From a card in your hand an opponent was some fifty
// Tabs away. G goes to the next area and Shift+G to the previous one, in
// the page's own order: the opponents, your board, your hand, the actions.
//
// Only the key moves the focus. A prompt that opens never does it.
//
// An area is an element marked `data-area`, one inside another counting as
// its own (your hand is in your board). The focus lands on the player when
// they can be picked right now, so Enter picks them, and otherwise on the
// area itself, whose name is read and whose first control is the next Tab.

const AREA = "[data-area]";

/** The areas on screen, in the page's order. */
function areas(root: ParentNode): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>(AREA)].filter(
    (el) => el.checkVisibility?.({ visibilityProperty: true }) ?? true,
  );
}

function land(area: HTMLElement): void {
  const player = area.querySelector<HTMLElement>('[data-seat-id][tabindex="0"]');
  if (player) {
    player.focus();
    return;
  }
  // Focusable only while it has the focus, so a click on the board does not
  // focus it, and Space there is still Pass (shortcuts.ts isInteractiveFocus).
  area.setAttribute("tabindex", "-1");
  area.addEventListener("blur", () => area.removeAttribute("tabindex"), { once: true });
  area.focus();
}

/** Moves the focus to the next area (1) or the previous (-1), round the table. */
export function goToArea(step: 1 | -1, root: ParentNode = document): void {
  const all = areas(root);
  if (all.length === 0) return;
  const at = document.activeElement?.closest<HTMLElement>(AREA) ?? null;
  const from = at ? all.indexOf(at) : -1;
  const next = from < 0 ? (step > 0 ? 0 : all.length - 1) : from + step;
  land(all[(next + all.length) % all.length]!);
}
