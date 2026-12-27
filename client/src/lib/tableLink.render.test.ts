// @vitest-environment jsdom
//
// ADR 0162 §3: a notification's link is the table's bare address. In a
// browser that is signed in but holds no seat session for the table, the
// page asks for the person's own seat before it dials the socket.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./components/board/Board.svelte", async () => ({
  default: (await import("./test/BoardStub.svelte")).default,
}));

import { session, type Session } from "./session";
import { cleanup, flushSync, render } from "./test/render.svelte";

const Game = await import("../routes/Game.svelte").then((m) => m.default);

const USER = "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b";
const later = () => new Date(Date.now() + 3_600_000).toISOString();

const dialled: string[] = [];
class FakeSocket {
  static readonly OPEN = 1;
  readyState = 0;
  constructor(url: string) {
    dialled.push(url);
  }
  addEventListener(): void {}
  removeEventListener(): void {}
  send(): void {}
  close(): void {}
}

// The seat route answers for g1; everything else is offline.
const asked: string[] = [];
let seated = true;
function fakeFetch(input: string, init?: RequestInit): Promise<Response> {
  if (init?.method !== "POST" || input !== "/me/games/g1/session")
    return Promise.reject(new Error("no network in this test"));
  asked.push(input);
  const body = seated
    ? {
        token: "seat-token",
        expires_at: later(),
        principal: { role: "player", user_id: USER, issued_at: "", expires_at: later() },
        player_id: "me",
        game: { id: "g1" },
      }
    : { error: "you hold no seat at this table" };
  return Promise.resolve(
    new Response(JSON.stringify(body), {
      status: seated ? 200 : 403,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

function signIn(over: Partial<Session>): void {
  session.set({
    token: "identity-token",
    expiresAt: later(),
    principal: { role: "identified", user_id: USER, issued_at: "", expires_at: later() },
    ...over,
  });
}

async function openTable(): Promise<void> {
  render(Game as never, { gameID: "g1" } as never);
  await vi.waitFor(() => {
    flushSync();
    expect(dialled.length).toBeGreaterThan(0);
  });
}

beforeEach(() => {
  dialled.length = asked.length = 0;
  seated = true;
  vi.stubGlobal("WebSocket", FakeSocket);
  vi.stubGlobal("fetch", fakeFetch);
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
});

afterEach(() => {
  cleanup();
  session.set(null);
  vi.unstubAllGlobals();
});

describe("a table opened by its address", () => {
  it("takes the signed-in person's own seat, then dials it", async () => {
    signIn({});
    await openTable();
    expect(asked).toHaveLength(1);
    expect(dialled).toHaveLength(1);
    expect(dialled[0]).toContain("player=me");
  });

  it("does not ask when this session is already the seat", async () => {
    signIn({ playerID: "me", gameID: "g1" });
    await openTable();
    expect(asked).toHaveLength(0);
    expect(dialled[0]).toContain("player=me");
  });

  it("still dials when the person has no seat there", async () => {
    seated = false;
    signIn({});
    await openTable();
    expect(asked).toHaveLength(1);
    expect(dialled[0]).not.toContain("player=");
  });
});
