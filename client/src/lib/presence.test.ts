// ADR 0213 slice 4: presence's words, its order, and the poll.

import { afterEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

import {
  friendLinkURL,
  rememberLink,
  rememberedLink,
  discordLine,
  askLine,
  askSentLine,
  inviteLine,
  pendingCount,
  savedSeatLine,
  FRIENDS_POLL_HIDDEN_MS,
  FRIENDS_POLL_VISIBLE_MS,
  isOnline,
  onlineFirst,
  pollDelay,
  presenceLine,
  presenceOf,
  presenceTone,
  type FriendsResponse,
} from "./friends";
import { friendsPoll, startFriendsPoll } from "./friendsPoll";

describe("a presence's words", () => {
  it("says where someone is, as the ADR words it", () => {
    const fnm = { name: "FNM", seated: 2, seats: 4 } as const;
    expect(presenceLine({ state: "in_game", table: { ...fnm, state: "lobby" } })).toBe(
      "At «FNM» · lobby 2/4",
    );
    expect(presenceLine({ state: "in_game", table: { ...fnm, state: "active", turn: 7 } })).toBe(
      "In a game · «FNM» · turn 7",
    );
    expect(presenceLine({ state: "in_game", table: { ...fnm, state: "active" } })).toBe(
      "In a game · «FNM»",
    );
    expect(presenceLine({ state: "away", table: { ...fnm, state: "active" } })).toBe(
      "At «FNM» · away",
    );
    expect(presenceLine({ state: "watching", table: { ...fnm, state: "active" } })).toBe(
      "Watching «FNM»",
    );
    expect(presenceLine({ state: "practice" })).toBe("Playing a practice game");
    expect(presenceLine({ state: "on_site" })).toBe("On CMD & CTRL");
    expect(presenceLine({ state: "idle" })).toBe("On CMD & CTRL · idle");
    expect(presenceLine({ state: "offline" })).toBe("Offline");
  });

  it("tones the dot, and counts anything but offline as online", () => {
    expect(presenceTone({ state: "in_game" })).toBe("table");
    expect(presenceTone({ state: "on_site" })).toBe("site");
    expect(presenceTone({ state: "idle" })).toBe("quiet");
    expect(presenceTone({ state: "offline" })).toBe("off");
    expect(isOnline({ state: "idle" })).toBe(true);
    expect(isOnline({ state: "offline" })).toBe(false);
    expect(isOnline(undefined)).toBe(false);
  });
});

describe("the friends list's order", () => {
  it("puts online friends first, then names", () => {
    const list = onlineFirst([
      { display_name: "Zed", presence: { state: "offline" as const } },
      { display_name: "amy" },
      { display_name: "Bob", presence: { state: "on_site" as const } },
      { display_name: "Cy", presence: { state: "in_game" as const } },
    ]);
    expect(list.map((x) => x.display_name)).toEqual(["Cy", "Bob", "amy", "Zed"]);
  });

  it("finds a person's presence in the latest poll", () => {
    const poll: FriendsResponse = {
      friends: [{ user_id: "a", display_name: "A", since: 1, presence: { state: "idle" } }],
      incoming: [],
      outgoing: [],
      played_with: [
        { user_id: "b", display_name: "B", last_played_at: 1, presence: { state: "on_site" } },
      ],
    };
    expect(presenceOf(poll, "a")?.state).toBe("idle");
    expect(presenceOf(poll, "b")?.state).toBe("on_site");
    expect(presenceOf(poll, "c")).toBeUndefined();
    expect(presenceOf(null, "a")).toBeUndefined();
  });
});

describe("the header's poll", () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("waits 20 s while visible and 2 minutes while hidden", () => {
    expect(pollDelay(true)).toBe(FRIENDS_POLL_VISIBLE_MS);
    expect(FRIENDS_POLL_VISIBLE_MS).toBe(20_000);
    expect(pollDelay(false)).toBe(FRIENDS_POLL_HIDDEN_MS);
    expect(FRIENDS_POLL_HIDDEN_MS).toBe(120_000);
  });

  it("polls with the tab's visibility, shares one poll, and stops", async () => {
    vi.useFakeTimers();
    const urls: string[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string) => {
        urls.push(String(url));
        return new Response(
          JSON.stringify({ friends: [], incoming: [], outgoing: [], online: 2 }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }),
    );
    const stopA = startFriendsPoll();
    const stopB = startFriendsPoll();
    await vi.advanceTimersByTimeAsync(0);
    expect(urls.filter((u) => u.includes("/me/friends?visible=")).length).toBe(1);
    expect(get(friendsPoll)?.online).toBe(2);
    await vi.advanceTimersByTimeAsync(FRIENDS_POLL_VISIBLE_MS);
    expect(urls.filter((u) => u.includes("/me/friends?visible=1")).length).toBe(2);
    stopA();
    await vi.advanceTimersByTimeAsync(FRIENDS_POLL_VISIBLE_MS);
    expect(urls.filter((u) => u.includes("/me/friends?visible=")).length).toBe(3);
    stopB();
    expect(get(friendsPoll)).toBeNull();
    await vi.advanceTimersByTimeAsync(FRIENDS_POLL_HIDDEN_MS);
    expect(urls.filter((u) => u.includes("/me/friends?visible=")).length).toBe(3);
  });
});

describe("in-app invites and asks (slice 5)", () => {
  const table = { name: "FNM", state: "lobby" as const, seated: 1, seats: 4 };
  it("counts what waits on you for the header's dot", () => {
    expect(pendingCount(null)).toBe(0);
    expect(
      pendingCount({
        friends: [],
        incoming: [{ user_id: "a", display_name: "A", since: 1 }],
        outgoing: [],
        invites: [
          {
            game_id: "g",
            kind: "seat",
            from: { user_id: "b", display_name: "B", since: 1 },
            table,
            since: 1,
            expires: 2,
          },
        ],
        asks: [{ user_id: "c", display_name: "C", kind: "watch", table, since: 1 }],
      }),
    ).toBe(3);
  });

  it("counts and words a seat a friend saved on a scheduled table (ADR 0215 slice 9)", () => {
    const inv = {
      schedule_id: "p",
      name: "Friday pod",
      starts_at: 1,
      host_zone: "UTC",
      players: 4,
      from: { user_id: "b", display_name: "Bob", since: 0 },
    };
    expect(
      pendingCount({ friends: [], incoming: [], outgoing: [], scheduled_invites: [inv] }),
    ).toBe(1);
    expect(savedSeatLine(inv)).toBe("Bob saved you a seat at «Friday pod»");
  });

  it("words an invite, an ask and their answers", () => {
    const from = { user_id: "b", display_name: "Bob", since: 1 };
    expect(inviteLine({ game_id: "g", kind: "watch", from, table, since: 1, expires: 2 })).toBe(
      "Bob invited you to watch «FNM»",
    );
    expect(askLine({ user_id: "a", display_name: "Ana", kind: "seat", table, since: 1 })).toBe(
      "Ana asks to join you at «FNM»",
    );
    expect(askSentLine("Ana", "watch", "sent")).toBe("Asked Ana if you can watch");
    expect(askSentLine("Ana", "seat", "pending")).toBe("Your ask is still waiting on Ana");
  });
});

describe("the Discord line (slice 6)", () => {
  it("says the game, or the status", () => {
    expect(discordLine({ status: "online", playing: "Balatro" })).toBe("Playing Balatro");
    expect(discordLine({ status: "online" })).toBe("On Discord");
    expect(discordLine({ status: "idle" })).toBe("On Discord · idle");
    expect(discordLine({ status: "dnd" })).toBe("On Discord · do not disturb");
  });
});

describe("the friend link (slice 7)", () => {
  it("builds the address on this origin", () => {
    expect(friendLinkURL("abc", "https://cmd.example/")).toBe(
      "https://cmd.example/#/friends/add/abc",
    );
  });

  it("remembers the last link only while the server's link is the same one", () => {
    const store = new Map<string, string>();
    vi.stubGlobal("localStorage", {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, v),
      removeItem: (k: string) => void store.delete(k),
    });
    rememberLink("tok", 5);
    expect(rememberedLink(5)).toBe("tok");
    expect(rememberedLink(6)).toBeNull();
    expect(rememberedLink(undefined)).toBeNull();
    rememberLink(null);
    expect(rememberedLink(5)).toBeNull();
  });
});
