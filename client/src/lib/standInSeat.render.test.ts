// @vitest-environment jsdom
//
// ADR 0177 §6: while a bot stands in for the viewer's seat the bot
// plays it, and the server refuses the seat's own actions until Take it
// back. So the table must not pass priority for the viewer, say it did,
// or put "Your turn" on a background tab.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./components/board/Board.svelte", async () => ({
  default: (await import("./test/BoardStub.svelte")).default,
}));

import { PROTOCOL_VERSION, type GameView } from "./protocol";
import { session } from "./session";
import { dockTestView } from "./test/dockView";
import { cleanup, flushSync, render } from "./test/render.svelte";

const Game = await import("../routes/Game.svelte").then((m) => m.default);

class FakeSocket {
  static readonly OPEN = 1;
  static last: FakeSocket | null = null;
  readyState = FakeSocket.OPEN;
  sent: string[] = [];
  private listeners: Record<string, ((ev: unknown) => void)[]> = {};
  constructor(readonly url: string) {
    FakeSocket.last = this;
  }
  addEventListener(type: string, fn: (ev: unknown) => void): void {
    (this.listeners[type] ??= []).push(fn);
  }
  removeEventListener(): void {}
  send(data: string): void {
    this.sent.push(data);
  }
  close(): void {}
  emit(type: string, ev: unknown): void {
    for (const fn of this.listeners[type] ?? []) fn(ev);
  }
}

// The viewer holds priority in an upkeep with nothing to respond to: the
// window auto-pass passes.
function upkeep(standIn: boolean): GameView {
  const v = dockTestView({
    turn: {
      seq: 1,
      number: 1,
      active_seat: 1,
      priority_holder: 0,
      phase: "beginning",
      step: "upkeep",
    } as GameView["turn"],
  });
  if (standIn) v.seats[0].stand_in = { tier: "heuristic", since: "2026-12-27T14:00:00Z" };
  return v;
}

function frame(seq: number, game: GameView): void {
  FakeSocket.last!.emit("message", {
    data: JSON.stringify({
      v: PROTOCOL_VERSION,
      kind: "snapshot",
      id: `f${seq}`,
      payload: { seq, game },
    }),
  });
  flushSync();
}

const passes = () =>
  FakeSocket.last!.sent.filter((s) => JSON.parse(s).payload?.type === "pass_priority").length;

beforeEach(() => {
  vi.stubGlobal("WebSocket", FakeSocket);
  vi.stubGlobal("fetch", () => Promise.reject(new Error("no network in this test")));
  class Observer {
    observe(): void {}
    unobserve(): void {}
    disconnect(): void {}
  }
  vi.stubGlobal("ResizeObserver", Observer);
  vi.stubGlobal("IntersectionObserver", Observer);
  vi.stubGlobal("matchMedia", (q: string) => ({
    matches: false,
    media: q,
    addEventListener() {},
    removeEventListener() {},
  }));
  HTMLMediaElement.prototype.play = () => Promise.resolve();
  session.set({
    token: "t",
    expiresAt: new Date(Date.now() + 3_600_000).toISOString(),
    principal: { role: "player", issued_at: "", expires_at: "" },
    playerID: "me",
    gameID: "g1",
  });
});

afterEach(() => {
  cleanup();
  session.set(null);
  vi.unstubAllGlobals();
});

describe("a seat a bot is playing", () => {
  it("is not passed for, and is again once it is taken back", () => {
    const { container } = render(Game as never, { gameID: "g1" } as never);
    FakeSocket.last!.emit("open", {});
    frame(1, upkeep(true));
    expect(container.textContent).toContain("A bot has been playing your seat");
    expect(passes()).toBe(0);
    expect(container.textContent).not.toContain("Passed for you");

    frame(2, upkeep(false));
    expect(passes()).toBe(1);
  });
});
