// @vitest-environment jsdom
//
// ADR 0213 §9, slice 3: the #/friends page (your friends, requests sent
// and waiting, people you played with, blocks, and the two settings) and
// Add friend on another person's seat at your table.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import Friends from "../routes/Friends.svelte";
import SeatTile from "./components/SeatTile.svelte";
import { L } from "./labels";
import { setSession, type Session } from "./session";
import { seatTileText } from "./tablesPage";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

const USER = "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b";
const BOB = "6f9619ff-8b86-d011-b42d-00c04fc964ff";
const CARA = "7a1d3c10-0f6e-4d46-8d1b-3a1f4d7a9c22";
const DEV = "8b2e4f60-1c3d-4e5f-9a7b-6c5d4e3f2a10";
const ZED = "9c3f5a71-2d4e-4f60-8b8c-7d6e5f4a3b21";

function sess(role: Session["principal"]["role"], userID?: string): Session {
  const expires = new Date(Date.now() + 86_400_000).toISOString();
  return {
    token: `${role}-tok`,
    expiresAt: expires,
    principal: { role, user_id: userID, name: "Alice", issued_at: expires, expires_at: expires },
  } as Session;
}

function reply(status: number, payload: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    statusText: "x",
    json: async () => payload,
    clone() {
      return this;
    },
  } as unknown as Response;
}

let calls: { method: string; path: string; body?: unknown }[] = [];
let friendsStatus = 200;
// Dev's request is gone: answering it is a 404, and the lists say so.
let requestGone = false;
// Every later read of the lists fails, as on a dropped connection.
let readsFail = false;
// The live friend link's created_at, or null with none.
let linkAt: number | null = null;

beforeEach(() => {
  calls = [];
  friendsStatus = 200;
  requestGone = false;
  readsFail = false;
  linkAt = null;
  localStorage.removeItem("c2.friendLink");
  setSession(sess("identified", USER));
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init: RequestInit = {}) => {
      const method = init.method ?? "GET";
      const body = init.body ? JSON.parse(init.body as string) : undefined;
      calls.push({ method, path, body });
      if (requestGone && path.startsWith(`/me/friends/requests/${DEV}/`))
        return reply(404, { error: "no such friend request" });
      if (path === "/me/friends/link") {
        if (method === "GET") return reply(200, { link: linkAt !== null, created_at: linkAt ?? 0 });
        if (method === "POST") {
          linkAt = (linkAt ?? 1000) + 1;
          return reply(200, { link: true, created_at: linkAt, token: `tok-${linkAt}` });
        }
      }
      if (path === "/me/friends") {
        if (readsFail) return reply(500, { error: "read failed" });
        if (friendsStatus !== 200) return reply(friendsStatus, { error: "off" });
        return reply(200, {
          friends: [{ user_id: BOB, display_name: "Bob", since: Date.now() }],
          incoming: requestGone ? [] : [{ user_id: DEV, display_name: "Dev", since: Date.now() }],
          outgoing: [{ user_id: CARA, display_name: "Cara", since: Date.now() }],
          max_friends: 200,
          max_outgoing: 20,
        });
      }
      if (path === "/me/blocks")
        return reply(200, { blocks: [{ user_id: ZED, display_name: "Zed", since: Date.now() }] });
      if (path === "/me/tablemates")
        return reply(200, {
          tablemates: [
            { user_id: BOB, display_name: "Bob", last_played_at: Date.now(), friend: true },
            {
              user_id: CARA,
              display_name: "Cara",
              last_played_at: Date.now(),
              request: "outgoing",
            },
          ],
        });
      if (path === "/me/social" && method === "GET")
        return reply(200, { presence: "friends", requests: "played_with" });
      if (path === "/me/social" && method === "PUT")
        return reply(200, { presence: "friends", requests: "nobody", ...body });
      if (path === "/me/friends/requests" && method === "POST")
        return reply(200, { outcome: "sent", display_name: "Bea" });
      if (method === "DELETE" || method === "PUT") return reply(204, null);
      return reply(404, { error: "unexpected " + path });
    }),
  );
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  setSession(null);
});

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
    await new Promise((r) => setTimeout(r, 0));
    flushSync();
  }
}

function section(c: HTMLElement, id: string): HTMLElement {
  return c.querySelector<HTMLElement>(`#${id}`)!.closest("section")!;
}
function button(root: HTMLElement, text: string): HTMLButtonElement | undefined {
  return [...root.querySelectorAll<HTMLButtonElement>("button")].find(
    (b) => b.textContent?.trim() === text,
  );
}

describe("the #/friends page", () => {
  it("lists friends, requests both ways, people you played with and blocks", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    expect(section(container, "f-friends").textContent).toContain("Bob");
    expect(section(container, "f-friends").textContent).toContain("1/200");
    const req = section(container, "f-requests").textContent!;
    expect(req).toContain("Waiting on you");
    expect(req).toContain("Dev");
    expect(req).toContain("You sent");
    expect(req).toContain("Cara");
    // A friend is not offered again under played with.
    const played = section(container, "f-played").textContent!;
    expect(played).toContain("Cara");
    expect(played).not.toContain("Bob");
    expect(section(container, "f-blocked").textContent).toContain("Zed");
  });

  it("asks before blocking, says what it ends, then blocks", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    const friends = section(container, "f-friends");
    click(button(friends, L.blockPerson)!);
    flushSync();
    expect(friends.textContent).toContain("It ends any friendship and request between you");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
    click(button(friends, L.blockPerson)!);
    await settle();
    expect(calls.some((c) => c.method === "PUT" && c.path === `/me/blocks/${BOB}`)).toBe(true);
    expect(container.textContent).toContain("You blocked Bob.");
  });

  it("Keep backs out of a removal", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    const friends = section(container, "f-friends");
    click(button(friends, L.removeFriend)!);
    flushSync();
    click(button(friends, "Keep")!);
    flushSync();
    expect(calls.some((c) => c.method === "DELETE")).toBe(false);
    expect(button(friends, L.removeFriend)).toBeDefined();
  });

  it("cancels a request you sent, and unblocks", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    click(button(section(container, "f-requests"), L.cancelFriendRequest)!);
    await settle();
    expect(
      calls.some((c) => c.method === "DELETE" && c.path === `/me/friends/requests/${CARA}`),
    ).toBe(true);
    click(button(section(container, "f-blocked"), L.unblockPerson)!);
    await settle();
    expect(calls.some((c) => c.method === "DELETE" && c.path === `/me/blocks/${ZED}`)).toBe(true);
  });

  it("a refused answer keeps its note and drops the row that has gone (#9169)", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    requestGone = true;
    click(button(section(container, "f-requests"), L.acceptFriend)!);
    await settle();
    expect(container.querySelector('[role="alert"]')?.textContent).toMatch(
      /no such friend request/i,
    );
    expect(section(container, "f-requests").textContent).not.toContain("Dev");
  });

  it("a refused answer keeps its note and the lists when reading again fails too", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    requestGone = true;
    readsFail = true;
    click(button(section(container, "f-requests"), L.acceptFriend)!);
    await settle();
    expect(calls.filter((c) => c.path === "/me/friends")).toHaveLength(2);
    expect(container.querySelector('[role="alert"]')?.textContent).toMatch(
      /no such friend request/i,
    );
    expect(section(container, "f-friends").textContent).toContain("Bob");
  });

  it("saves a setting as soon as it is chosen", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    const group = container.querySelector(`[role="radiogroup"][aria-label="${L.whoCanRequest}"]`)!;
    const nobody = [...group.querySelectorAll<HTMLInputElement>("input")].find(
      (i) => i.value === "nobody",
    )!;
    nobody.checked = true;
    nobody.dispatchEvent(new Event("change", { bubbles: true }));
    await settle();
    expect(calls.find((c) => c.method === "PUT" && c.path === "/me/social")?.body).toEqual({
      requests: "nobody",
    });
    expect(
      container.querySelector(`[role="radiogroup"][aria-label="${L.whoCanSee}"]`),
    ).not.toBeNull();
  });

  it("says friends are off on a server with no friends store", async () => {
    friendsStatus = 503;
    const { container } = render(Friends as never, {} as never);
    await settle();
    expect(container.textContent).toContain("Friends aren’t available on this server.");
  });

  it("asks a guest seat or the admin token to sign in instead", async () => {
    for (const s of [sess("player"), sess("admin")]) {
      setSession(s);
      const { container, destroy } = render(Friends as never, {} as never);
      await settle();
      expect(container.textContent).toContain("Sign in with Discord to have friends.");
      destroy();
    }
    const social = ["/me/friends", "/me/blocks", "/me/social", "/me/tablemates"];
    expect(calls.filter((c) => social.includes(c.path))).toHaveLength(0);
  });
});

describe("Copy my friend link (#9171)", () => {
  let copied: string[] = [];
  beforeEach(() => {
    copied = [];
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText: async (t: string) => void copied.push(t) },
    });
  });
  afterEach(() => {
    Reflect.deleteProperty(navigator, "clipboard");
    localStorage.removeItem("c2.friendLink");
  });
  const minted = () => calls.filter((c) => c.method === "POST" && c.path === "/me/friends/link");
  async function press(container: HTMLElement, name: string): Promise<string> {
    click(button(section(container, "f-link"), name)!);
    await settle();
    return section(container, "f-link").querySelector(".note")?.textContent ?? "";
  }

  it("never replaces a live link made on another device; Make a new link does", async () => {
    linkAt = 5000;
    const { container } = render(Friends as never, {} as never);
    await settle();
    const said = await press(container, L.copyFriendLink);
    expect(minted()).toHaveLength(0);
    expect(copied).toEqual([]);
    expect(said).toContain("made on another device");
    expect(said).toContain(L.makeNewShareLink);
    expect(await press(container, L.makeNewShareLink)).toContain("Copied");
    expect(minted()).toHaveLength(1);
    expect(copied.at(-1)).toContain("/#/friends/add/tok-5001");
  });

  it("makes one when none is live, then copies that one again", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    expect(await press(container, L.copyFriendLink)).toContain("Copied");
    expect(await press(container, L.copyFriendLink)).toContain("Copied");
    expect(minted()).toHaveLength(1);
    expect(copied).toHaveLength(2);
    expect(copied[1]).toBe(copied[0]);
  });

  it("copies its own link again in a browser that stores nothing", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    await press(container, L.copyFriendLink);
    localStorage.removeItem("c2.friendLink");
    expect(await press(container, L.copyFriendLink)).toContain("Copied");
    expect(minted()).toHaveLength(1);
    expect(copied[1]).toBe(copied[0]);
  });

  it("sees a link made on another device after the page opened", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    linkAt = 7000;
    expect(await press(container, L.copyFriendLink)).toContain("made on another device");
    expect(minted()).toHaveLength(0);
  });

  it("says so when the link it remembers was replaced on another device", async () => {
    const { container } = render(Friends as never, {} as never);
    await settle();
    await press(container, L.copyFriendLink);
    linkAt = 7000;
    expect(await press(container, L.copyFriendLink)).toContain("has stopped working");
    expect(minted()).toHaveLength(1);
  });
});

describe("Add friend on a seat", () => {
  const seat = {
    player_id: "p2",
    name: "Bea",
    seat: 1,
    discord_id: "123",
    display_name: "Bea",
    deck_uploaded: false,
  };

  it("is a button until asked, then says where it stands", () => {
    const onclick = vi.fn();
    const { container, destroy } = render(
      SeatTile as never,
      {
        seat: 1,
        p: seat,
        text: seatTileText(seat as never, undefined),
        befriend: { state: "none", disabled: false, onclick },
      } as never,
    );
    click(button(container, L.addFriend)!);
    expect(onclick).toHaveBeenCalledTimes(1);
    destroy();

    const after = render(
      SeatTile as never,
      {
        seat: 1,
        p: seat,
        text: seatTileText(seat as never, undefined),
        befriend: {
          state: "outgoing",
          disabled: false,
          note: "Friend request sent to Bea",
          onclick,
        },
      } as never,
    ).container;
    expect(button(after, L.addFriend)).toBeUndefined();
    expect(after.textContent).toContain("Request sent");
    expect(after.textContent).toContain("Friend request sent to Bea");
  });

  it("is not drawn without the prop", () => {
    const { container } = render(
      SeatTile as never,
      { seat: 1, p: seat, text: seatTileText(seat as never, undefined) } as never,
    );
    expect(button(container, L.addFriend)).toBeUndefined();
  });
});
