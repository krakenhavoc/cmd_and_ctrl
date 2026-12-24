// #7657: a browser runs a hidden tab's timers late: Chrome once a minute
// after five minutes hidden, a phone not at all while the page is frozen.
// The draft socket's heartbeat must not read that lateness as a dead
// server, because the server picks for a seat with no socket ten seconds
// into the pick (draft.AwayGrace). It must still notice a dead one.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  DRAFT_HEARTBEAT_INTERVAL_MS,
  DRAFT_HEARTBEAT_TIMEOUT_MS,
  DraftSocket,
  type DraftSocketStatus,
} from "./draftSocket";
import { RECONNECT_CAP_MS } from "./ws";

class FakeSocket {
  static opened: FakeSocket[] = [];
  readyState = 1;
  /** False is a server that died without closing the connection. */
  answers = true;
  pings = 0;
  closeCode: number | null = null;
  private onMessage: ((ev: unknown) => void) | null = null;
  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }
  addEventListener(type: string, fn: (ev: never) => void): void {
    if (type === "message") this.onMessage = fn as (ev: unknown) => void;
  }
  removeEventListener(type: string): void {
    if (type === "message") this.onMessage = null;
  }
  send(data: string): void {
    const f = JSON.parse(data) as { kind: string; id: string };
    if (f.kind !== "ping") return;
    this.pings++;
    if (this.answers) this.frame("pong", { msg: "heartbeat" }, f.id);
  }
  close(code = 1000): void {
    this.readyState = 3;
    this.closeCode = code;
  }
  frame(kind: string, payload: unknown, id = "srv"): void {
    this.onMessage?.({ data: JSON.stringify({ v: 0, kind, id, payload }) });
  }
}

const last = (): FakeSocket => FakeSocket.opened[FakeSocket.opened.length - 1];

let sock: DraftSocket;
let statuses: DraftSocketStatus[];

function dial(): FakeSocket {
  sock.connect();
  last().frame("draft", { seq: 1 });
  return last();
}

/** The clock moves `ms`, and the heartbeat timer runs once in it. */
function lateBeat(ms: number): void {
  vi.setSystemTime(Date.now() + ms - DRAFT_HEARTBEAT_INTERVAL_MS);
  vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS);
}

beforeEach(() => {
  vi.useFakeTimers();
  FakeSocket.opened = [];
  statuses = [];
  sock = new DraftSocket({
    url: "wss://c2.example/draft/d1/ws",
    onView: () => {},
    onStatus: (s) => statuses.push(s),
    onError: () => {},
    socket: FakeSocket as never,
    rand: () => 0,
  });
});
afterEach(() => {
  sock.disconnect();
  vi.useRealTimers();
});

describe("#7657: the draft heartbeat in a tab whose timers run late", () => {
  it("keeps a healthy socket when the timer runs once a minute", () => {
    const s = dial();
    for (let i = 0; i < 5; i++) lateBeat(60_000);
    expect(s.closeCode).toBeNull();
    expect(statuses).toEqual(["connected"]);
    expect(s.pings).toBe(5);
  });

  it("still notices a dead server when the timer runs once a minute", () => {
    const s = dial();
    s.answers = false;
    lateBeat(60_000);
    lateBeat(60_000);
    expect(s.closeCode).toBeNull();
    lateBeat(60_000);
    expect(s.closeCode).toBe(4002);
    expect(statuses).toEqual(["connected", "reconnecting"]);
  });

  it("keeps a live socket on the first beat after a long freeze", () => {
    const s = dial();
    // Frozen with a ping out: its pong waits until the page runs again,
    // and a beat may run before it.
    s.answers = false;
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS);
    lateBeat(10 * 60_000);
    expect(s.closeCode).toBeNull();
    s.answers = true;
    s.frame("pong", { msg: "heartbeat" });
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS * 5);
    expect(s.closeCode).toBeNull();
    expect(statuses).toEqual(["connected"]);
  });

  it("drops a socket that died during a freeze within the usual time", () => {
    const s = dial();
    s.answers = false;
    lateBeat(10 * 60_000);
    expect(s.closeCode).toBeNull();
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_TIMEOUT_MS);
    expect(s.closeCode).toBe(4002);
  });

  it("notices a dead server in a visible tab on the third beat", () => {
    const s = dial();
    s.answers = false;
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS * 3 - 1);
    expect(s.closeCode).toBeNull();
    vi.advanceTimersByTime(1);
    expect(s.closeCode).toBe(4002);
  });

  it("gives up on a dial that never opens", () => {
    sock.connect();
    const s = last();
    s.readyState = 0;
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS * 3);
    expect(s.closeCode).toBe(4002);
    expect(s.pings).toBe(0);
  });

  it("starts a redialled socket's count again", () => {
    const first = dial();
    first.answers = false;
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS * 3);
    expect(first.closeCode).toBe(4002);
    while (last() === first) vi.advanceTimersByTime(50);
    const second = last();
    second.answers = false;
    vi.advanceTimersByTime(DRAFT_HEARTBEAT_INTERVAL_MS * 2);
    expect(second.closeCode).toBeNull();
    second.answers = true;
    second.frame("draft", { seq: 2 });
    vi.advanceTimersByTime(RECONNECT_CAP_MS);
    expect(second.closeCode).toBeNull();
    expect(FakeSocket.opened).toHaveLength(2);
  });
});
