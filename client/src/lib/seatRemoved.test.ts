// @vitest-environment jsdom
//
// #2785, the removed player's side: the news arrives as a 401 whose body
// says "removed from table" (the lobby's next request) and as a 1000
// close with that reason (the table's socket, covered in
// ws.reconnect.test.ts). Either one must raise the notice; an ordinary
// 401 must not.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get, writable } from "svelte/store";
import type { Session } from "./session";
import type { Route } from "./router";

let answer: Response;

function liveSession(): Session {
  const expires = new Date(Date.now() + 3_600_000).toISOString();
  return {
    token: "seat-token",
    expiresAt: expires,
    principal: {
      role: "player",
      game_id: "g1",
      player_id: "p1",
      issued_at: new Date().toISOString(),
      expires_at: expires,
    },
    playerID: "p1",
    gameID: "g1",
  };
}

async function load() {
  vi.resetModules();
  vi.doMock("./router", () => ({ route: writable<Route>({ name: "lobby" }), navigate: vi.fn() }));
  return import("./session");
}

beforeEach(() => {
  localStorage.clear();
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => answer.clone()),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("a 401 for a removed seat", () => {
  it("raises the notice, drops the session and says why on the login page", async () => {
    const m = await load();
    answer = new Response(JSON.stringify({ error: "removed from table" }), { status: 401 });
    m.setSession(liveSession());

    await expect(m.authFetch("/games")).rejects.toMatchObject({
      status: 401,
      message: m.SEAT_REMOVED_MESSAGE,
    });

    expect(get(m.removedNotice)).toBe(m.REMOVED_NOTICE);
    expect(m.currentSession()).toBeNull();
    expect(get(m.expiryNotice)).toBe(m.REMOVED_NOTICE);
  });

  it("is not raised by an ordinary expired session", async () => {
    const m = await load();
    answer = new Response(JSON.stringify({ error: "session expired" }), { status: 401 });
    m.setSession(liveSession());

    await expect(m.authFetch("/games")).rejects.toThrow("session expired");

    expect(get(m.removedNotice)).toBe("");
  });

  it("is not raised by a 401 with a body that is not JSON", async () => {
    const m = await load();
    answer = new Response("nope", { status: 401 });
    m.setSession(liveSession());

    await expect(m.authFetch("/games")).rejects.toThrow("session expired");

    expect(get(m.removedNotice)).toBe("");
  });
});

describe("a removed seat that belongs to a signed-in person (#8859)", () => {
  const USER = "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b";

  function personsSeat(): Session {
    const s = liveSession();
    return { ...s, principal: { ...s.principal, user_id: USER } };
  }

  // serve refuses the seat's token everywhere but POST /me/session, which
  // answers with `restored`.
  function serve(restored: () => Response): string[] {
    const seen: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init: RequestInit = {}) => {
        const bearer = new Headers(init.headers).get("Authorization") ?? "";
        seen.push(`${init.method ?? "GET"} ${url} ${bearer}`);
        if (url === "/me/session") return restored();
        if (bearer === "Bearer seat-token") {
          return new Response(JSON.stringify({ error: "removed from table" }), { status: 401 });
        }
        return new Response("{}", { status: 200 });
      }),
    );
    return seen;
  }

  function identity(user = USER): Response {
    const expires = new Date(Date.now() + 3_600_000).toISOString();
    return new Response(
      JSON.stringify({
        token: "identity-token",
        expires_at: expires,
        principal: {
          role: "identified",
          user_id: user,
          issued_at: new Date().toISOString(),
          expires_at: expires,
        },
      }),
      { status: 200 },
    );
  }

  it("keeps them signed in, says why, and sends the read again", async () => {
    const m = await load();
    const seen = serve(() => identity());
    m.setSession(personsSeat());

    const res = await m.authFetch("/me/games");

    expect(res.ok).toBe(true);
    expect(m.currentSession()?.token).toBe("identity-token");
    expect(m.currentSession()?.playerID).toBeUndefined();
    expect(get(m.removedNotice)).toBe(m.REMOVED_NOTICE);
    expect(get(m.expiryNotice)).toBe("");
    expect(seen.at(-1)).toBe("GET /me/games Bearer identity-token");
  });

  it("two requests at once ask for one new session", async () => {
    const m = await load();
    const seen = serve(() => identity());
    m.setSession(personsSeat());

    await Promise.all([m.authFetch("/me/games"), m.authFetch("/me/decks")]);

    expect(seen.filter((c) => c.startsWith("POST /me/session"))).toHaveLength(1);
    expect(m.currentSession()?.token).toBe("identity-token");
  });

  it("does not send a change again", async () => {
    const m = await load();
    const seen = serve(() => identity());
    m.setSession(personsSeat());

    await expect(m.authFetch("/games/g1/start", { method: "POST" })).rejects.toMatchObject({
      status: 401,
    });

    expect(seen.filter((c) => c.includes("/games/g1/start"))).toHaveLength(1);
    expect(m.currentSession()?.token).toBe("identity-token");
  });

  it.each([
    ["a refusal", () => new Response("{}", { status: 401 })],
    ["another person's session", () => identity("00000000-0000-4000-8000-000000000001")],
  ])("signs out on %s", async (_name, restored) => {
    const m = await load();
    serve(restored);
    m.setSession(personsSeat());

    await expect(m.authFetch("/me/games")).rejects.toMatchObject({ status: 401 });

    expect(m.currentSession()).toBeNull();
    expect(get(m.expiryNotice)).toBe(m.REMOVED_NOTICE);
  });

  it("the reconnect probe still reads the seat's session as dead", async () => {
    const m = await load();
    serve(() => identity());
    m.setSession(personsSeat());
    await expect(m.checkSessionAlive()).resolves.toBe("dead");
  });

  it("a new seat clears the notice about the old one", async () => {
    const m = await load();
    m.removedNotice.set(m.REMOVED_NOTICE);
    m.setSession(personsSeat());
    expect(get(m.removedNotice)).toBe("");
  });
});

// The notice stayed over the table the person had just sat back down at.
describe("the notice once the person is at a table again", () => {
  const joined = (game: string): Session => {
    const s = liveSession();
    return {
      ...s,
      token: `seat-at-${game}`,
      gameID: game,
      playerID: "p2",
      principal: { ...s.principal, game_id: game, player_id: "p2" },
    };
  };

  it("goes away when they take a seat, at the same table or another", async () => {
    const m = await load();
    for (const game of ["g1", "g2"]) {
      m.removedNotice.set(m.REMOVED_NOTICE);
      m.setSession(joined(game));
      expect(get(m.removedNotice)).toBe("");
    }
  });

  it("goes away when they come back to watch", async () => {
    const m = await load();
    m.removedNotice.set(m.REMOVED_NOTICE);
    const s = joined("g1");
    m.setSession({ ...s, principal: { ...s.principal, role: "spectator", player_id: undefined } });
    expect(get(m.removedNotice)).toBe("");
  });

  it("stays when they only sign in", async () => {
    const m = await load();
    m.removedNotice.set(m.REMOVED_NOTICE);
    const s = liveSession();
    m.setSession({
      ...s,
      gameID: undefined,
      playerID: undefined,
      principal: { ...s.principal, role: "identified", game_id: undefined, player_id: undefined },
    });
    expect(get(m.removedNotice)).toBe(m.REMOVED_NOTICE);
  });

  it("stays when the removal puts back the seat session saved behind a guest's", async () => {
    const m = await load();
    const mine = joined("g9");
    mine.principal.user_id = "11111111-1111-4111-8111-111111111111";
    m.setSession(mine);
    m.setSession(liveSession()); // a ticket for a seat with no account
    answer = new Response(
      JSON.stringify({ token: "back", expires_at: mine.expiresAt, principal: mine.principal }),
      { status: 200 },
    );
    m.removedNotice.set(m.REMOVED_NOTICE);
    m.dropDeadSession(m.currentSession(), m.REMOVED_NOTICE);
    await vi.waitFor(() => expect(m.currentSession()?.token).toBe("back"));
    expect(get(m.removedNotice)).toBe(m.REMOVED_NOTICE);
  });
});
