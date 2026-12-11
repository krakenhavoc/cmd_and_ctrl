// friendsPoll.ts — the header's presence poll (ADR 0213 §6, slice 4 of
// #3313). GET /me/friends every 20 s while the tab is visible, at once
// when it comes back into view or takes focus, and every 2 minutes while
// it is hidden. Each call is also this tab's heartbeat, so the server
// knows the person is on CMD & CTRL; nothing else sends one.
//
// The latest answer is a store: the header shows its online count, and
// the friends drawer and #/friends read presence from it. Started by the
// header, which is on every page but the table, and stopped when the
// header goes (the table has its own sockets, which say the person is
// there). A server with no friends store (503) or a session that is not a
// person (403) ends the poll until the next start.

import { fetchFriends, pollDelay, type FriendsResponse } from "./friends";
import { guardedWritable } from "./guardedStore";
import { LobbyApiError } from "./session";

/** The latest poll's answer, or null before the first and after a stop. */
export const friendsPoll = guardedWritable<FriendsResponse | null>(null, "friendsPoll");

let users = 0;
let timer: ReturnType<typeof setTimeout> | null = null;
let inFlight = false;
let stopped = true;

function visibleNow(): boolean {
  return typeof document === "undefined" || document.visibilityState !== "hidden";
}

function schedule(): void {
  if (timer) clearTimeout(timer);
  if (stopped) return;
  timer = setTimeout(() => void pollNow(), pollDelay(visibleNow()));
}

/** pollNow polls at once (and reschedules). Exported for the drawer's refresh and tests. */
export async function pollNow(): Promise<void> {
  if (stopped || inFlight) return;
  inFlight = true;
  try {
    friendsPoll.set(await fetchFriends(visibleNow()));
  } catch (err) {
    if (
      err instanceof LobbyApiError &&
      (err.status === 503 || err.status === 403 || err.status === 401)
    ) {
      stop(true);
      return;
    }
    // A network blip: keep the last answer and try at the next beat.
  } finally {
    inFlight = false;
  }
  schedule();
}

function onVisibility(): void {
  // Back in view: at once. Hidden: one beat that says so, then the slow schedule.
  void pollNow();
}

function onFocus(): void {
  if (visibleNow()) void pollNow();
}

/**
 * startFriendsPoll starts the poll for one user of it and returns its
 * stop. Several starts share one poll.
 */
export function startFriendsPoll(): () => void {
  users++;
  if (users === 1) {
    stopped = false;
    if (typeof document !== "undefined") {
      document.addEventListener("visibilitychange", onVisibility);
      window.addEventListener("focus", onFocus);
    }
    void pollNow();
  }
  let done = false;
  return () => {
    if (done) return;
    done = true;
    users = Math.max(0, users - 1);
    if (users === 0) stop(false);
  };
}

function stop(keepUsers: boolean): void {
  stopped = true;
  if (timer) clearTimeout(timer);
  timer = null;
  if (typeof document !== "undefined") {
    document.removeEventListener("visibilitychange", onVisibility);
    window.removeEventListener("focus", onFocus);
  }
  if (!keepUsers) {
    users = 0;
    friendsPoll.set(null);
  }
}
