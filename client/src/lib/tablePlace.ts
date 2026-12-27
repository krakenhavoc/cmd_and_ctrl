// tablePlace.ts: what this browser remembers about a table that its
// session no longer says (#9242).
//
// Once the browser's one session has moved on, the server can't tell the
// table page how it was being looked at: someone who was watching looks
// like anyone else with no seat. So the page notes it while it knows.

/** How someone with no seat at a table was looking at it. */
export type Viewing = "watch" | "admin";

const VIEWING_KEY = "c2.viewing.";

/** Notes how this tab views a table; null forgets it. */
export function noteViewing(gameID: string, how: Viewing | null): void {
  try {
    if (how) sessionStorage.setItem(VIEWING_KEY + gameID, how);
    else sessionStorage.removeItem(VIEWING_KEY + gameID);
  } catch {
    // storage is off: the page falls back to "You're not at this table."
  }
}

/** How this tab last viewed a table without a seat, or null. */
export function notedViewing(gameID: string): Viewing | null {
  try {
    const how = sessionStorage.getItem(VIEWING_KEY + gameID);
    return how === "watch" || how === "admin" ? how : null;
  } catch {
    return null;
  }
}
