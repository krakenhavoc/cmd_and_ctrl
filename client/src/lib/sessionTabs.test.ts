// @vitest-environment jsdom
//
// #8871: a tab follows a session another tab stored, except on the board.
// jsdom does not fire `storage` for this window's own writes, so the other
// tab is played by writing localStorage and dispatching the event.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get, writable } from "svelte/store";
import type { Session } from "./session";
import type { Route } from "./router";

const KEY = "cmdctrl.session";
const HOUR = 60 * 60 * 1000;

function seat(token: string, gameID: string, extra: Partial<Session> = {}): Session {
  const expires = new Date(Date.now() + 12 * HOUR).toISOString();
  return {
    token,
    expiresAt: expires,
    principal: {
      role: "player",
      game_id: gameID,
      player_id: `p-${gameID}`,
      issued_at: new Date().toISOString(),
      expires_at: expires,
    },
    playerID: `p-${gameID}`,
    gameID,
    ...extra,
  };
}

const stored = (): Session | null => JSON.parse(localStorage.getItem(KEY) ?? "null");

// otherTab stores s the way another tab would, null being a sign-out.
function otherTab(s: Session | null): void {
  if (s === null) localStorage.removeItem(KEY);
  else localStorage.setItem(KEY, JSON.stringify(s));
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

let stop: () => void = () => {};

// load is a new page on `at`, holding whatever localStorage holds.
async function load(at: Route) {
  vi.resetModules();
  const route = writable<Route>(at);
  vi.doMock("./router", () => ({ route, navigate: vi.fn() }));
  const mod = await import("./session");
  const { followOtherTabs } = await import("./sessionTabs");
  stop = followOtherTabs(mod.session);
  return { ...mod, route };
}

const LOBBY: Route = { name: "lobby" };
const board = (gameID: string): Route => ({ name: "game", gameID });

beforeEach(() => {
  vi.useFakeTimers();
  localStorage.clear();
});

afterEach(() => {
  stop();
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.doUnmock("./router");
});

describe("a tab off the board", () => {
  it("takes up the seat another tab joined", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(LOBBY);
    otherTab(seat("b", "B"));
    expect(get(tab.session)?.gameID).toBe("B");
  });

  it("changes nothing in storage when it does, so two tabs cannot ping-pong", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    await load(LOBBY);
    const raw = JSON.stringify(seat("b", "B", { admin: false }));
    const set = vi.spyOn(Storage.prototype, "setItem");
    otherTab(JSON.parse(raw) as Session);
    // A write of the value already there fires no event in a browser.
    for (const [, value] of set.mock.calls) expect(value).toBe(raw);
  });

  it("does not touch its session for a write that keeps the token", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(LOBBY);
    const seen = vi.fn();
    tab.session.subscribe(seen);
    seen.mockClear();
    otherTab(seat("a", "A", { admin: false, admin_allowed: false }));
    expect(seen).not.toHaveBeenCalled();
  });

  it("signs out when another tab does, and not for some other key", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(LOBBY);
    window.dispatchEvent(new StorageEvent("storage", { key: "cmdctrl.settings" }));
    expect(get(tab.session)?.token).toBe("a");
    otherTab(null);
    expect(get(tab.session)).toBeNull();
  });

  it("leaves a session that ran out to its own timer, which says why", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(LOBBY);
    vi.setSystemTime(Date.now() + 13 * HOUR);
    otherTab(null);
    expect(get(tab.session)).not.toBeNull();
    await vi.advanceTimersByTimeAsync(12 * HOUR);
    expect(get(tab.session)).toBeNull();
    expect(get(tab.expiryNotice)).toMatch(/expired/);
  });

  it("keeps its session when the stored one is unreadable or storage throws", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(LOBBY);
    localStorage.setItem(KEY, "{");
    window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
    expect(get(tab.session)?.token).toBe("a");
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("denied");
    });
    window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
    expect(get(tab.session)?.token).toBe("a");
  });
});

describe("a tab on the board", () => {
  it("keeps its seat until it leaves the table, then catches up", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    const seen = vi.fn();
    tab.session.subscribe(seen);
    seen.mockClear();
    otherTab(seat("b", "B"));
    tab.route.set({ ...board("A") });
    expect(seen).not.toHaveBeenCalled();
    tab.route.set(LOBBY);
    expect(get(tab.session)?.gameID).toBe("B");
  });

  it("stays seated through a sign-out elsewhere, and is signed out on leaving", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    otherTab(null);
    // The /me answer updates the session in place: not a sign-in.
    tab.session.update((s) => s && { ...s, admin: false });
    expect(get(tab.session)?.token).toBe("a");
    expect(stored()).toBeNull();
    tab.route.set(LOBBY);
    expect(get(tab.session)).toBeNull();
  });

  it("does not put its own seat back over the other tab's", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    otherTab(seat("b", "B"));
    tab.session.update((s) => s && { ...s, admin: false });
    expect(stored()?.token).toBe("b");
  });

  it("does not sign the browser out when only its own seat ran out", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    await vi.advanceTimersByTimeAsync(HOUR);
    otherTab(seat("b", "B"));
    await vi.advanceTimersByTimeAsync(11 * HOUR);
    expect(get(tab.session)).toBeNull();
    expect(stored()?.token).toBe("b");
    tab.route.set({ name: "login" });
    expect(get(tab.session)?.token).toBe("b");
  });

  it("still signs the browser out when the player signs out there", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    otherTab(seat("b", "B"));
    tab.setSession(null);
    expect(stored()).toBeNull();
  });

  it("stores the seat it takes itself, and stays on it after leaving", async () => {
    localStorage.setItem(KEY, JSON.stringify(seat("a", "A")));
    const tab = await load(board("A"));
    otherTab(seat("b", "B"));
    tab.setSession(seat("c", "C"));
    expect(stored()?.token).toBe("c");
    tab.route.set(board("C"));
    expect(get(tab.session)?.token).toBe("c");
  });
});
