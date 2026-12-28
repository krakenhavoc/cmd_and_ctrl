// @vitest-environment jsdom
//
// autoPassNotice.render.test.ts — #3343: the dock chip "Passed for you:
// <reason>" and its one-tap Undo, mounted beside a real ActionDock. The
// Undo goes through a real GameClient over a fake socket so the test sees
// the frame that leaves: it must be the ordinary `undo` action.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

import AutoPassNotice from "./components/board/AutoPassNotice.svelte";
import { _resetForTests as resetDock, pushDockRequest } from "./dock";
import { L } from "./labels";
import {
  PASS_NOTICE_MS,
  UNMATCHED_ANSWER_PASS_REASON,
  VALUE_INSTANT_PASS_REASON,
  type PassNotice,
  type PassNoticeFacts,
} from "./passReason";
import type { PlayerView } from "./protocol";
import { GameClient } from "./ws";
import { render, click, cleanup, flushSync } from "./test/render.svelte";
import { nameOf } from "./test/dockView";
import DockHarness from "./test/DockHarness.svelte";

class FakeSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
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
  close(): void {
    this.readyState = FakeSocket.CLOSED;
  }
  emit(type: string, ev: unknown): void {
    for (const fn of this.listeners[type] ?? []) fn(ev);
  }
}

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

let realWebSocket: unknown;

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  realWebSocket = g.WebSocket;
  g.WebSocket = FakeSocket;
  FakeSocket.last = null;
  resetDock();
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  (globalThis as Record<string, unknown>).WebSocket = realWebSocket;
});

const seat = (over: Partial<PlayerView> = {}): PlayerView =>
  ({ id: "me", seat: 0, undos_remaining: 3, ...over }) as unknown as PlayerView;

const notice = (over: Partial<PassNotice> = {}): PassNotice => ({
  frame: "pass-frame",
  reason: "nothing to respond with",
  actionsSent: 1,
  ...over,
});

const facts = (over: Partial<PassNoticeFacts> = {}): PassNoticeFacts => ({
  ack: { id: "pass-frame", seq: 7 },
  lastSeq: 7,
  actionsSent: 1,
  seat: seat(),
  undoBlocked: null,
  ...over,
});

function mount(over: Record<string, unknown> = {}) {
  const client = new GameClient("ws://test/ws");
  client.connect();
  const socket = FakeSocket.last!;
  socket.emit("open", {});
  const r = render(
    DockHarness as never,
    {
      component: AutoPassNotice,
      props: {
        notice: notice(),
        facts: facts(),
        refusedFrame: null,
        live: true,
        onUndo: () => client.sendAction("undo"),
        ...over,
      },
    } as never,
  );
  return { ...r, client, socket };
}

const chip = (): HTMLElement | null =>
  document.querySelector<HTMLElement>(`[role="dialog"][aria-label="${L.autoPassNotice}"]`);
const undoButton = (): HTMLButtonElement | null =>
  [...document.querySelectorAll<HTMLButtonElement>("button")].find(
    (b) => b.getAttribute("aria-label") === L.undoAutoPass,
  ) ?? null;
const text = (el: Element | null | undefined): string =>
  el?.textContent?.replace(/\s+/g, " ").trim() ?? "";

describe("the auto-pass chip (#3343)", () => {
  it("renders 'Passed for you: <reason>' in the dock", () => {
    mount();
    expect(chip()).not.toBeNull();
    expect(text(chip())).toContain("Passed for you: nothing to respond with");
  });

  it("is read out only when the viewer held a card they could have cast", () => {
    const live = (): string | null | undefined =>
      chip()?.querySelector(".dock-question")?.getAttribute("aria-live");
    mount();
    expect(chip()).not.toBeNull();
    expect(live()).toBeNull();
    cleanup();
    mount({ notice: { ...notice(), reason: UNMATCHED_ANSWER_PASS_REASON } });
    expect(live()).toBe("polite");
    cleanup();
    mount({ notice: { ...notice(), reason: `stack hold ended, ${VALUE_INSTANT_PASS_REASON}` } });
    expect(live()).toBe("polite");
  });

  it("offers Undo, which sends the ordinary undo action and closes the chip", () => {
    const { socket } = mount();
    const btn = undoButton()!;
    expect(btn).not.toBeNull();
    expect(text(btn)).toBe("Undo");
    // The dock's own Undo ("Undo (N left)") is the one /^Undo/ counts.
    expect(nameOf(btn)).not.toMatch(/^Undo/);

    click(btn);
    flushSync();

    // (Connecting also sends a visibility frame; only actions matter.)
    const frames = socket.sent.map((s) => JSON.parse(s)).filter((f) => f.kind === "action");
    expect(frames).toHaveLength(1);
    expect(frames[0].kind).toBe("action");
    expect(frames[0].payload.type).toBe("undo");
    expect(chip()).toBeNull();
  });

  it("shows the reason alone when the existing undo would not take the pass back", () => {
    // Someone else acted after the pass: the stack's top is not ours.
    mount({ facts: facts({ undoBlocked: "the last action was not yours" }) });
    expect(text(chip())).toContain("Passed for you: nothing to respond with");
    expect(undoButton()).toBeNull();
  });

  it("drops Undo the moment the viewer acts, and gains it when the ack lands", () => {
    const r = mount({ facts: facts({ ack: null }) });
    // Sent but not yet acknowledged: no Undo yet.
    expect(undoButton()).toBeNull();
    // DockHarness hands `props` to the notice whole, so replace it whole.
    const withFacts = (f: PassNoticeFacts) =>
      r.setProps({
        props: { notice: notice(), facts: f, refusedFrame: null, live: true, onUndo: () => {} },
      } as never);
    withFacts(facts());
    flushSync();
    expect(undoButton()).not.toBeNull();
    withFacts(facts({ actionsSent: 2 }));
    flushSync();
    expect(undoButton()).toBeNull();
    expect(text(chip())).toContain("Passed for you");
  });

  it("goes away when the server refused the pass", () => {
    mount({ refusedFrame: "pass-frame" });
    expect(chip()).toBeNull();
  });

  it("goes away when the pass was taken back with the dock's own Undo (#8909)", () => {
    const r = mount();
    expect(chip()).not.toBeNull();
    r.setProps({
      props: { notice: null, facts: facts(), refusedFrame: null, live: true, onUndo: () => {} },
    } as never);
    flushSync();
    expect(chip()).toBeNull();
  });

  it("never shows over a replay frame", () => {
    mount({ live: false });
    expect(chip()).toBeNull();
  });

  it("clears itself after a few seconds", () => {
    vi.useFakeTimers();
    mount();
    expect(chip()).not.toBeNull();
    vi.advanceTimersByTime(PASS_NOTICE_MS + 50);
    flushSync();
    expect(chip()).toBeNull();
  });
});

describe("the stop line (#9320)", () => {
  // One pass: a new object would be a new one.
  const pass = notice();
  const mountStop = (over: Record<string, unknown> = {}) => mount({ notice: pass, ...over });
  const props = (over: Record<string, unknown> = {}) => ({
    props: {
      notice: pass,
      stop: "Stopped: your End step pin",
      facts: facts(),
      refusedFrame: null,
      live: true,
      onUndo: () => {},
      ...over,
    },
  });
  type Mounted = ReturnType<typeof mount>;
  const set = (r: Mounted, over: Record<string, unknown> = {}): void => {
    r.setProps(props(over) as never);
    flushSync();
  };
  const spoken = (): boolean =>
    chip()?.querySelector(".dock-question")?.getAttribute("aria-live") === "polite";

  it("takes the pass line's place at once, with no Undo", () => {
    const r = mountStop();
    expect(text(chip())).toContain("Passed for you");
    set(r);
    expect(text(chip())).toBe("Stopped: your End step pin");
    expect(undoButton()).toBeNull();
  });

  it("a stop with nothing to say still takes the pass line away, for good", () => {
    const r = mountStop();
    set(r, { stop: "" });
    expect(chip()).toBeNull();
    set(r, { stop: null });
    expect(chip()).toBeNull();
  });

  it("stays while the viewer is stopped, and goes with the stop", () => {
    vi.useFakeTimers();
    const r = mountStop({ stop: "Stopped: hold is on" });
    vi.advanceTimersByTime(PASS_NOTICE_MS * 3);
    flushSync();
    expect(text(chip())).toBe("Stopped: hold is on");
    set(r, { stop: null });
    expect(chip()).toBeNull();
  });

  it("the next automatic pass has its own line", () => {
    const r = mountStop({ stop: "Stopped: hold is on" });
    set(r, { stop: null, notice: notice({ frame: "f2", reason: "no stop set for Draw" }) });
    expect(text(chip())).toContain("Passed for you: no stop set for Draw");
  });

  it("never covers the attack row, whichever opened first", () => {
    const row = pushDockRequest({ rank: "step", label: L.declareAttackers, question: "2 ready" });
    const r = mountStop({ stop: "Stopped: your End step pin" });
    expect(chip()).toBeNull();
    expect(text(document.querySelector(".dock-request"))).toContain("2 ready");
    row.close();
    flushSync();
    expect(text(chip())).toBe("Stopped: your End step pin");
    set(r, { live: false });
    expect(chip()).toBeNull();
  });

  it("is read out once per stop", () => {
    const r = mountStop({ stop: "Stopped: you can respond" });
    expect(spoken()).toBe(true);
    // A pin set on this step changes the line: the same stop, so quiet.
    set(r, { stop: "Stopped: your End step pin" });
    expect(text(chip())).toBe("Stopped: your End step pin");
    expect(spoken()).toBe(false);
    set(r, { stop: "Stopped: you can respond" });
    expect(spoken()).toBe(false);
    // The next stop is read out.
    set(r, { stop: null, notice: null });
    set(r, { notice: null });
    expect(spoken()).toBe(true);
  });

  it("is not read out again when a pick that covered it closes", () => {
    mountStop({ stop: "Stopped: you can respond" });
    expect(spoken()).toBe(true);
    const pick = pushDockRequest({ rank: "flow", label: "targets", question: "Pick a target" });
    flushSync();
    expect(chip()).toBeNull();
    pick.close();
    flushSync();
    expect(text(chip())).toBe("Stopped: you can respond");
    expect(spoken()).toBe(false);
  });

  it("is read out again once the viewer has acted", () => {
    const r = mountStop({ stop: "Stopped: you can respond" });
    set(r, { stop: "Stopped: hold is on" });
    expect(spoken()).toBe(false);
    set(r, { stop: "Stopped: hold is on", facts: facts({ actionsSent: 2 }) });
    expect(spoken()).toBe(true);
  });
});
