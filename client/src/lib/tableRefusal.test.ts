import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

import { GAME_CLOSED_CODE } from "./gameClosed";
import { currentSession, session, type Session } from "./session";
import { noteViewing, notedViewing } from "./tablePlace";
import { RefusedDial, askTable, standingAt, type Holder } from "./tableRefusal";

// #5082, #8860: the browser only sees a refused upgrade as a 1006, so the
// Game route asks over HTTP why. The cookie, not the tab's token, is what
// the server answers for, so the fake server below keeps one.

const HERE = "11111111-2222-3333-4444-555555555555";
const OTHER = "99999999-2222-3333-4444-555555555555";
const NIL = "00000000-0000-0000-0000-000000000000";
const UMA = "aaaaaaaa-0000-0000-0000-000000000001";
const OLA = "aaaaaaaa-0000-0000-0000-000000000002";

function holding(game: string | null, user: string | null, role?: Holder["role"]): Session {
  const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
  return {
    token: `tab-${game}-${user}`,
    expiresAt,
    principal: {
      role: role ?? (game ? "player" : "identified"),
      user_id: user ?? NIL,
      game_id: game ?? NIL,
      player_id: game ? `p-${game}` : NIL,
      issued_at: new Date().toISOString(),
      expires_at: expiresAt,
    },
    playerID: game ? `p-${game}` : undefined,
    gameID: game ?? undefined,
  };
}

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

// server answers by "METHOD /path"; anything not listed fails the fetch,
// as a server that is down does. It returns the requests it saw.
function server(routes: Record<string, () => Response>): string[] {
  const seen: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init?: RequestInit) => {
      const key = `${init?.method ?? "GET"} ${url}`;
      seen.push(key);
      const route = routes[key];
      if (!route) throw new TypeError("network error");
      return route();
    }),
  );
  return seen;
}

const open = () => json(200, { id: HERE, state: "active" });
const TABLE = `GET /games/${HERE}`;
const REJOIN = `/me/games/${HERE}/session`;

// uma is a server where the cookie is Uma's seat at OTHER and she also
// holds a seat HERE. The rejoin moves the cookie, unless `stolen`.
// `unlisted` is a practice game or a draft match: GET /me/games leaves it
// out, and the rejoin route is what says whether she has a seat.
function uma(
  opts: { stolen?: boolean; seatHere?: boolean; unlisted?: Record<string, unknown> } = {},
): string[] {
  let cookie = holding(OTHER, UMA).principal;
  return server({
    [TABLE]: () => json(200, { id: HERE, state: "active", ...opts.unlisted }),
    "GET /me": () => json(200, cookie),
    "GET /me/games": () =>
      json(200, {
        games: opts.seatHere === false || opts.unlisted ? [] : [{ id: HERE, rejoin: REJOIN }],
      }),
    [`POST ${REJOIN}`]: () => {
      if (opts.seatHere === false) return json(403, { error: "lobby: player not in this game" });
      const s = holding(HERE, UMA);
      if (!opts.stolen) cookie = s.principal;
      return json(200, {
        token: "fresh",
        expires_at: s.expiresAt,
        principal: s.principal,
        player_id: s.playerID,
        game: { id: HERE },
      });
    },
  });
}

// The shared vitest environment has no DOM storage here.
beforeEach(() => {
  session.set(null);
  const kept = new Map<string, string>();
  vi.stubGlobal("sessionStorage", {
    getItem: (k: string) => kept.get(k) ?? null,
    setItem: (k: string, v: string) => void kept.set(k, v),
    removeItem: (k: string) => void kept.delete(k),
  });
});
afterEach(() => {
  session.set(null);
  vi.unstubAllGlobals();
});

describe("askTable", () => {
  it("reads archived_at, and a 409 game_closed, as closed", async () => {
    session.set(holding(HERE, null));
    server({ [TABLE]: () => json(200, { id: HERE, archived_at: "2026-11-05T10:00:00Z" }) });
    expect(await askTable(HERE)).toBe("table_closed");
    const init = vi.mocked(fetch).mock.calls[0]?.[1];
    expect(new Headers(init?.headers).get("Authorization")).toBe(
      `Bearer ${currentSession()?.token}`,
    );
    server({ [TABLE]: () => json(409, { error: "archived", code: GAME_CLOSED_CODE }) });
    expect(await askTable(HERE)).toBe("table_closed");
  });

  it("is open for a table that is", async () => {
    server({ [TABLE]: open });
    expect(await askTable(HERE)).toBe("open");
  });

  it("is missing on the server's own 404, and for an address that is no id", async () => {
    server({ [TABLE]: () => json(404, { error: "lobby: game not found" }) });
    expect(await askTable(HERE)).toBe("table_missing");
    server({ "GET /games/nonsense": () => json(400, { error: "invalid game id" }) });
    expect(await askTable("nonsense")).toBe("table_missing");
  });

  it("knows nothing from a proxy's page, a 5xx or no answer", async () => {
    server({ [TABLE]: () => new Response("<h1>Not Found</h1>", { status: 404 }) });
    expect(await askTable(HERE)).toBe("unknown");
    server({ [TABLE]: () => json(502, { error: "bad gateway" }) });
    expect(await askTable(HERE)).toBe("unknown");
    server({});
    expect(await askTable(HERE)).toBe("unknown");
  });

  // The dead-session probe owns "sign this tab out".
  it("knows nothing from a 401 and leaves the session alone", async () => {
    session.set(holding(HERE, null));
    server({ [TABLE]: () => json(401, { error: "session expired" }) });
    expect(await askTable(HERE)).toBe("unknown");
    expect(get(session)).not.toBeNull();
  });
});

describe("standingAt", () => {
  const as = (s: Session, extra: Partial<Holder> = {}): Holder => ({ ...s.principal, ...extra });

  it("blames something else when the server would let this session in", () => {
    const seat = holding(HERE, null);
    expect(standingAt(HERE, seat, as(seat))).toBe("unknown");
    const away = holding(OTHER, UMA);
    expect(standingAt(HERE, away, as(away, { admin: true }))).toBe("unknown");
    expect(standingAt(HERE, away, as(holding(null, null, "admin")))).toBe("unknown");
  });

  it("finds no seat for a guest who never had one here", () => {
    const guest = holding(OTHER, null);
    expect(standingAt(HERE, guest, as(guest))).toBe("no_seat");
  });

  it("asks after a signed-in person's seat, from any session of theirs", () => {
    const seatless = holding(null, UMA);
    expect(standingAt(HERE, seatless, as(seatless))).toBe("ask_seat");
    expect(standingAt(HERE, holding(HERE, UMA), as(holding(OTHER, UMA)))).toBe("ask_seat");
  });

  it("calls a seat lost once the browser is somebody else's", () => {
    expect(standingAt(HERE, holding(HERE, null), as(holding(OTHER, null)))).toBe("seat_lost");
    expect(standingAt(HERE, holding(HERE, null), as(holding(HERE, UMA)))).toBe("unknown");
    // Never another person's seat, though they may hold one here.
    expect(standingAt(HERE, holding(HERE, UMA), as(holding(OTHER, OLA)))).toBe("seat_lost");
    expect(standingAt(HERE, holding(HERE, UMA), as(holding(OTHER, null)))).toBe("seat_lost");
  });
});

describe("RefusedDial", () => {
  it("takes a signed-in person's seat back", async () => {
    session.set(holding(OTHER, UMA));
    uma();
    expect(await new RefusedDial(HERE).why(true)).toBe("unknown");
    expect(currentSession()).toMatchObject({ token: "fresh", gameID: HERE });
  });

  it("does it once, then waits to be asked", async () => {
    session.set(holding(HERE, UMA));
    const seen = uma({ stolen: true });
    const rejoins = () => seen.filter((r) => r.startsWith("POST")).length;
    const dial = new RefusedDial(HERE);
    expect(await dial.why(true)).toBe("unknown");
    expect(await dial.why(true)).toBe("seat_elsewhere");
    expect(await dial.why(true)).toBe("seat_elsewhere");
    expect(rejoins()).toBe(1);
    dial.arm();
    expect(await dial.why(true)).toBe("unknown");
    expect(rejoins()).toBe(2);
  });

  it("says so when they hold no seat here", async () => {
    session.set(holding(null, UMA));
    const seen = uma({ seatHere: false });
    expect(await new RefusedDial(HERE).why(true)).toBe("no_seat");
    expect(seen.some((r) => r.startsWith("POST"))).toBe(false);
  });

  it("asks one thing of a server that is down, and tries again later", async () => {
    session.set(holding(HERE, UMA));
    const seen = server({});
    const dial = new RefusedDial(HERE);
    expect(await dial.why(true)).toBe("unknown");
    expect(seen).toEqual([TABLE]);
    server({ [TABLE]: open, "GET /me": () => json(200, holding(OTHER, UMA).principal) });
    expect(await dial.why(true)).toBe("unknown");
    uma();
    await dial.why(true);
    expect(currentSession()?.token).toBe("fresh");
  });

  it("asks only about the table after a deliberate close", async () => {
    session.set(holding(HERE, UMA));
    const seen = uma();
    expect(await new RefusedDial(HERE).why(false)).toBe("unknown");
    expect(seen).toEqual([TABLE]);
  });

  it("leaves the session alone once the player has gone", async () => {
    session.set(holding(OTHER, UMA));
    const seen = uma();
    const dial = new RefusedDial(HERE);
    dial.leave();
    await dial.why(true);
    expect(seen.some((r) => r.startsWith("POST"))).toBe(false);
  });
});

// #9239: a drop used to cost a signed-in person these seats.
describe.each([
  ["a draft match", { practice: false, draft_id: "d-1" }, { practice: false, draftID: "d-1" }],
  ["a practice game", { practice: true }, { practice: true, draftID: null }],
])("RefusedDial at %s", (_name, unlisted, seen) => {
  it("takes the seat back, once per drop, and says what the table is", async () => {
    session.set(holding(HERE, UMA));
    const asked = uma({ unlisted, stolen: true });
    const onUnlisted = vi.fn();
    const dial = new RefusedDial(HERE, onUnlisted);
    expect(await dial.why(true)).toBe("unknown");
    expect(currentSession()?.token).toBe("fresh");
    expect(onUnlisted).toHaveBeenCalledWith(seen);
    expect(await dial.why(true)).toBe("seat_elsewhere");
    expect(asked.filter((r) => r.startsWith("POST"))).toHaveLength(1);
  });

  it("still finds no seat for someone who has none", async () => {
    session.set(holding(null, UMA));
    uma({ unlisted, seatHere: false });
    expect(await new RefusedDial(HERE).why(true)).toBe("no_seat");
    expect(currentSession()?.gameID).toBeUndefined();
  });

  it("asks nothing for a guest", async () => {
    session.set(holding(HERE, null));
    const asked = server({
      [TABLE]: () => json(200, { id: HERE, ...unlisted }),
      "GET /me": () => json(200, holding(OTHER, null).principal),
    });
    expect(await new RefusedDial(HERE).why(true)).toBe("seat_lost");
    expect(asked.some((r) => r.startsWith("POST"))).toBe(false);
  });
});

// #9242: whoever had no seat is told about the way they were here.
describe("RefusedDial for someone who was only looking", () => {
  const now = (s: Session) => server({ [TABLE]: open, "GET /me": () => json(200, s.principal) });

  it("knows a watcher by the session the tab still holds", async () => {
    session.set(holding(HERE, null, "spectator"));
    now(holding(OTHER, null));
    expect(await new RefusedDial(HERE).why(true)).toBe("watch_lost");
  });

  it("knows a signed-in watcher with no seat here", async () => {
    session.set(holding(HERE, UMA, "spectator"));
    uma({ seatHere: false });
    expect(await new RefusedDial(HERE).why(true)).toBe("watch_lost");
  });

  it("knows one who came back after watching the rematch, by the tab's note", async () => {
    session.set(holding(OTHER, null, "spectator"));
    now(holding(OTHER, null, "spectator"));
    expect(await new RefusedDial(HERE).why(true)).toBe("no_seat");
    noteViewing(HERE, "watch");
    expect(await new RefusedDial(HERE).why(true)).toBe("watch_lost");
    noteViewing(HERE, null);
    expect(notedViewing(HERE)).toBeNull();
    expect(await new RefusedDial(HERE).why(true)).toBe("no_seat");
  });

  it("knows an admin whose browser is now somebody else's", async () => {
    session.set(holding(null, null, "admin"));
    now(holding(OTHER, null));
    expect(await new RefusedDial(HERE).why(true)).toBe("admin_lost");
  });

  it("still calls a player's seat a seat, whatever was noted before", async () => {
    noteViewing(HERE, "watch");
    session.set(holding(HERE, null));
    now(holding(OTHER, null));
    expect(await new RefusedDial(HERE).why(true)).toBe("seat_lost");
  });
});
