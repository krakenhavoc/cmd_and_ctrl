// @vitest-environment jsdom
//
// The table's own sounds, driven through the real game route by the frames
// a server sends.

import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";

import { PROTOCOL_VERSION } from "./protocol";
import { session, type Session } from "./session";
import { resetBoardStub } from "./test/boardStub";
import { _resetForTests as resetModalLayers } from "./modalLayers";
import { get } from "svelte/store";
import { settings } from "./settings";
import { isMuted } from "./sounds";
import ShortcutLayer from "./components/ShortcutLayer.svelte";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

const played = vi.hoisted(() => [] as string[]);
vi.mock("./sounds", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./sounds")>()),
  play: (name: string) => played.push(name),
}));
const musicMuted = vi.hoisted(() => ({ value: false }));
vi.mock("./music", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./music")>()),
  setMusicMuted: (m: boolean) => (musicMuted.value = m),
}));
vi.mock("./components/board/Board.svelte", async () => ({
  default: (await import("./test/BoardStub.svelte")).default,
}));

const Game = await import("../routes/Game.svelte").then((m) => m.default);

class FakeSocket {
  static readonly OPEN = 1;
  static last: FakeSocket | null = null;
  readyState = FakeSocket.OPEN;
  private listeners: Record<string, ((ev: unknown) => void)[]> = {};
  constructor(readonly url: string) {
    FakeSocket.last = this;
  }
  addEventListener(type: string, fn: (ev: unknown) => void): void {
    (this.listeners[type] ??= []).push(fn);
  }
  removeEventListener(): void {}
  send(): void {}
  close(): void {}
  emit(type: string, ev: unknown): void {
    for (const fn of this.listeners[type] ?? []) fn(ev);
  }
}

const emptyZone = (kind: string) => ({ kind, count: 0, cards: [] });

function seat(n: number) {
  return {
    id: `p-${n + 1}`,
    seat: n,
    name: `P${n + 1}`,
    life: 40,
    deck_imported: true,
    hand: emptyZone("hand"),
    library: emptyZone("library"),
    graveyard: emptyZone("graveyard"),
    command: emptyZone("command"),
  };
}

let frame = 0;
function send(over: Record<string, unknown>): void {
  frame++;
  FakeSocket.last!.emit("message", {
    data: JSON.stringify({
      v: PROTOCOL_VERSION,
      kind: "snapshot",
      id: `frame-${frame}`,
      payload: {
        seq: frame,
        game: {
          id: "game-1",
          state: "active",
          seats: [seat(0), seat(1)],
          battlefield: emptyZone("battlefield"),
          stack: emptyZone("stack"),
          exile: emptyZone("exile"),
          mulligans_open: false,
          ...over,
        },
      },
    }),
  });
  flushSync();
}

// nobody holds priority (-1), so no priority cue mixes in.
const turn = (seq: number, active: number, step: string) => ({
  turn: { seq, number: 1, active_seat: active, priority_holder: -1, phase: "beginning", step },
});

function mount(): HTMLElement {
  const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
  session.set({
    token: "tok",
    expiresAt,
    principal: {
      role: "player",
      game_id: "game-1",
      player_id: "p-1",
      issued_at: new Date().toISOString(),
      expires_at: expiresAt,
    },
    playerID: "p-1",
    gameID: "game-1",
  } as Session);
  const handle = render(Game as never, { gameID: "game-1" } as never);
  FakeSocket.last!.emit("open", {});
  return handle.container;
}

let realWebSocket: unknown;
let realFetch: unknown;

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  realWebSocket = g.WebSocket;
  realFetch = g.fetch;
  g.WebSocket = FakeSocket;
  g.fetch = () => Promise.resolve(new Response("{}", { status: 404 }));
  // The first gesture preloads every sound; jsdom has no media.
  vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => {});
  frame = 0;
  played.length = 0;
  resetBoardStub();
  resetModalLayers();
});

afterEach(() => {
  cleanup();
  const g = globalThis as Record<string, unknown>;
  g.WebSocket = realWebSocket;
  g.fetch = realFetch;
  session.set(null);
  vi.restoreAllMocks();
});

describe("turn sounds", () => {
  // The server never sends the untap step: nobody has priority in it, so a
  // turn's first frame is its upkeep.
  it("plays your_turn when your turn begins at its upkeep, and turn_change for another's", () => {
    mount();
    send(turn(3, 1, "end"));
    send(turn(3, 1, "cleanup"));
    expect(played).toEqual([]);

    send(turn(4, 0, "upkeep"));
    expect(played).toEqual(["your_turn", "untap_all"]);

    played.length = 0;
    send(turn(4, 0, "draw"));
    expect(played).toEqual([]);
    send(turn(5, 1, "upkeep"));
    expect(played).toEqual(["turn_change", "untap_all"]);
  });
});

describe("the mute controls", () => {
  const setMute = (muted: boolean) => {
    settings.update((s) => ({ ...s, audio: { ...s.audio, muted } }));
    flushSync();
  };
  // What a reload starts from.
  const stored = () => JSON.parse(localStorage.getItem("cmdctrl.settings.v1")!).audio.muted;
  const speaker = (c: HTMLElement) => c.querySelector<HTMLElement>(".bar-icons button")!;

  beforeEach(() => setMute(false));
  afterEach(() => setMute(false));

  it("the speaker button flips the setting, so the music and the next visit follow it", () => {
    const c = mount();
    send(turn(3, 1, "end"));

    click(speaker(c));
    expect(get(settings).audio.muted).toBe(true);
    expect(stored()).toBe(true);
    expect(isMuted()).toBe(true);
    expect(musicMuted.value).toBe(true);
    expect(speaker(c).getAttribute("aria-pressed")).toBe("true");

    click(speaker(c));
    expect(stored()).toBe(false);
    expect(musicMuted.value).toBe(false);
    expect(speaker(c).getAttribute("aria-pressed")).toBe("false");
  });

  it("the speaker button shows a mute made in the settings panel", () => {
    const c = mount();
    send(turn(3, 1, "end"));
    expect(speaker(c).getAttribute("aria-pressed")).toBe("false");
    setMute(true);
    expect(speaker(c).getAttribute("aria-pressed")).toBe("true");
    setMute(false);
    expect(speaker(c).getAttribute("aria-pressed")).toBe("false");
  });

  it("M flips the same setting", () => {
    render(ShortcutLayer as never, {} as never);
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "m", bubbles: true }));
    flushSync();
    expect(get(settings).audio.muted).toBe(true);
    expect(musicMuted.value).toBe(true);
  });
});

describe("the end of the game", () => {
  const ending = () => played.filter((p) => p === "win" || p === "loss");

  it("sounds once, when the game ends", () => {
    mount();
    send(turn(3, 1, "end"));
    send({ ...turn(3, 1, "end"), state: "ended" });
    send({ ...turn(3, 1, "end"), state: "ended" });
    expect(ending()).toHaveLength(1);
  });

  it("is silent when a finished game is opened", () => {
    mount();
    send({ ...turn(3, 1, "end"), state: "ended" });
    send({ ...turn(3, 1, "end"), state: "ended" });
    expect(ending()).toEqual([]);
  });
});
