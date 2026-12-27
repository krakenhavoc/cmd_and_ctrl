// #8869, #8870: what a link's page says to a browser that holds a seat.
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  boundSeat,
  checkSeat,
  isAlreadySeated,
  LOOKUP_TIMEOUT_MS,
  lookUpSeat,
  seatSituation,
  type SeatCheck,
} from "./heldSeat";
import { LobbyApiError, type Session } from "./session";

const HOUR = 3_600_000;
const USER = "11111111-1111-1111-1111-111111111111";

function seatSession(gameID: string, user?: string, ttl = HOUR): Session {
  const exp = new Date(Date.now() + ttl).toISOString();
  return {
    token: `tok-${gameID}`,
    expiresAt: exp,
    gameID,
    playerID: "p1",
    principal: {
      role: "player",
      name: "Gwen",
      game_id: gameID,
      player_id: "p1",
      user_id: user ?? "00000000-0000-0000-0000-000000000000",
      issued_at: new Date().toISOString(),
      expires_at: exp,
    },
  };
}
function as(role: Session["principal"]["role"], user?: string): Session {
  const s = seatSession("mine", user);
  return { ...s, playerID: undefined, principal: { ...s.principal, role, player_id: undefined } };
}
const held = (state: "lobby" | "active" | "ended"): SeatCheck => ({
  kind: "held",
  table: "Friday pod",
  state,
});
const found = (
  seat: SeatCheck,
  rejoin: { path: string; state: "lobby" | "active" } | null = null,
) => ({
  seat,
  rejoin,
});

function answer(status: number, body: unknown = {}) {
  const f = vi.fn(async () => new Response(JSON.stringify(body), { status }));
  vi.stubGlobal("fetch", f);
  return f;
}
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("seatSituation", () => {
  it("offers a seat at this table back, on Tables before the start and on the board after", () => {
    const s = seatSession("mine");
    expect(seatSituation(s, "mine", null)).toEqual({ kind: "checking" });
    expect(seatSituation(s, "mine", found(held("lobby")))).toEqual({
      kind: "here",
      name: "Gwen",
      href: "#/lobby",
    });
    expect(seatSituation(s, "mine", found(held("active")))).toMatchObject({
      kind: "here",
      href: "#/games/mine",
    });
    expect(seatSituation(s, "mine", found({ kind: "unknown" })).kind).toBe("here");
  });

  it("lets someone whose seat is gone join again", () => {
    expect(seatSituation(seatSession("mine"), "mine", found({ kind: "gone" })).kind).toBe("none");
  });

  it("warns a guest seated at another table, and when it can't tell", () => {
    const s = seatSession("mine");
    expect(seatSituation(s, "other", null).kind).toBe("checking");
    expect(seatSituation(s, "other", found(held("active")))).toEqual({
      kind: "elsewhere",
      name: "Gwen",
      table: "Friday pod",
      href: "#/games/mine",
    });
    expect(seatSituation(s, "other", found({ kind: "unknown" }))).toMatchObject({
      kind: "elsewhere",
      table: null,
    });
  });

  it("doesn't warn about a seat at a table that has ended or is gone", () => {
    const s = seatSession("mine");
    expect(seatSituation(s, "other", found(held("ended"))).kind).toBe("none");
    expect(seatSituation(s, "other", found({ kind: "gone" })).kind).toBe("none");
  });

  it("gives a signed-in person their seat here, and no warning about another", () => {
    const s = seatSession("mine", USER);
    expect(seatSituation(s, "other", found({ kind: "unknown" })).kind).toBe("none");
    expect(
      seatSituation(
        s,
        "other",
        found({ kind: "unknown" }, { path: "/me/games/other/session", state: "active" }),
      ),
    ).toEqual({
      kind: "rejoin",
      name: "Gwen",
      path: "/me/games/other/session",
      href: "#/games/other",
    });
  });

  it("has nothing to say to a session with no seat", () => {
    expect(seatSituation(null, "mine", null).kind).toBe("none");
    expect(seatSituation(as("spectator"), "mine", null).kind).toBe("none");
    expect(seatSituation(as("admin"), "mine", null).kind).toBe("none");
    expect(boundSeat(seatSession("mine", undefined, -1))).toBeNull();
  });
});

describe("checkSeat", () => {
  const seat = { gameID: "mine", playerID: "p1", name: "Gwen" };
  const game = { name: "Friday pod", state: "active", players: [{ player_id: "p1" }] };

  it("reads a live seat", async () => {
    answer(200, game);
    expect(await checkSeat("t", seat)).toEqual(held("active"));
  });
  it.each([
    ["a refused session", 401, {}],
    ["a deleted table", 404, {}],
    ["a closed table", 200, { ...game, archived_at: "2026-12-01T00:00:00Z" }],
    ["a table without the seat", 200, { ...game, players: [{ player_id: "p2" }] }],
  ])("reads %s as gone", async (_n, status, body) => {
    answer(status, body);
    expect(await checkSeat("t", seat)).toEqual({ kind: "gone" });
  });
  it("never reads a server error or a network failure as gone", async () => {
    answer(503);
    expect(await checkSeat("t", seat)).toEqual({ kind: "unknown" });
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
    expect(await checkSeat("t", seat)).toEqual({ kind: "unknown" });
  });
});

describe("lookUpSeat", () => {
  it("gives up on a slow server and answers unknown", async () => {
    vi.useFakeTimers();
    vi.stubGlobal("fetch", () => new Promise(() => {}));
    const p = lookUpSeat(seatSession("mine"), "other");
    await vi.advanceTimersByTimeAsync(LOOKUP_TIMEOUT_MS);
    expect((await p).seat).toEqual({ kind: "unknown" });
  });
  it("asks nothing for a browser with no session", async () => {
    const f = answer(200);
    await lookUpSeat(null, "mine");
    expect(f).not.toHaveBeenCalled();
  });
});

it("isAlreadySeated knows the server's refusal", () => {
  const msg = "you already hold a seat at this table";
  // The server is dropping the package name from its refusals (#8968).
  expect(isAlreadySeated(new LobbyApiError(409, `lobby: ${msg}`))).toBe(true);
  expect(isAlreadySeated(new LobbyApiError(409, msg))).toBe(true);
  expect(isAlreadySeated(new LobbyApiError(409, "lobby: game is full"))).toBe(false);
});
