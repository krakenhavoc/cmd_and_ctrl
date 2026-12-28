import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

import {
  CLOSE_GOING_AWAY,
  CLOSE_NORMAL,
  DEAD_SESSION_CHECK_AFTER_FAILURES,
  DIAL_GRACE_MS,
  DIAL_TIMEOUT_MS,
  GameClient,
  isTerminalClose,
  withSessionToken,
} from "./ws";
import {
  REMOVED_NOTICE,
  removedNotice,
  session,
  TABLE_ERROR_NOTICE,
  type Session,
} from "./session";
import { REWIND_NOTICE, UNANSWERED_ERROR_CODE, UNANSWERED_MESSAGE } from "./connectionBanner";
import { PROTOCOL_VERSION } from "./protocol";

// Cover for #518: a deploy must not disconnect the table permanently.
//
// `hub.Shutdown` writes close 1001 "server shutting down" to every
// client on `systemctl restart`, and ADR 0041 persists and restores the
// game across that restart — but the close handler treated 1001 and
// 1000 alike as terminal, so the client went straight to `disconnected`
// and never dialled again. The exponential-backoff ladder was dead code
// on the one path it was written for, and ws.test.ts only ever exercised
// that ladder's arithmetic, which is why the regression was invisible.
//
// 1000 must STAY terminal: hub.EvictGame sends it when the game is
// deleted, and a session revocation sends it when the credential is
// gone (ADR 0044 decisions 2 and 3). Redialling either is dialling for
// something that is not coming back.

const GAME_ID = "11111111-2222-3333-4444-555555555555";
const STALE_TOKEN = "stale-token-from-the-previous-process";
const FRESH_TOKEN = "fresh-token-minted-after-the-deploy";
const WS_URL = `wss://cmd.example/ws?game=${GAME_ID}&token=${STALE_TOKEN}&player=p-1`;

// CLOSE_ABNORMAL is what a browser reports for a connection that died
// without a close frame — a network blip, a crash, or a rejected
// upgrade. It always retried and must keep retrying.
const CLOSE_ABNORMAL = 1006;

class FakeSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  // Every socket this test file's WebSocket stand-in has constructed,
  // in dial order. The length IS the "did it redial?" assertion, and
  // the last entry's url is what the redial actually asked for.
  static opened: FakeSocket[] = [];

  readyState = FakeSocket.OPEN;
  sent: string[] = [];
  closeCode: number | null = null;
  closeReason = "";
  private listeners: Record<string, ((ev: unknown) => void)[]> = {};

  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }
  addEventListener(type: string, fn: (ev: unknown) => void): void {
    (this.listeners[type] ??= []).push(fn);
  }
  removeEventListener(): void {}
  send(data: string): void {
    this.sent.push(data);
  }
  close(code = CLOSE_NORMAL, reason = ""): void {
    this.readyState = FakeSocket.CLOSED;
    this.closeCode = code;
    this.closeReason = reason;
  }
  emit(type: string, ev: unknown): void {
    for (const fn of this.listeners[type] ?? []) fn(ev);
  }
}

function lastSocket(): FakeSocket {
  const s = FakeSocket.opened[FakeSocket.opened.length - 1];
  if (!s) throw new Error("no socket was dialled");
  return s;
}

// closeFrom delivers a server close to the live socket, the way the
// browser would: code plus the reason string the server wrote.
function closeFrom(socket: FakeSocket, code: number, reason = ""): void {
  socket.emit("close", { code, reason });
}

// connected dials and completes the handshake, leaving the client in
// the state a mid-game player is in when a deploy lands.
function connected(url = WS_URL): { client: GameClient; socket: FakeSocket } {
  const client = new GameClient(url);
  client.connect();
  const socket = lastSocket();
  socket.emit("open", {});
  return { client, socket };
}

// LADDER_MS is comfortably past the first rung of the backoff ladder
// (500ms nominal, half-jittered), so advancing by it always fires a
// scheduled reconnect and never silently proves nothing.
const LADDER_MS = 60_000;

// playerSession is a live session, expiring far enough out that
// advancing the fake clock through the reconnect ladder cannot trip
// session.ts's expiry timer and clear it mid-test.
function playerSession(token: string): Session {
  const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
  return {
    token,
    expiresAt,
    principal: {
      role: "player",
      game_id: GAME_ID,
      player_id: "p-1",
      issued_at: new Date().toISOString(),
      expires_at: expiresAt,
    },
    playerID: "p-1",
    gameID: GAME_ID,
  };
}

let realWebSocket: unknown;

beforeEach(() => {
  realWebSocket = (globalThis as Record<string, unknown>).WebSocket;
  (globalThis as Record<string, unknown>).WebSocket = FakeSocket;
  FakeSocket.opened = [];
  session.set(null);
  vi.useFakeTimers();
});

afterEach(() => {
  // Cleared before the clock is handed back, so session.ts's expiry
  // timer is cancelled on the same timer implementation that armed it.
  session.set(null);
  vi.useRealTimers();
  (globalThis as Record<string, unknown>).WebSocket = realWebSocket;
  vi.unstubAllGlobals();
});

// stubSessionCheck stands in for GET /me — the #1475 probe — answering
// every call with `status`. Mirrors myGames.test.ts's stubFetch.
function stubSessionCheck(status: number): ReturnType<typeof vi.fn> {
  const fetchMock = vi.fn(async () => ({
    ok: status >= 200 && status < 300,
    status,
    statusText: "stub",
    json: async () => ({}),
    clone() {
      return this;
    },
  }));
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

// stubSessionCheckNetworkError is the other kind of "not a definite
// answer": the fetch itself never completes, the way an offline tab
// or a timed-out request would reach authFetch.
function stubSessionCheckNetworkError(): ReturnType<typeof vi.fn> {
  const fetchMock = vi.fn(async () => {
    throw new TypeError("network error");
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

// flushMicrotasks lets the probe's fetch → authFetch → checkSessionAlive
// → GameClient's own .then() chain settle. Fake timers only replace
// timer-driven macrotasks (vi.useFakeTimers is sinon-based and never
// touches Promise scheduling), so this is plain microtask draining, not
// a timer advance — advancing the fake clock would not move it at all.
async function flushMicrotasks(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
  }
}

function stubDocument(initiallyHidden = false): { setHidden(hidden: boolean): void } {
  const target = new EventTarget();
  let hidden = initiallyHidden;
  Object.defineProperty(target, "hidden", { get: () => hidden });
  vi.stubGlobal("document", target as unknown as Document);
  return {
    setHidden(next: boolean) {
      hidden = next;
      target.dispatchEvent(new Event("visibilitychange"));
    },
  };
}

// failDialsUpTo closes the live socket, then redials-and-closes again
// until `count` consecutive failures have been recorded — the shape
// "climbs the ladder while the server is still down" above already
// established: advance past the scheduled reconnect, then fail the
// socket it opened.
function failDialsUpTo(count: number, firstSocket: FakeSocket): void {
  closeFrom(firstSocket, CLOSE_ABNORMAL);
  for (let i = 2; i <= count; i++) {
    vi.advanceTimersByTime(LADDER_MS);
    closeFrom(lastSocket(), CLOSE_ABNORMAL);
  }
}

describe("isTerminalClose", () => {
  it("is true only for 1000 — the game is gone", () => {
    expect(isTerminalClose(CLOSE_NORMAL)).toBe(true);
  });

  it("is false for 1001 — the process is restarting, the game is not gone", () => {
    expect(isTerminalClose(CLOSE_GOING_AWAY)).toBe(false);
  });

  it("is false for every abnormal close", () => {
    for (const code of [CLOSE_ABNORMAL, 1005, 1011, 1012, 1013, 4000]) {
      expect(isTerminalClose(code)).toBe(false);
    }
  });
});

// pings is what the socket sent, less the visibility frames (ADR 0162
// §2), which a stubbed document makes the client send on open and on
// every visibilitychange.
function pings(socket: FakeSocket): string[] {
  return socket.sent.filter((wire) => JSON.parse(wire).kind !== "visibility");
}

describe("#3047 — dead server heartbeat", () => {
  it("pings an idle socket and redials when no frame arrives", () => {
    const { client, socket } = connected();

    vi.advanceTimersByTime(5_000);
    expect(socket.sent.map((wire) => JSON.parse(wire).kind)).toEqual(["ping"]);

    vi.advanceTimersByTime(5_000);
    expect(socket.closeCode).toBe(4002);
    expect(socket.closeReason).toBe("heartbeat timeout");
    expect(get(client.status)).toBe("reconnecting");

    vi.advanceTimersByTime(500);
    expect(FakeSocket.opened).toHaveLength(2);
  });

  it("counts any inbound frame as liveness and avoids pings on a busy socket", () => {
    const { socket } = connected();

    // Keep activity just ahead of each five-second check. The socket
    // should stay open without spending bandwidth on heartbeat frames.
    for (let i = 0; i < 3; i++) {
      vi.advanceTimersByTime(4_999);
      socket.emit("message", { data: JSON.stringify({ kind: "activity" }) });
      vi.advanceTimersByTime(1);
    }

    expect(socket.sent).toHaveLength(0);
    expect(socket.closeCode).toBeNull();
    expect(socket.readyState).toBe(FakeSocket.OPEN);

    // Once activity stops, the last inbound frame's timestamp governs
    // the timeout: one idle ping, then the same reconnect path.
    vi.advanceTimersByTime(10_000);
    expect(socket.sent.map((wire) => JSON.parse(wire).kind)).toEqual(["ping"]);
    expect(socket.closeCode).toBe(4002);
  });

  it("pings when shown after being hidden and waits for the pong before timing out", () => {
    const doc = stubDocument();
    const { client, socket } = connected();

    doc.setHidden(true);
    vi.advanceTimersByTime(30_000);
    expect(pings(socket)).toHaveLength(0);
    expect(socket.closeCode).toBeNull();

    doc.setHidden(false);
    expect(pings(socket).map((wire) => JSON.parse(wire).kind)).toEqual(["ping"]);
    expect(socket.closeCode).toBeNull();

    const replyToHeartbeat = () => {
      socket.emit("message", {
        data: JSON.stringify({
          v: PROTOCOL_VERSION,
          kind: "pong",
          id: "heartbeat-pong",
          payload: { msg: "heartbeat", server_time: new Date().toISOString() },
        }),
      });
    };
    replyToHeartbeat();
    vi.advanceTimersByTime(5_000);
    expect(pings(socket)).toHaveLength(2);
    replyToHeartbeat();
    vi.advanceTimersByTime(5_000);
    expect(pings(socket)).toHaveLength(3);
    replyToHeartbeat();
    vi.advanceTimersByTime(5_000);
    replyToHeartbeat();

    expect(socket.closeCode).toBeNull();
    expect(socket.readyState).toBe(FakeSocket.OPEN);
    expect(get(client.status)).toBe("connected");
  });

  it("a pong answering a heartbeat ping keeps the socket open past the timeout", () => {
    const { client, socket } = connected();

    vi.advanceTimersByTime(5_000);
    expect(socket.sent.map((wire) => JSON.parse(wire).kind)).toEqual(["ping"]);
    const pingId = JSON.parse(socket.sent[0]).id;
    socket.emit("message", {
      data: JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "pong",
        id: pingId,
        payload: { msg: "heartbeat", server_time: new Date().toISOString() },
      }),
    });

    // Well past the 10s timeout measured from the ping: the pong counts as
    // inbound liveness, so the socket must stay open.
    vi.advanceTimersByTime(9_000);
    expect(socket.closeCode).toBeNull();
    expect(socket.readyState).toBe(FakeSocket.OPEN);
    expect(get(client.status)).toBe("connected");
  });

  it("never drops a quiet socket it has not pinged, however the timer lands", () => {
    const { socket } = connected();
    const pong = () => socket.emit("message", { data: JSON.stringify({ kind: "activity" }) });

    // A frame just after the connection opens: the first beat is a hair
    // under the interval, so it sends nothing.
    vi.advanceTimersByTime(2);
    pong();
    vi.advanceTimersByTime(4_998);
    expect(pings(socket)).toHaveLength(0);
    // The second runs a few milliseconds late, ten seconds after the frame.
    vi.setSystemTime(Date.now() + 5);
    vi.advanceTimersByTime(5_000);
    expect(socket.closeCode).toBeNull();
    expect(pings(socket)).toHaveLength(1);

    // The server is gone: the unanswered ping still ends it a beat later.
    vi.advanceTimersByTime(5_000);
    expect(socket.closeCode).toBe(4002);
  });

  it("gives the pong another beat when a busy page held the heartbeat up", () => {
    const { socket } = connected();
    vi.advanceTimersByTime(5_000);
    expect(pings(socket)).toHaveLength(1);

    // The page was blocked for three seconds, and the pong is still in the queue.
    vi.setSystemTime(Date.now() + 3_000);
    vi.advanceTimersByTime(5_000);
    expect(socket.closeCode).toBeNull();
    socket.emit("message", { data: JSON.stringify({ kind: "activity" }) });
    vi.advanceTimersByTime(5_000);
    expect(socket.closeCode).toBeNull();

    // With no pong at all it is dropped on the next beat that is on time.
    vi.advanceTimersByTime(10_000);
    expect(socket.closeCode).toBe(4002);
  });

  it("keeps heartbeat ping and pong traffic out of the protocol log", () => {
    const { client, socket } = connected();

    vi.advanceTimersByTime(5_000);
    socket.emit("message", {
      data: JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "pong",
        id: "heartbeat-pong",
        payload: { msg: "heartbeat", server_time: new Date().toISOString() },
      }),
    });

    const texts = get(client.log).map((entry) => entry.text);
    expect(texts.some((text) => text.includes('msg="heartbeat"'))).toBe(false);
    expect(texts.some((text) => text.startsWith("pong "))).toBe(false);
  });
});

describe("#518 — close 1001 from a deploy schedules a reconnect", () => {
  it("goes to reconnecting and redials after the backoff", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_GOING_AWAY, "server shutting down");

    expect(get(client.status)).toBe("reconnecting");
    expect(FakeSocket.opened).toHaveLength(1);

    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(2);
    expect(lastSocket()).not.toBe(socket);
  });

  it("comes back connected when the restarted server answers", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_GOING_AWAY, "server shutting down");
    vi.advanceTimersByTime(LADDER_MS);

    lastSocket().emit("open", {});
    expect(get(client.status)).toBe("connected");
    expect(get(client.reconnectAttempt)).toBe(0);
  });

  it("climbs the ladder while the server is still down", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_GOING_AWAY, "server shutting down");
    expect(get(client.reconnectAttempt)).toBe(1);

    for (let i = 2; i <= 4; i++) {
      vi.advanceTimersByTime(LADDER_MS);
      closeFrom(lastSocket(), CLOSE_ABNORMAL);
      expect(get(client.reconnectAttempt)).toBe(i);
    }
    expect(get(client.status)).toBe("reconnecting");
    expect(FakeSocket.opened).toHaveLength(4);
  });

  it("names the close code in the protocol log", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_GOING_AWAY, "server shutting down");

    const texts = get(client.log).map((e) => e.text);
    expect(
      texts.some((t) => t.includes("socket closed (1001")),
      `log was: ${texts.join(" | ")}`,
    ).toBe(true);
  });
});

describe("#518 — close 1000 stays terminal", () => {
  it("goes to disconnected and never redials", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_NORMAL, "game deleted");

    expect(get(client.status)).toBe("disconnected");
    expect(get(client.reconnectAttempt)).toBe(0);

    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(1);
    expect(get(client.status)).toBe("disconnected");
  });

  it("is terminal for a revoked session too (ADR 0044 decision 3)", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_NORMAL, "session revoked");

    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(1);
    expect(get(client.status)).toBe("session_ended");
  });
});

describe('#2785 — close 1000 "removed from table"', () => {
  it("is terminal and raises the removed notice", () => {
    removedNotice.set("");
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_NORMAL, "removed from table");

    expect(get(removedNotice)).toBe(REMOVED_NOTICE);
    expect(get(client.status)).toBe("removed");
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(1);
  });

  it("is not raised by any other terminal close", () => {
    removedNotice.set("");
    const { socket } = connected();
    closeFrom(socket, CLOSE_NORMAL, "game deleted");
    expect(get(removedNotice)).toBe("");
  });
});

describe("ADR 0244 — close 1000 after a server error at the table", () => {
  it("is terminal and says the table is saved", () => {
    removedNotice.set("");
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_NORMAL, "table closed after a server error");

    expect(get(removedNotice)).toBe(TABLE_ERROR_NOTICE);
    expect(get(client.status)).toBe("table_missing");
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(1);
    removedNotice.set("");
  });
});

describe("#518 — an abnormal close behaves as it always did", () => {
  it("retries after 1006", () => {
    const { client, socket } = connected();
    closeFrom(socket, CLOSE_ABNORMAL);

    expect(get(client.status)).toBe("reconnecting");
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(2);
  });

  it("a deliberate disconnect() still retries nothing", () => {
    const { client } = connected();
    client.disconnect();

    expect(get(client.status)).toBe("disconnected");
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(1);
  });
});

describe("withSessionToken", () => {
  it("replaces a stale token with the one held now", () => {
    const url = withSessionToken(WS_URL, FRESH_TOKEN);
    expect(new URL(url).searchParams.get("token")).toBe(FRESH_TOKEN);
    expect(url).not.toContain(STALE_TOKEN);
  });

  it("keeps every other parameter, including the seat", () => {
    const params = new URL(withSessionToken(WS_URL, FRESH_TOKEN)).searchParams;
    expect(params.get("game")).toBe(GAME_ID);
    expect(params.get("player")).toBe("p-1");
  });

  it("returns the URL verbatim when the token already matches", () => {
    expect(withSessionToken(WS_URL, STALE_TOKEN)).toBe(WS_URL);
  });

  it("leaves a tokenless URL alone when there is no session", () => {
    const spectator = `wss://cmd.example/ws?game=${GAME_ID}`;
    expect(withSessionToken(spectator, null)).toBe(spectator);
    expect(withSessionToken(spectator, undefined)).toBe(spectator);
    expect(withSessionToken(spectator, "")).toBe(spectator);
  });

  it("adds the token to a URL that was built without one", () => {
    const url = withSessionToken(`wss://cmd.example/ws?game=${GAME_ID}`, FRESH_TOKEN);
    expect(new URL(url).searchParams.get("token")).toBe(FRESH_TOKEN);
  });

  it("returns an unparseable URL untouched rather than mangling it", () => {
    expect(withSessionToken("not a url", FRESH_TOKEN)).toBe("not a url");
  });
});

describe("#518 — the dial reads the session store, not the mount-time URL", () => {
  it("redials with a token refreshed after the URL was captured", () => {
    session.set(playerSession(STALE_TOKEN));
    const { socket } = connected();
    expect(socket.url).toBe(WS_URL);

    // The deploy lands, and the session is re-minted somewhere else —
    // another tab, a refresh, #517's durable credential. The captured
    // URL still carries the old one.
    session.set(playerSession(FRESH_TOKEN));
    closeFrom(socket, CLOSE_GOING_AWAY, "server shutting down");
    vi.advanceTimersByTime(LADDER_MS);

    expect(FakeSocket.opened).toHaveLength(2);
    expect(new URL(lastSocket().url).searchParams.get("token")).toBe(FRESH_TOKEN);
  });

  it("dials the captured URL unchanged when no session is stored", () => {
    connected();
    expect(lastSocket().url).toBe(WS_URL);
  });
});

describe("#1475 — the dead-session probe after repeated failed dials", () => {
  it("stops the ladder and reaches session_ended on a definite 401", async () => {
    session.set(playerSession(FRESH_TOKEN));
    const fetchMock = stubSessionCheck(401);
    const { client, socket } = connected();

    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES, socket);
    expect(get(client.reconnectAttempt)).toBe(DEAD_SESSION_CHECK_AFTER_FAILURES);
    // The probe fires alongside the ladder, not instead of it — a
    // reconnect is already scheduled at this point.
    expect(get(client.status)).toBe("reconnecting");
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0]).toBe("/me");

    await flushMicrotasks();
    expect(get(client.status)).toBe("session_ended");

    // And it stays stopped — no further dials, however long we wait.
    const dialsSoFar = FakeSocket.opened.length;
    vi.advanceTimersByTime(LADDER_MS * 8);
    expect(FakeSocket.opened).toHaveLength(dialsSoFar);
    expect(get(client.status)).toBe("session_ended");
  });

  it("keeps the normal ladder on a 503 — a server that is only restarting", async () => {
    session.set(playerSession(FRESH_TOKEN));
    const fetchMock = stubSessionCheck(503);
    const { client, socket } = connected();

    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES, socket);
    await flushMicrotasks();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(get(client.status)).toBe("reconnecting");

    // The ladder keeps climbing past the threshold instead of stopping.
    vi.advanceTimersByTime(LADDER_MS);
    closeFrom(lastSocket(), CLOSE_ABNORMAL);
    expect(get(client.reconnectAttempt)).toBe(DEAD_SESSION_CHECK_AFTER_FAILURES + 1);
    expect(get(client.status)).not.toBe("session_ended");
  });

  it("keeps the normal ladder on a network error, and never lands on session_ended", async () => {
    session.set(playerSession(FRESH_TOKEN));
    const fetchMock = stubSessionCheckNetworkError();
    const { client, socket } = connected();

    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES + 2, socket);
    await flushMicrotasks();

    // One probe per failure streak, not one per failure past the
    // threshold — and its "unknown" answer never stops the ladder.
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(get(client.status)).toBe("reconnecting");
    expect(get(client.status)).not.toBe("session_ended");

    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened.length).toBeGreaterThan(DEAD_SESSION_CHECK_AFTER_FAILURES + 2);
  });

  it("reconnects with no session check at all once the server comes back first", async () => {
    session.set(playerSession(FRESH_TOKEN));
    const fetchMock = stubSessionCheck(401);
    const { client, socket } = connected();

    // One short of the threshold, then the server answers again.
    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES - 1, socket);
    vi.advanceTimersByTime(LADDER_MS);
    lastSocket().emit("open", {});
    await flushMicrotasks();

    expect(fetchMock).not.toHaveBeenCalled();
    expect(get(client.status)).toBe("connected");
    expect(get(client.reconnectAttempt)).toBe(0);

    // The counter really did reset: another run of failures needs the
    // full threshold again before anything is probed.
    closeFrom(lastSocket(), CLOSE_ABNORMAL);
    expect(get(client.reconnectAttempt)).toBe(1);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("asks again after an unknown answer, and stops once the server says 401 (#8778)", async () => {
    session.set(playerSession(FRESH_TOKEN));
    // The server is still down when the first question goes out.
    stubSessionCheckNetworkError();
    const { client, socket } = connected();
    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES, socket);
    await flushMicrotasks();
    expect(get(client.status)).toBe("reconnecting");

    // It comes back and does not know this session.
    stubSessionCheck(401);
    vi.advanceTimersByTime(LADDER_MS);
    closeFrom(lastSocket(), CLOSE_ABNORMAL);
    await flushMicrotasks();
    expect(get(client.status)).toBe("session_ended");
  });

  it("probes again on a fresh run of failures after recovering", async () => {
    session.set(playerSession(FRESH_TOKEN));
    const fetchMock = stubSessionCheck(503);
    const { client, socket } = connected();

    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES, socket);
    await flushMicrotasks();
    expect(fetchMock).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(LADDER_MS);
    lastSocket().emit("open", {});
    expect(get(client.status)).toBe("connected");

    failDialsUpTo(DEAD_SESSION_CHECK_AFTER_FAILURES, lastSocket());
    await flushMicrotasks();
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(get(client.status)).not.toBe("session_ended");
  });
});

// hangingDial drops a live connection and lets the ladder dial again on
// a network that answers nothing: the new socket stays CONNECTING.
function hangingDial(): { client: GameClient; hung: FakeSocket } {
  const { client, socket } = connected();
  closeFrom(socket, CLOSE_ABNORMAL);
  vi.advanceTimersByTime(500);
  const hung = lastSocket();
  expect(hung).not.toBe(socket);
  hung.readyState = FakeSocket.CONNECTING;
  return { client, hung };
}

describe("#8776: a dial that never opens", () => {
  it("is given up on, and the ladder goes on", () => {
    const { client, hung } = hangingDial();
    const dials = FakeSocket.opened.length;
    vi.advanceTimersByTime(DIAL_TIMEOUT_MS);
    expect(hung.readyState).toBe(FakeSocket.CLOSED);
    expect(get(client.status)).toBe("reconnecting");
    vi.advanceTimersByTime(1_000);
    expect(FakeSocket.opened).toHaveLength(dials + 1);
    lastSocket().emit("open", {});
    expect(get(client.status)).toBe("connected");
    // The abandoned socket's own close event changes nothing.
    closeFrom(hung, CLOSE_ABNORMAL);
    expect(get(client.status)).toBe("connected");
  });

  it("is replaced by Try now, but not while it is fresh", () => {
    const { client, hung } = hangingDial();
    const dials = FakeSocket.opened.length;
    client.retryNow();
    expect(FakeSocket.opened).toHaveLength(dials);
    vi.advanceTimersByTime(DIAL_GRACE_MS);
    client.retryNow();
    expect(hung.readyState).toBe(FakeSocket.CLOSED);
    expect(FakeSocket.opened).toHaveLength(dials + 1);
  });

  it("does nothing after a deliberate disconnect", () => {
    const { client } = hangingDial();
    client.disconnect();
    const dials = FakeSocket.opened.length;
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(dials);
    expect(get(client.status)).toBe("disconnected");
  });
});

describe("#8777: coming back retries at once", () => {
  it("dials when the tab is shown, not when it is hidden", () => {
    const doc = stubDocument();
    const { client, socket } = connected();
    failDialsUpTo(8, socket); // the next wait is at least 15 s
    const dials = FakeSocket.opened.length;
    doc.setHidden(true);
    expect(FakeSocket.opened).toHaveLength(dials);
    doc.setHidden(false);
    expect(FakeSocket.opened).toHaveLength(dials + 1);
    lastSocket().emit("open", {});
    expect(get(client.status)).toBe("connected");
    // The wait it cut short does not dial a second time.
    client.disconnect();
    vi.advanceTimersByTime(LADDER_MS);
    expect(FakeSocket.opened).toHaveLength(dials + 1);
  });

  it("dials when the network comes back, and leaves an open socket alone", () => {
    const win = new EventTarget();
    vi.stubGlobal("window", win);
    const { client, socket } = connected();
    win.dispatchEvent(new Event("online"));
    expect(FakeSocket.opened).toHaveLength(1);
    failDialsUpTo(8, socket);
    const dials = FakeSocket.opened.length;
    win.dispatchEvent(new Event("online"));
    expect(FakeSocket.opened).toHaveLength(dials + 1);
    client.disconnect();
    win.dispatchEvent(new Event("online"));
    expect(FakeSocket.opened).toHaveLength(dials + 1);
  });
});

describe("#8774: a pass names the snapshot it was decided on", () => {
  it("sends if_seq only when it is given", () => {
    const { client, socket } = connected();
    client.sendAction("pass_priority", undefined, undefined, "why", 41);
    client.sendAction("pass_priority");
    const payloads = socket.sent.map((w) => JSON.parse(w).payload);
    expect(payloads[0]).toEqual({ type: "pass_priority", if_seq: 41 });
    expect(payloads[1]).toEqual({ type: "pass_priority" });
  });
});

describe("an action the socket died with", () => {
  const snap = (seq: number, generation = 1): { data: string } => ({
    data: JSON.stringify({
      v: PROTOCOL_VERSION,
      kind: "snapshot",
      id: "s",
      payload: { seq, generation, game: minimalView(1) },
    }),
  });
  const reply = (kind: string, id: string, payload: unknown): { data: string } => ({
    data: JSON.stringify({ v: PROTOCOL_VERSION, kind, id, payload }),
  });
  // seated is a client with a board on screen, at seq 7.
  function seated(): { client: GameClient; socket: FakeSocket } {
    const c = connected();
    c.socket.emit("message", snap(7));
    return c;
  }
  function reconnect(socket: FakeSocket): FakeSocket {
    closeFrom(socket, CLOSE_ABNORMAL);
    vi.advanceTimersByTime(1_000);
    const next = lastSocket();
    expect(next).not.toBe(socket);
    next.emit("open", {});
    return next;
  }

  it("is named with the first snapshot after the reconnect, and the player is told", () => {
    const { client, socket } = seated();
    const id = client.sendAction("draw_card")!;
    const next = reconnect(socket);
    expect(get(client.droppedFrames)).toBeNull();
    expect(client.awaitingAnswer(id)).toBe(true);
    next.emit("message", snap(7));
    expect([...get(client.droppedFrames)!]).toEqual([id]);
    expect(client.awaitingAnswer(id)).toBe(false);
    expect(get(client.lastError)).toMatchObject({
      code: UNANSWERED_ERROR_CODE,
      message: UNANSWERED_MESSAGE,
      replyTo: id,
    });
    client.disconnect();
  });

  it("says nothing about one the server acked or refused", () => {
    const { client, socket } = seated();
    const acked = client.sendAction("draw_card")!;
    const refused = client.sendAction("cast_spell")!;
    socket.emit("message", snap(8));
    socket.emit("message", reply("ack", acked, { seq: 8, generation: 1 }));
    socket.emit("message", reply("error", refused, { code: "bad_request", message: "no" }));
    client.lastError.set(null);
    reconnect(socket).emit("message", snap(8));
    expect(get(client.droppedFrames)!.size).toBe(0);
    expect(get(client.lastError)).toBeNull();
    client.disconnect();
  });

  it("names what the client sends again by itself without telling the player", () => {
    const { client, socket } = seated();
    const pass = client.sendAction("pass_priority", "p-1", undefined, "why", 7)!;
    const pref = client.sendAction("set_auto_answers", "p-1", { rules: [] })!;
    const deck = client.sendAction("set_match_deck", "p-1", { main: [] })!;
    const first = client.sendAction("choose_play_first", "p-1", { play_first: false })!;
    reconnect(socket).emit("message", snap(7));
    expect([...get(client.droppedFrames)!]).toEqual([pass, pref, deck, first]);
    expect(get(client.lastError)).toBeNull();
    client.disconnect();
  });

  it("keeps it through a socket that dropped before its first snapshot", () => {
    const { client, socket } = seated();
    const id = client.sendAction("draw_card")!;
    const second = reconnect(socket);
    closeFrom(second, CLOSE_ABNORMAL);
    vi.advanceTimersByTime(2_000);
    lastSocket().emit("open", {});
    lastSocket().emit("message", snap(7));
    expect([...get(client.droppedFrames)!]).toEqual([id]);
    client.disconnect();
  });
});

// minimalView is just enough of a GameView for the "did it get
// rendered" checks below to read something back — the shape of the
// board is not what #523 is about. Untyped on purpose (mirrors
// ws.freeze.test.ts's viewAt): these frames are JSON.stringify'd, not
// assigned as a GameView, so nothing here needs to satisfy that
// interface.
function minimalView(turnNumber: number): unknown {
  return {
    id: "g",
    state: "active",
    seats: [],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { number: turnNumber, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    mulligans_open: false,
  };
}

// snapshotFrame builds the raw JSON text of a Kind == "snapshot"
// frame carrying the given seq/generation, the same shape the server
// actually sends (protocol.SnapshotPayload).
function snapshotFrame(seq: number, generation: number): string {
  return JSON.stringify({
    v: PROTOCOL_VERSION,
    kind: "snapshot",
    id: "frame-" + seq + "-" + generation,
    payload: { seq, generation, game: minimalView(seq) },
  });
}

// #523 / ADR 0044 decision 5, and the 2026-09-24 owner decision on
// #515 (decision 3): the restore generation on the snapshot frame is
// what lets the client tell a genuine server-restart rewind apart
// from an ordinary dropped or out-of-order frame, and what gates the
// "table was restored" toast so it fires only when the table actually
// moved backwards.
describe("#523 — restore generation", () => {
  it("accepts a lower seq under a NEW generation, discards tracking, and fires the toast", () => {
    const { client, socket } = connected();

    socket.emit("message", { data: snapshotFrame(50, 1) });
    expect(get(client.lastSeq)).toBe(50);
    expect(get(client.rewindNotice)).toBeNull();

    // The server restarted and rewound: same room, new generation,
    // lower seq than what this client already rendered.
    socket.emit("message", { data: snapshotFrame(20, 2) });

    expect(get(client.lastSeq)).toBe(20);
    expect((get(client.snapshot) as { turn: { number: number } }).turn.number).toBe(20);
    const notice = get(client.rewindNotice);
    expect(notice).not.toBeNull();
    expect(notice?.message).toBe(REWIND_NOTICE);
  });

  it("discards tracking on a generation change with the SAME seq and shows no toast", () => {
    const { client, socket } = connected();

    socket.emit("message", { data: snapshotFrame(50, 1) });
    socket.emit("message", { data: snapshotFrame(50, 2) });

    expect(get(client.lastSeq)).toBe(50);
    expect(get(client.rewindNotice)).toBeNull();
  });

  it("does not fire the toast when a generation change lands at a HIGHER seq", () => {
    const { client, socket } = connected();

    socket.emit("message", { data: snapshotFrame(50, 1) });
    socket.emit("message", { data: snapshotFrame(75, 2) });

    expect(get(client.lastSeq)).toBe(75);
    expect(get(client.rewindNotice)).toBeNull();
  });

  it("fires the toast when others have played past the seq this client held", () => {
    const { client, socket } = connected();
    const frame = (seq: number, generation: number, restored_seq: number) =>
      JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "snapshot",
        id: "frame-" + seq,
        payload: { seq, generation, restored_seq, game: minimalView(seq) },
      });

    // Held 50; the server came back at 45 and is at 60 by now.
    socket.emit("message", { data: snapshotFrame(50, 1) });
    socket.emit("message", { data: frame(60, 2, 45) });
    expect(get(client.lastSeq)).toBe(60);
    expect(get(client.rewindNotice)?.message).toBe(REWIND_NOTICE);

    // Came back at exactly what this client had: nothing was lost.
    client.rewindNotice.set(null);
    socket.emit("message", { data: frame(70, 3, 60) });
    expect(get(client.rewindNotice)).toBeNull();
  });

  it("still ignores a lower seq within an UNCHANGED generation (today's guard)", () => {
    const { client, socket } = connected();

    socket.emit("message", { data: snapshotFrame(50, 1) });
    socket.emit("message", { data: snapshotFrame(20, 1) });

    // The stale frame is dropped: lastSeq stays at the higher value,
    // and no rewind toast fires — this was never a rewind.
    expect(get(client.lastSeq)).toBe(50);
    expect(get(client.rewindNotice)).toBeNull();
  });

  it("does not treat the very first snapshot on a connection as a rewind", () => {
    const { client, socket } = connected();

    // The first frame ever, at a non-zero generation (a client
    // dialling a table that has already been restored once). Nothing
    // to compare against, so no toast.
    socket.emit("message", { data: snapshotFrame(5, 3) });

    expect(get(client.lastSeq)).toBe(5);
    expect(get(client.rewindNotice)).toBeNull();
  });

  it("does not reset the seq watermark on a mere reconnect (no generation change)", () => {
    // #523: highestSeq is no longer zeroed in the socket "open"
    // handler. A reconnect at the SAME generation must still apply
    // the ordinary stale-frame guard using the watermark from before
    // the disconnect, not a freshly-reset one.
    const { client, socket } = connected();
    socket.emit("message", { data: snapshotFrame(50, 1) });

    closeFrom(socket, CLOSE_ABNORMAL);
    vi.advanceTimersByTime(LADDER_MS);
    lastSocket().emit("open", {});

    // Same generation, and a seq the client already holds: still
    // ignored, exactly as if the connection had never dropped.
    lastSocket().emit("message", { data: snapshotFrame(20, 1) });
    expect(get(client.lastSeq)).toBe(50);

    // A fresh, higher seq at the same generation is accepted as
    // normal.
    lastSocket().emit("message", { data: snapshotFrame(51, 1) });
    expect(get(client.lastSeq)).toBe(51);
  });
});

describe("ADR 0162 — the visibility frame", () => {
  const visibility = (socket: FakeSocket): boolean[] =>
    socket.sent
      .map((wire) => JSON.parse(wire))
      .filter((f) => f.kind === "visibility")
      .map((f) => f.payload.visible);

  it("says whether the tab is in front once on connect and on every change", () => {
    const doc = stubDocument();
    const { socket } = connected();
    expect(visibility(socket)).toEqual([true]);

    doc.setHidden(true);
    doc.setHidden(false);
    expect(visibility(socket)).toEqual([true, false, true]);
  });

  it("says hidden on connect when the tab opens hidden, and again after a redial", () => {
    stubDocument(true);
    const { socket } = connected();
    expect(visibility(socket)).toEqual([false]);

    closeFrom(socket, CLOSE_ABNORMAL);
    vi.advanceTimersByTime(LADDER_MS);
    const next = lastSocket();
    next.emit("open", {});
    expect(visibility(next)).toEqual([false]);
  });
});

describe("#9317: the page that passes for a seat open more than once", () => {
  const said = (socket: FakeSocket) =>
    socket.sent
      .map((wire) => JSON.parse(wire))
      .filter((f) => f.kind === "visibility")
      .map((f) => f.payload);
  const seatUse = (here: boolean) => ({
    data: JSON.stringify({ v: PROTOCOL_VERSION, kind: "seat_use", id: "", payload: { here } }),
  });

  it("passes until told otherwise, and sends nothing more for its clicks", () => {
    stubDocument();
    const { client, socket } = connected();
    expect(get(client.usedElsewhere)).toBe(false);
    expect(client.noteUse()).toBe(false);
    const frames = said(socket);
    expect(frames).toHaveLength(1);
    expect(frames[0].tab).toBeTruthy();
    // Nobody had used the page when it connected.
    expect(frames[0]).not.toHaveProperty("idle_ms");
  });

  it("stops when told, and takes over at once on a click or key", () => {
    stubDocument();
    const { client, socket } = connected();
    socket.emit("message", seatUse(false));
    expect(get(client.usedElsewhere)).toBe(true);

    expect(client.noteUse()).toBe(true);
    expect(get(client.usedElsewhere)).toBe(false);
    client.sendAction("pass_priority");
    const last = socket.sent.slice(-2).map((wire) => JSON.parse(wire));
    expect(last.map((f) => f.kind)).toEqual(["visibility", "action"]);
    expect(last[0].payload).toMatchObject({ visible: true, idle_ms: 0 });
    expect(client.noteUse()).toBe(false);
  });

  it("redials under the same name, says how long ago it was used, and starts as the one", () => {
    stubDocument();
    const { client, socket } = connected();
    socket.emit("message", { data: snapshotFrame(5, 1) });
    client.noteUse();
    vi.advanceTimersByTime(3_000);
    socket.emit("message", seatUse(false));
    closeFrom(socket, CLOSE_ABNORMAL);
    vi.advanceTimersByTime(LADDER_MS);
    const next = lastSocket();
    next.emit("open", {});
    const [frame] = said(next);
    expect(frame.tab).toBe(said(socket)[0].tab);
    expect(frame.idle_ms).toBeGreaterThanOrEqual(3_000);
    // The old answer stands until the board is live again: the server
    // sends nothing to a page that is the only one left.
    expect(get(client.usedElsewhere)).toBe(true);
    next.emit("message", { data: snapshotFrame(6, 1) });
    expect(get(client.usedElsewhere)).toBe(false);
  });

  it("gives each page its own name", () => {
    stubDocument();
    const a = said(connected().socket)[0].tab;
    expect(said(connected().socket)[0].tab).not.toBe(a);
  });
});
