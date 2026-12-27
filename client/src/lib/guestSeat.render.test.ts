// @vitest-environment jsdom
//
// #8942 (ADR 0112 §3's note): what a guest seat is offered outside the
// table. Tables and the account menu link Discord to the seat, never a
// plain sign-in, which would replace it; where the server would refuse
// the link, neither promises one. A guest's Sign out asks first when it
// would lose the seat.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { GameMeta } from "./api";
import SiteHeader from "./components/SiteHeader.svelte";
import { guestLinkHref, signOutLosesSeat } from "./guestSeat";
import { L } from "./labels";
import { currentSession, setSession, type Session } from "./session";
import { cleanup, click, flushSync, render } from "./test/render.svelte";
import Lobby from "../routes/Lobby.svelte";

const USER = "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b";
const NIL = "00000000-0000-0000-0000-000000000000";
const G = "11111111-1111-4111-8111-111111111111";
const LINK = `/auth/discord/link?game=${G}`;

function seated(userID: string = NIL, role: Session["principal"]["role"] = "player"): Session {
  const expires = new Date(Date.now() + 3_600_000).toISOString();
  return {
    token: "tok",
    expiresAt: expires,
    principal: {
      role,
      user_id: userID,
      name: "Newbie",
      game_id: G,
      player_id: role === "player" ? "p1" : undefined,
      issued_at: new Date().toISOString(),
      expires_at: expires,
    },
    gameID: G,
    playerID: role === "player" ? "p1" : undefined,
  };
}

function table(over: Partial<GameMeta> = {}): GameMeta {
  return {
    id: G,
    name: "Dana pod",
    created_at: new Date().toISOString(),
    state: "active",
    players: [
      { player_id: "p0", name: "Dana", seat: 0, deck_uploaded: true },
      { player_id: "p1", name: "Newbie", seat: 1, deck_uploaded: true },
    ],
    ...over,
  } as GameMeta;
}

describe("guestLinkHref", () => {
  it("links the seat's own game, in the lobby, in play and finished", () => {
    for (const state of ["lobby", "active", "ended"] as const) {
      expect(guestLinkHref(seated(), true, table({ state }))).toBe(LINK);
    }
  });

  it("is null wherever the server would refuse the link", () => {
    const p1 = (extra: object) =>
      table({
        players: [{ player_id: "p1", name: "Newbie", seat: 1, deck_uploaded: true, ...extra }],
      });
    expect(guestLinkHref(seated(), false, table())).toBeNull();
    expect(guestLinkHref(seated(USER), true, table())).toBeNull();
    expect(guestLinkHref(seated(NIL, "spectator"), true, table())).toBeNull();
    expect(guestLinkHref(seated(NIL, "admin"), true, table())).toBeNull();
    expect(guestLinkHref(null, true, table())).toBeNull();
    expect(guestLinkHref(seated(), true, undefined)).toBeNull();
    expect(guestLinkHref(seated(), true, null)).toBeNull();
    expect(guestLinkHref(seated(), true, table({ practice: true }))).toBeNull();
    expect(guestLinkHref(seated(), true, table({ archived_at: "2026-12-27" }))).toBeNull();
    expect(guestLinkHref(seated(), true, table({ players: [] }))).toBeNull();
    expect(guestLinkHref(seated(), true, p1({ is_agent: true }))).toBeNull();
    expect(guestLinkHref(seated(), true, p1({ is_bot: true }))).toBeNull();
    expect(guestLinkHref(seated(), true, p1({ discord_id: "42" }))).toBeNull();
  });
});

describe("signOutLosesSeat", () => {
  it("is true for a guest's game, and when the table can't be read", () => {
    expect(signOutLosesSeat(seated(), table())).toBe(true);
    expect(signOutLosesSeat(seated(), table({ state: "ended" }))).toBe(true);
    expect(signOutLosesSeat(seated(), undefined)).toBe(true);
  });

  it("is false where nothing is lost", () => {
    expect(signOutLosesSeat(null, undefined)).toBe(false);
    expect(signOutLosesSeat(seated(USER), table())).toBe(false);
    expect(signOutLosesSeat(seated(NIL, "spectator"), table())).toBe(false);
    expect(signOutLosesSeat(seated(), null)).toBe(false);
    expect(signOutLosesSeat(seated(), table({ practice: true }))).toBe(false);
    expect(signOutLosesSeat(seated(), table({ archived_at: "2026-12-27" }))).toBe(false);
    // The draft's page hands a match's seat out again while it is in play.
    expect(signOutLosesSeat(seated(), table({ draft_id: "d1" }))).toBe(false);
    expect(signOutLosesSeat(seated(), table({ draft_id: "d1", state: "ended" }))).toBe(true);
  });
});

// --- rendered ----------------------------------------------------------

let meta: GameMeta | null;
let discord = true;
let posts: string[] = [];

beforeEach(() => {
  meta = table();
  discord = true;
  posts = [];
  localStorage.clear();
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init: RequestInit = {}) => {
      if (init.method === "POST") posts.push(url);
      const body: Record<string, unknown> = {
        "/auth/discord/config": { enabled: discord },
        "/games": { games: meta && !meta.archived_at && !meta.practice ? [meta] : [] },
        "/me/games": { games: [] },
        "/logout": {},
        ...(meta ? { [`/games/${G}`]: meta } : {}),
      };
      return url in body
        ? new Response(JSON.stringify(body[url]))
        : new Response('{"error":"not found"}', { status: 404 });
    }),
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  setSession(null);
  localStorage.clear();
  location.hash = "";
});

async function settle(): Promise<void> {
  for (let i = 0; i < 8; i++) {
    await new Promise((r) => setTimeout(r, 0));
    flushSync();
  }
}

async function header(s: Session): Promise<HTMLElement> {
  setSession(s);
  const { container } = render(SiteHeader as never, {} as never);
  await settle();
  click(container.querySelector<HTMLElement>('button[aria-controls="account-menu"]')!);
  await settle();
  return container;
}

const byText = (root: ParentNode, sel: string, text: string) =>
  [...root.querySelectorAll<HTMLElement>(sel)].find((e) => e.textContent?.trim() === text);
const dialog = () =>
  document.querySelector<HTMLElement>(`[role="dialog"][aria-label="${L.guestSignOutDialog}"]`);
const signOut = async (c: ParentNode) => {
  click(byText(c, "#account-menu button", "Sign out")!);
  await settle();
};

describe("a guest seat's account menu", () => {
  it("links Discord to the seat", async () => {
    const c = await header(seated());
    expect(byText(c, "#account-menu a", L.linkDiscord)?.getAttribute("href")).toBe(LINK);
  });

  it("offers no link without Discord or at an archived table", async () => {
    discord = false;
    expect(byText(await header(seated()), "#account-menu a", L.linkDiscord)).toBeUndefined();
    cleanup();
    discord = true;
    meta = table({ archived_at: "2026-12-27T00:00:00Z" });
    expect(byText(await header(seated()), "#account-menu a", L.linkDiscord)).toBeUndefined();
  });

  it("asks before signing out, offers the link, and Cancel keeps the seat", async () => {
    const c = await header(seated());
    await signOut(c);
    expect(posts).toEqual([]);
    expect(dialog()?.textContent).toMatch(/can't get your seat or its game\s+back/);
    expect(byText(dialog()!, "a", L.linkDiscord)?.getAttribute("href")).toBe(LINK);
    click(byText(dialog()!, "button", "Cancel")!);
    await settle();
    expect(dialog()).toBeNull();
    expect(currentSession()).not.toBeNull();
    expect(posts).toEqual([]);
  });

  it("signs out when told to", async () => {
    const c = await header(seated());
    await signOut(c);
    click(byText(dialog()!, "button", L.signOutAnyway)!);
    await settle();
    expect(posts).toEqual(["/logout"]);
    expect(currentSession()).toBeNull();
    expect(dialog()).toBeNull();
  });

  it("does not ask a signed-in person, or a guest whose table is gone", async () => {
    await signOut(await header(seated(USER)));
    expect(posts).toEqual(["/logout"]);
    cleanup();
    posts = [];
    meta = null;
    await signOut(await header(seated()));
    expect(posts).toEqual(["/logout"]);
    expect(dialog()).toBeNull();
  });
});

describe("Tables for a guest seat", () => {
  async function tables(s: Session): Promise<HTMLElement> {
    setSession(s);
    const { container } = render(Lobby as never, {} as never);
    await settle();
    return container.querySelector<HTMLElement>("section.history")!;
  }

  for (const state of ["active", "ended"] as const) {
    it(`links Discord to the seat of a game that is ${state}`, async () => {
      meta = table({ state });
      const h = await tables(seated());
      expect(byText(h, "a", L.linkDiscord)?.getAttribute("href")).toBe(LINK);
      expect(h.textContent).not.toMatch(/sign in/i);
    });
  }

  it("promises no sign-in where the seat can't be linked", async () => {
    discord = false;
    const h = await tables(seated());
    expect(byText(h, "a", L.linkDiscord)).toBeUndefined();
    expect(h.textContent).toMatch(/Games played as a guest aren't kept/);
    expect(h.textContent).not.toMatch(/sign in|link discord/i);
  });

  it("does not tell someone whose game has ended that they have no seat yet", async () => {
    meta = table({ state: "ended" });
    setSession(seated());
    const { container } = render(Lobby as never, {} as never);
    await settle();
    const now = container.querySelector("section.now")!.textContent;
    expect(now).toMatch(/You're not at a table right now/);
    expect(now).not.toMatch(/yet/);
  });

  it("links back to a game the list leaves out, unless it is archived (#8943)", async () => {
    const nowText = async (over: Partial<GameMeta>) => {
      cleanup();
      meta = table(over);
      setSession(seated());
      const { container } = render(Lobby as never, {} as never);
      await settle();
      return container.querySelector<HTMLElement>("section.now")!;
    };
    const practice = await nowText({ practice: true });
    expect(byText(practice, "a", L.openTable)?.getAttribute("href")).toBe(`#/games/${G}`);
    const archived = await nowText({ archived_at: "2026-12-27T00:00:00Z" });
    expect(byText(archived, "a", L.openTable)).toBeUndefined();
    expect(archived.textContent).toMatch(/You're not at a table right now/);
  });
});
