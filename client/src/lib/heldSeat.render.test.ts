// @vitest-environment jsdom
//
// #8869, #8870, #8872: the invite, spectator and reclaim pages, rendered
// for a browser that already holds a seat, and what they send.
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { tick } from "svelte";
import { get } from "svelte/store";

import Join from "../routes/Join.svelte";
import Reclaim from "../routes/Reclaim.svelte";
import { _resetCommunityForTests, _setCommunityForTests, NO_COMMUNITY } from "./community";
import { NAME_TAKEN_MESSAGE } from "./guestName";
import { navigate, route } from "./router";
import { session, type Session } from "./session";
import { cleanup, flushSync, render } from "./test/render.svelte";

const USER = "11111111-1111-1111-1111-111111111111";
const exp = () => new Date(Date.now() + 3_600_000).toISOString();
function seat(gameID: string, user?: string): Session {
  const at = exp();
  return {
    token: `tok-${gameID}`,
    expiresAt: at,
    gameID,
    playerID: "p1",
    principal: {
      role: "player",
      name: "Gwen",
      user_id: user,
      game_id: gameID,
      player_id: "p1",
      issued_at: new Date().toISOString(),
      expires_at: at,
    },
  };
}

// The server: tables A and B, Gwen seated at the one her session names.
let sent: string[] = [];
let state: Record<string, "lobby" | "active" | "ended"> = {};
let removed = false;
let myGames: unknown[] = [];
let joinStatus = 200;
const SEATED = "lobby: you already hold a seat at this table";
let joinError = SEATED;
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status });
const minted = (id: string) => ({
  token: "new",
  expires_at: exp(),
  principal: { ...seat(id).principal, name: "New" },
  player_id: "p9",
  game: { id },
});
beforeEach(() => {
  sent = [];
  state = { A: "active", B: "lobby" };
  removed = false;
  myGames = [];
  joinStatus = 200;
  joinError = SEATED;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init: RequestInit = {}) => {
      if (init.method === "POST") sent.push(url);
      const id = /^\/(?:me\/)?games\/([AB])/.exec(url)?.[1] ?? "";
      const game = {
        id,
        name: `Table ${id}`,
        state: state[id],
        players: [{ player_id: "p1", name: "Gwen", seat: 0 }],
      };
      if (url.includes("/preview")) return json({ game, invite: "player", max_seats: 4 });
      if (url === "/me/games") return json({ games: myGames });
      if (init.method === "POST") {
        return joinStatus === 200 ? json(minted(id)) : json({ error: joinError }, joinStatus);
      }
      if (/^\/games\/[AB]$/.test(url)) {
        return removed ? json({ error: "removed from table" }, 401) : json(game);
      }
      return json({});
    }),
  );
});
afterEach(() => {
  cleanup();
  _resetCommunityForTests();
  vi.unstubAllGlobals();
  session.set(null);
  navigate("#/");
});

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await tick();
    await new Promise((r) => setTimeout(r, 0));
  }
  flushSync();
}
async function open(gameID: string, spectator = false): Promise<HTMLElement> {
  const { container } = render(Join as never, { gameID, inviteToken: "inv", spectator } as never);
  await settle();
  return container;
}
const text = (c: HTMLElement) => c.textContent!.replace(/\s+/g, " ");
const control = (c: HTMLElement, name: string) =>
  [...c.querySelectorAll<HTMLElement>("a, button")].find((e) => e.textContent!.trim() === name);

describe("a guest's link to the table they sit at", () => {
  it.each([
    ["the invite", false],
    ["the spectator link", true],
  ])("%s offers their seat and nothing that replaces it", async (_n, spectator) => {
    session.set(seat("A"));
    const c = await open("A", spectator);
    expect(text(c)).toContain("You already have a seat at this table, as Gwen.");
    expect(control(c, "Back to your seat")?.getAttribute("href")).toBe("#/games/A");
    expect(c.querySelector("form")).toBeNull();
    expect(text(c)).not.toContain("This one's yours");
  });

  it("goes to Tables before the start", async () => {
    session.set(seat("B"));
    const c = await open("B");
    expect(control(c, "Back to your seat")?.getAttribute("href")).toBe("#/lobby");
  });

  it("offers a seat again once theirs was removed", async () => {
    removed = true;
    session.set(seat("B"));
    const c = await open("B");
    expect(control(c, "Back to your seat")).toBeUndefined();
    expect(c.querySelector("form")).not.toBeNull();
  });
});

describe("a guest's link to another table", () => {
  it.each([
    ["join", false],
    ["watch", true],
  ])("says what they lose before it offers to %s", async (verb, spectator) => {
    session.set(seat("A"));
    const c = await open("B", spectator);
    expect(text(c)).toContain("You’re seated as Gwen at Table A.");
    expect(text(c)).toContain("can’t get back to it by yourself");
    expect(control(c, "Back to your seat")?.getAttribute("href")).toBe("#/games/A");
    expect(c.querySelector("form")).toBeNull();
    expect(text(c)).not.toContain("This one's yours");

    control(c, `Give up that seat and ${verb}`)!.click();
    flushSync();
    expect(get(session)?.gameID).toBe("A");
    expect(sent).toEqual([]);
    expect(text(c)).toContain("here gives up your seat at Table A.");
    c.querySelector<HTMLInputElement>("form input")!.value = "Gwen";
    c.querySelector("form input")!.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    c.querySelector("form")!.dispatchEvent(new Event("submit", { cancelable: true }));
    await settle();
    expect(sent).toEqual([`/games/B/${spectator ? "spectate" : "join"}`]);
  });

  it("doesn't warn when that table has ended", async () => {
    state.A = "ended";
    session.set(seat("A"));
    const c = await open("B");
    expect(text(c)).not.toContain("You’re seated");
    expect(c.querySelector("form")).not.toBeNull();
  });
});

describe("a signed-in person", () => {
  it("gets back a seat here that this session is not bound to", async () => {
    myGames = [{ id: "B", state: "lobby", rejoin: "/me/games/B/session" }];
    session.set(seat("A", USER));
    const c = await open("B");
    control(c, "Back to your seat")!.click();
    await settle();
    expect(sent).toEqual(["/me/games/B/session"]);
    expect(get(route).name).toBe("lobby");
  });

  it("is not warned about a seat elsewhere", async () => {
    session.set(seat("A", USER));
    const c = await open("B");
    expect(control(c, "Join as Gwen")).toBeDefined();
  });

  it("gets the way back when the server refuses a second seat", async () => {
    session.set(seat("A", USER));
    const c = await open("B");
    joinStatus = 409;
    myGames = [{ id: "B", state: "lobby", rejoin: "/me/games/B/session" }];
    control(c, "Join as Gwen")!.click();
    await settle();
    expect(control(c, "Back to your seat")).toBeDefined();
    expect(text(c)).not.toContain("lobby:");
  });
});

describe("a reclaim link", () => {
  const openReclaim = async (gameID: string) => {
    const { container } = render(Reclaim as never, { gameID, ticket: "t" } as never);
    await settle();
    return container;
  };
  it("asks a guest seated at another table first", async () => {
    session.set(seat("A"));
    const c = await openReclaim("B");
    expect(sent).toEqual([]);
    control(c, "Give up that seat and continue")!.click();
    await settle();
    expect(sent).toEqual(["/games/B/reclaim"]);
  });
  it("redeems at once for everyone else", async () => {
    await openReclaim("B");
    expect(sent).toEqual(["/games/B/reclaim"]);
  });
});

it("a lost guest is sent to an admin on the Discord, not to the host", async () => {
  _setCommunityForTests({ ...NO_COMMUNITY, invite_url: "https://discord.gg/x" });
  const c = await open("A");
  expect(text(c)).toContain("A site admin can send you a seat reclaim link");
  expect(control(c, "Ask on the CMD & CTRL Discord")?.getAttribute("href")).toBe(
    "https://discord.gg/x",
  );
});

// #8845: the refusal is the server's sentence, and what they typed stays.
describe("a guest's name that is taken", () => {
  it("is refused on the form with the name kept", async () => {
    const c = await open("B");
    const input = c.querySelector("input")!;
    input.value = "Gwen";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    joinStatus = 409;
    joinError = "That name is already taken at this table. Pick another one.";
    c.querySelector("form")!.dispatchEvent(new SubmitEvent("submit", { cancelable: true }));
    await settle();
    expect(c.querySelector('[role="alert"]')?.textContent).toContain(joinError);
    expect(c.querySelector("input")!.value).toBe("Gwen");
    expect(get(session)).toBeNull();
  });

  it("is said on arrival when Discord sent them back", async () => {
    const { container } = render(
      Join as never,
      { gameID: "B", inviteToken: "inv", spectator: false, nameTaken: true } as never,
    );
    await settle();
    expect(text(container)).toContain(NAME_TAKEN_MESSAGE);
  });
});
