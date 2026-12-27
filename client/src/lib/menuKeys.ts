// menuKeys.ts — the arrow keys, Home and End in an open menu, for the
// menus at the table (GameMenu, ManaAbilityMenu).

/** The rows of the menu in `root` a key can land on, in order. */
export function menuRows(root: ParentNode | null | undefined): HTMLElement[] {
  return [...(root?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])].filter(
    (el) => !(el as HTMLButtonElement).disabled,
  );
}

/**
 * moveInMenu moves the focus between `rows` for an arrow key, Home or End,
 * wrapping at both ends, and leaves every other key alone.
 */
export function moveInMenu(e: KeyboardEvent, rows: HTMLElement[]): void {
  if (rows.length === 0) return;
  const at = rows.indexOf(document.activeElement as HTMLElement);
  let next = -1;
  if (e.key === "ArrowDown") next = at < 0 ? 0 : (at + 1) % rows.length;
  else if (e.key === "ArrowUp")
    next = at < 0 ? rows.length - 1 : (at - 1 + rows.length) % rows.length;
  else if (e.key === "Home") next = 0;
  else if (e.key === "End") next = rows.length - 1;
  else return;
  e.preventDefault();
  rows[next]?.focus();
}
