// @vitest-environment jsdom
//
// #9320: at the table, "Passed for you: …" gives way to the reason the
// moment auto-pass stops the viewer. The wording is in passReason.test.ts
// and the dock line in autoPassNotice.render.test.ts.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./components/board/Board.svelte", async () => ({
  default: (await import("./test/BoardStub.svelte")).default,
}));

import { _resetForTests as resetHold, setHoldPriority } from "./holdPriority";
import { L } from "./labels";
import { _resetForTests as resetStops, toggleManualStop } from "./priorityStops";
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

// Another player's turn, with the viewer holding priority.
function window(step: string, over: Partial<GameView> = {}): GameView {
  return dockTestView({
    turn: {
      seq: 1,
      number: 1,
      active_seat: 1,
      priority_holder: 0,
      phase: "beginning",
      step,
    } as GameView["turn"],
    legal_moves: [{ type: "pass_priority", player: "me", kind: "pass", label: "Pass" }],
    ...over,
  });
}

// Opp's spell on the stack, and a Counterspell in the viewer's hand.
function oppSpell(): GameView {
  const v = window("precombat_main", {
    stack: { kind: "stack", count: 1, cards: [] },
    stack_items: [{ id: "s1", kind: "spell", controller: "opp", label: "Opt" }],
    legal_moves: [
      {
        type: "cast_spell",
        player: "me",
        kind: "cast",
        label: "Counterspell",
        source: "c1",
        targets_stack: true,
      },
    ],
  } as unknown as Partial<GameView>);
  v.seats[0].hand = {
    kind: "hand",
    count: 1,
    cards: [{ instance_id: "c1", name: "Counterspell" }],
  } as unknown as GameView["seats"][number]["hand"];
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
  resetHold();
  resetStops();
  session.set(null);
  vi.unstubAllGlobals();
});

const notice = (): string =>
  document
    .querySelector(`[role="dialog"][aria-label="${L.autoPassNotice}"]`)
    ?.textContent?.replace(/\s+/g, " ")
    .trim() ?? "";

describe("why auto-pass stopped (#9320)", () => {
  it("replaces the pass line with the card you can answer with", () => {
    render(Game as never, { gameID: "g1" } as never);
    FakeSocket.last!.emit("open", {});
    frame(1, window("draw"));
    expect(notice()).toContain("Passed for you: no stop set for Draw");

    frame(2, oppSpell());
    expect(notice()).toBe("Stopped: you can use Counterspell");
  });

  it("names a pin set at this step, and hold", () => {
    render(Game as never, { gameID: "g1" } as never);
    FakeSocket.last!.emit("open", {});
    frame(1, oppSpell());
    setHoldPriority(true);
    flushSync();
    expect(notice()).toBe("Stopped: hold is on");
    toggleManualStop("precombat_main");
    flushSync();
    expect(notice()).toBe("Stopped: your Main 1 pin");
  });

  it("gives no reason where another device auto-passes, until it is used here (#9317)", () => {
    render(Game as never, { gameID: "g1" } as never);
    FakeSocket.last!.emit("open", {});
    frame(1, window("precombat_main", { stack: { kind: "stack", count: 0, cards: [] } } as never));
    frame(2, oppSpell());
    expect(notice()).toBe("Stopped: you can use Counterspell");
    FakeSocket.last!.emit("message", {
      data: JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "seat_use",
        id: "u1",
        payload: { here: false },
      }),
    });
    flushSync();
    expect(notice()).toBe("");
    document.body.dispatchEvent(new Event("pointerdown", { bubbles: true }));
    flushSync();
    expect(notice()).toBe("Stopped: you switched to this device");
  });
});
