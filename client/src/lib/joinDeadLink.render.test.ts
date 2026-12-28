// @vitest-environment jsdom
//
// #8861: an invite link the server says opens nothing must not offer a
// Join that will be refused. A failure to ask is not such an answer.

import { afterEach, describe, expect, it, vi } from "vitest";
import { tick } from "svelte";

import Join from "../routes/Join.svelte";
import { L } from "./labels";
import { cleanup, render } from "./test/render.svelte";

const GAME = "11111111-2222-4333-8444-555555555555";

function answer(status: number, body: unknown): void {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) =>
      String(url).includes("/preview")
        ? new Response(JSON.stringify(body), { status })
        : new Response("{}", { status: 200 }),
    ),
  );
}

async function open(): Promise<HTMLElement> {
  const { container } = render(Join as never, {
    gameID: GAME,
    inviteToken: "abc",
    spectator: false,
  });
  for (let i = 0; i < 10; i++) {
    await new Promise((r) => setTimeout(r, 0));
    await tick();
  }
  return container;
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("the join page for a link that opens nothing", () => {
  it.each([
    [401, "invalid invite token"],
    [404, "game not found"],
  ])("a %i says the link doesn't work and offers no join", async (status, error) => {
    answer(status, { error });
    const el = await open();
    expect(el.querySelector('[role="alert"]')?.textContent).toContain("This link doesn't work.");
    expect(el.querySelector("form")).toBeNull();
    expect(el.textContent).not.toContain("lobby:");
    expect(el.textContent).not.toContain("still try to join");
  });

  it("a server that could not answer keeps the form", async () => {
    answer(500, { error: "boom" });
    const el = await open();
    expect(el.querySelector("form")).not.toBeNull();
    expect(el.textContent).toContain("still try to join");
  });

  it("an archived table says it was closed and offers no join", async () => {
    answer(200, {
      game: {
        id: GAME,
        name: "FNM",
        state: "lobby",
        players: [],
        archived_at: "2026-12-27T12:00:00Z",
      },
      invite: "player",
      max_seats: 4,
    });
    const el = await open();
    expect(el.textContent).toContain(L.gameClosed);
    expect(el.querySelector("form")).toBeNull();
    expect(el.textContent).not.toContain("This one's yours");
  });
});

describe("a table that changed while its join page was open", () => {
  const seats = (n: number) =>
    Array.from({ length: n }, (_, seat) => ({
      player_id: `p${seat}`,
      name: `P${seat}`,
      seat,
      deck_uploaded: true,
    }));
  const table = (over: Record<string, unknown>) => ({
    game: { id: GAME, name: "FNM", state: "lobby", players: seats(1), ...over },
    invite: "player",
    max_seats: 4,
  });

  async function joinAfter(
    refusal: [number, string],
    preview: [number, unknown],
  ): Promise<HTMLElement> {
    answer(200, table({}));
    const el = await open();
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string) => {
        const [status, body] = String(url).includes("/preview")
          ? preview
          : [refusal[0], { error: refusal[1] }];
        return new Response(JSON.stringify(body), { status });
      }),
    );
    const input = el.querySelector("form input") as HTMLInputElement;
    input.value = "Gus";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    await tick();
    el.querySelector("form")!.dispatchEvent(new Event("submit", { cancelable: true }));
    for (let i = 0; i < 10; i++) {
      await new Promise((r) => setTimeout(r, 0));
      await tick();
    }
    return el;
  }

  it.each<[string, [number, string], [number, unknown], string]>([
    ["full", [409, "game is full"], [200, table({ players: seats(4) })], "This table is full."],
    [
      "started",
      [409, "game already started"],
      [200, table({ state: "active" })],
      "This table has already started.",
    ],
    [
      "a replaced link",
      [401, "invalid invite token"],
      [401, { error: "invalid invite token" }],
      "This link doesn't work.",
    ],
  ])("%s: says so, and offers no seat", async (_, refusal, preview, says) => {
    const el = await joinAfter(refusal, preview);
    expect(el.textContent).toContain(says);
    expect(el.textContent).not.toContain("This one's yours");
    expect(el.querySelector("form")).toBeNull();
    expect(el.textContent).not.toContain(refusal[1]);
  });

  it("a taken name keeps the form and shows who has it", async () => {
    const taken = "Somebody at this table already has that name.";
    const el = await joinAfter([409, taken], [200, table({ players: seats(2) })]);
    expect(el.textContent).toContain(taken);
    expect(el.querySelector("form")).not.toBeNull();
    expect(el.textContent).toContain("2 of 4 seats");
  });
});
