// tablePlace.ts: what this browser remembers about a table that its
// session no longer says (#9240, #9241, #9242).
//
// Once a table is gone, or the browser's one session has moved on, the
// server can't tell the table page what it was showing. A practice game
// that ended and a table that was deleted are the same 404, and someone
// who was watching looks like anyone else with no seat. So the page
// notes it while it knows.

/** What the connection banner needs to know about the table itself. */
export interface TablePlace {
  /** Practice games and draft matches have no invite, and end for good. */
  kind: "table" | "practice" | "match";
  /** The way back to the draft, when the tab knows its draft. */
  draftHref?: string;
  /** This browser still holds the person's seat in that draft. */
  draftSeat?: boolean;
}

export const ORDINARY_TABLE: TablePlace = { kind: "table" };

const PRACTICE_KEY = "cmdctrl.practice.games";
const PRACTICE_KEPT = 20;

function practiceGames(): string[] {
  try {
    const ids: unknown = JSON.parse(localStorage.getItem(PRACTICE_KEY) ?? "[]");
    return Array.isArray(ids) ? ids.filter((id): id is string => typeof id === "string") : [];
  } catch {
    return [];
  }
}

/** Notes that gameID is a practice game this browser opened. */
export function rememberPracticeGame(gameID: string): void {
  try {
    const ids = [gameID, ...practiceGames().filter((id) => id !== gameID)];
    localStorage.setItem(PRACTICE_KEY, JSON.stringify(ids.slice(0, PRACTICE_KEPT)));
  } catch {
    // storage is off: once it ends it reads as any table that isn't here
  }
}

/** Whether gameID is a practice game this browser opened, over or not. */
export function wasPracticeGame(gameID: string): boolean {
  return practiceGames().includes(gameID);
}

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
