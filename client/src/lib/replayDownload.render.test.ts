// @vitest-environment jsdom
//
// #9027: a Replay link says why when there is no download to give. The
// click asks for the headers alone, so a refusal is words on the page and
// an answer of tens of megabytes never passes through it.

import { afterEach, beforeEach, expect, it, vi } from "vitest";

import Lobby from "../routes/Lobby.svelte";
import GameDetail from "./components/admin/GameDetail.svelte";
import { setSession } from "./session";
import { cleanup, flushSync, render } from "./test/render.svelte";

const HOUR = 3_600_000;

let status: number | "offline";
let asked: Array<{ url: string; method: string; auth: string | null }>;
let downloads: string[];
let games: unknown[];

function finished(id: string, extra: Record<string, unknown> = {}) {
  const at = Date.now() - HOUR;
  return {
    id,
    name: `Game ${id}`,
    state: "ended",
    seat: 0,
    winner_seat: 0,
    outcome: "win",
    created_at: at,
    started_at: at,
    ended_at: at,
    archived_at: null,
    others: [{ seat: 1, name: "Bob" }],
    ...extra,
  };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 8; i++) {
    await new Promise((r) => setTimeout(r, 0));
    flushSync();
  }
}

beforeEach(() => {
  status = 200;
  asked = [];
  downloads = [];
  games = [finished("g-1"), finished("g-2", { ended_at: Date.now() - 2 * HOUR })];
  const exp = new Date(Date.now() + HOUR).toISOString();
  setSession({
    token: "tok",
    expiresAt: exp,
    principal: {
      role: "identified",
      user_id: "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b",
      name: "Alice",
      issued_at: new Date().toISOString(),
      expires_at: exp,
    },
  });
  // The browser's own download: jsdom would try to navigate.
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    downloads.push(`${this.getAttribute("href")} as ${this.download}`);
  });
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init: RequestInit = {}) => {
      if (url.includes("/replay")) {
        const auth = new Headers(init.headers).get("Authorization");
        asked.push({ url, method: init.method ?? "GET", auth });
        if (status === "offline") throw new TypeError("Failed to fetch");
        return new Response(null, { status });
      }
      let body: unknown = {};
      if (url === "/games") body = { games: [] };
      if (url === "/me/games") body = { games };
      if (url.startsWith("/admin/games/")) {
        const at = Date.now() - HOUR;
        body = { ...finished("g-9"), seats: [], created_at: at, generated_at: Date.now() };
      }
      return new Response(JSON.stringify(body), { status: 200 });
    }),
  );
});
afterEach(async () => {
  cleanup();
  await settle();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  setSession(null);
});

const link = (row: Element) => row.querySelector<HTMLAnchorElement>("a[download]")!;

// press clicks the link and says whether the browser would have followed it.
async function press(a: HTMLAnchorElement, init: MouseEventInit = {}): Promise<boolean> {
  let followed = false;
  const last = (e: Event) => {
    followed = !e.defaultPrevented;
    e.preventDefault(); // jsdom cannot navigate
  };
  window.addEventListener("click", last, { once: true });
  a.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, ...init }));
  await settle();
  return followed;
}

async function historyRows(): Promise<Element[]> {
  const { container } = render(Lobby as never, {} as never);
  await settle();
  return [...container.querySelectorAll("#history li.hrow")];
}

it("downloads through the browser once the server says it would", async () => {
  const [row] = await historyRows();
  expect(await press(link(row))).toBe(false);
  expect(asked).toEqual([{ url: "/games/g-1/replay", method: "HEAD", auth: "Bearer tok" }]);
  expect(downloads).toEqual(["/games/g-1/replay?token=tok as g-1.jsonl"]);
  expect(row.querySelector('[role="alert"]')).toBeNull();
});

it.each([
  [204, /no replay of this game/],
  [404, /no replay of this game/],
  [403, /people who were at the table, once the game has finished/],
  [401, /no longer signed in/],
  [500, /couldn’t send this replay/],
  ["offline", /Couldn’t reach the server/],
] as const)("says why on the row when the server answers %s", async (answer, words) => {
  const [row, other] = await historyRows();
  status = answer;
  await press(link(row));
  expect(row.querySelector('[role="alert"]')?.textContent).toMatch(words);
  expect(other.querySelector('[role="alert"]')).toBeNull();
  expect(downloads).toEqual([]);
  // It goes once a click works.
  status = 200;
  await press(link(row));
  expect(row.querySelector('[role="alert"]')).toBeNull();
  expect(downloads).toHaveLength(1);
});

it("leaves a click for a new tab to the browser", async () => {
  const [row] = await historyRows();
  expect(await press(link(row), { ctrlKey: true })).toBe(true);
  expect(asked).toEqual([]);
});

it("offers no Replay for a table the server closed without a result", async () => {
  games = [finished("g-1", { winner_seat: null, outcome: undefined })];
  const [row] = await historyRows();
  expect(row.querySelector(".result")?.textContent).toBe("Ended");
  expect(link(row)).toBeNull();
});

it("says why on the admin's page of one table too", async () => {
  status = 204;
  const { container } = render(GameDetail as never, { id: "g-9", onforbidden() {} } as never);
  await settle();
  await press(link(container));
  expect(container.querySelector('[role="alert"]')?.textContent).toMatch(/no replay of this game/);
  expect(downloads).toEqual([]);
});
