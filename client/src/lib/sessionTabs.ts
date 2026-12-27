// sessionTabs.ts keeps this tab's session in step with the browser's
// other tabs (#8871).
//
// The session cookie and the stored copy under SESSION_KEY are shared by
// every tab, but each tab reads the stored copy only at load. The server
// reads the cookie first (auth.CredentialFromRequest), so once another
// tab joins a table, this tab's requests are answered as that seat while
// its page still offers the old seat's controls. Here the tab takes up
// the session the other tab stored, which is what a reload would do.
//
// A tab on the board keeps the session it has: its socket is already
// bound to its seat, and a new token would redial it (Game.svelte's
// wsURL). It catches up when it leaves that table.
//
// No ping-pong: taking a session up writes back the bytes just read, and
// a browser fires `storage` only for a write that changes the value.
//
// session.ts imports this module, so it takes the store as an argument
// and imports only types from there.

import { get, type Writable } from "svelte/store";
import { route, type Route } from "./router";
import type { Session } from "./session";

export const SESSION_KEY = "cmdctrl.session";

function isLive(s: Session): boolean {
  return Date.parse(s.expiresAt) > Date.now();
}

// readShared is the stored session: null when there is none (signed
// out), undefined when it cannot be read or is no longer good.
export function readShared(): Session | null | undefined {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    if (raw === null) return null;
    const s = JSON.parse(raw) as Session | null;
    if (typeof s?.token !== "string" || s.token === "" || !s.principal || !isLive(s)) {
      return undefined;
    }
    return s;
  } catch {
    return undefined;
  }
}

// The session this tab last held, as mayStoreSession was last told.
let held: Session | null = null;

// mayStoreSession reports whether this tab may write `next` to the shared
// copy. A tab that kept its own session on the board must not put it
// back over another tab's when all it did was update that session in
// place (the /me admin answer), nor clear another tab's when its own ran
// out. A new session and a sign-out are always written.
export function mayStoreSession(next: Session | null): boolean {
  const prev = held;
  held = next;
  if (prev === null) return true;
  if (next !== null && next.token !== prev.token) return true;
  if (next === null && isLive(prev)) return true;
  const shared = readShared();
  if (shared === undefined) return true;
  if (shared === null) return next === null;
  return shared.token === prev.token;
}

// boardOf is the table a route is playing at, or null off the board.
function boardOf(r: Route): string | null {
  return r.name === "game" ? r.gameID : null;
}

// followOtherTabs starts following the shared session; it returns the
// function that stops. Call it once, at boot.
export function followOtherTabs(session: Writable<Session | null>): () => void {
  // Another tab changed the session while this one was on the board.
  let behind = false;
  let board = boardOf(get(route));

  function catchUp(): void {
    behind = false;
    const shared = readShared();
    if (shared === undefined) return;
    // The same token is the same session. Its admin fields are each tab's
    // own to ask about (admin.ts).
    const mine = get(session);
    if (shared?.token === mine?.token) return;
    // Tabs holding one session run out together. This tab's own expiry
    // timer ends it, with the notice that says why.
    if (shared === null && mine !== null && !isLive(mine)) return;
    session.set(shared);
  }

  const onStorage = (e: StorageEvent): void => {
    // A null key is localStorage.clear().
    if (e.key !== SESSION_KEY && e.key !== null) return;
    if (board !== null) behind = true;
    else catchUp();
  };
  window.addEventListener("storage", onStorage);

  const stopRoute = route.subscribe((r) => {
    const next = boardOf(r);
    if (next === board) return;
    board = next;
    if (behind) catchUp();
  });

  return () => {
    window.removeEventListener("storage", onStorage);
    stopRoute();
  };
}
