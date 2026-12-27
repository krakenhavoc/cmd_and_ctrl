// @vitest-environment jsdom
//
// #5438 (ADR 0222 §5): the booster draft's pages. The create form, the
// invite page, the draft's lobby, the pick and the finished pool, drawn
// from the wire as docs/lobby.md and docs/protocol.md give it.

import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { tick } from "svelte";

import Draft from "./Draft.svelte";
import {
  draftOfMatch,
  rememberDraftSeat,
  storedDraftSeat,
  type DraftCard,
  type DraftView,
} from "../lib/draft";
import { clearArchetypeCache } from "../lib/draftArchetypes";
import { ratingsPref } from "../lib/draftRatings.svelte";
import { PACKS_ARE_APPROXIMATIONS } from "../lib/draftSets";
import { L } from "../lib/labels";
import { currentSession, sessionFromOAuth, setSession } from "../lib/session";
import { cleanup, flushSync, render } from "../lib/test/render.svelte";

const ID = "6f1c2a9e-0000-4000-8000-000000000000";
const realFetch = globalThis.fetch;

// ---- A fetch that answers by path, and remembers what it was asked ----

interface Call {
  url: string;
  method: string;
  body: Record<string, unknown> | undefined;
  headers: Record<string, string>;
  credentials: RequestCredentials | undefined;
}
type Answer = { status?: number; body?: unknown };
let calls: Call[] = [];

function serve(routes: Record<string, Answer>): void {
  calls = [];
  globalThis.fetch = vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) => {
    const url = String(input);
    const method = init.method ?? "GET";
    calls.push({
      url,
      method,
      body: init.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : undefined,
      headers: (init.headers ?? {}) as Record<string, string>,
      credentials: init.credentials,
    });
    // The site header asks for things of its own; they get an empty answer.
    const a = routes[`${method} ${url}`] ?? routes[`${method} ${url.split("?")[0]}`] ?? {};
    const status = a.status ?? 200;
    return new Response(status === 204 ? null : JSON.stringify(a.body ?? {}), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  }) as never;
}
const sent = (method: string, path: string): Call[] =>
  calls.filter((c) => c.method === method && c.url.split("?")[0] === path);

// jsdom has none; the pick bar's height is read with it (#8884).
class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
(globalThis as { ResizeObserver?: unknown }).ResizeObserver ??= FakeObserver;

// ---- A WebSocket that the test drives ----

class FakeSocket {
  static opened: FakeSocket[] = [];
  static readonly OPEN = 1;
  readyState = 1;
  sent: string[] = [];
  private listeners: Record<string, ((ev: unknown) => void)[]> = {};
  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }
  addEventListener(type: string, fn: (ev: unknown) => void): void {
    (this.listeners[type] ??= []).push(fn);
  }
  removeEventListener(type: string, fn: (ev: unknown) => void): void {
    this.listeners[type] = (this.listeners[type] ?? []).filter((f) => f !== fn);
  }
  send(data: string): void {
    this.sent.push(data);
  }
  close(): void {
    this.readyState = 3;
  }
  emit(type: string, ev: unknown): void {
    for (const fn of [...(this.listeners[type] ?? [])]) fn(ev);
  }
  frame(kind: string, payload: unknown, id = "srv"): void {
    this.emit("message", { data: JSON.stringify({ v: 0, kind, id, payload }) });
    flushSync();
  }
  drop(code: number, reason = ""): void {
    this.readyState = 3;
    this.emit("close", { code, reason });
    flushSync();
  }
  selects(): { round: number; pick: number; cards: string[] }[] {
    return this.sent
      .map((s) => JSON.parse(s))
      .filter((f) => f.kind === "draft_select")
      .map((f) => f.payload);
  }
  picks(): { id: string; payload: { cards: string[] } }[] {
    return this.sent.map((s) => JSON.parse(s)).filter((f) => f.kind === "draft_pick");
  }
}
const socket = (): FakeSocket => FakeSocket.opened[FakeSocket.opened.length - 1];

/** Drags a card of the pack onto the Sideboard. */
function dragToSide(c: HTMLElement, from: HTMLElement): void {
  const pointer = (target: Element | Window, type: string, x: number, y: number): void => {
    const ev = new MouseEvent(type, { bubbles: true, cancelable: true, clientX: x, clientY: y });
    Object.defineProperty(ev, "pointerId", { value: 1 });
    Object.defineProperty(ev, "pointerType", { value: "mouse" });
    target.dispatchEvent(ev);
    flushSync();
  };
  const sideArea = c.querySelector('[data-testid="draft-picks-side"]')!;
  document.elementFromPoint = () => sideArea;
  try {
    pointer(from, "pointerdown", 10, 10);
    pointer(window, "pointermove", 200, 300);
    pointer(window, "pointerup", 200, 300);
  } finally {
    delete (document as { elementFromPoint?: unknown }).elementFromPoint;
  }
}

async function settle(): Promise<void> {
  for (let i = 0; i < 4; i++) {
    await tick();
    await new Promise((r) => setTimeout(r, 0));
  }
  flushSync();
}

beforeEach(() => {
  localStorage.clear();
  FakeSocket.opened = [];
  vi.stubGlobal("WebSocket", FakeSocket);
  location.hash = "";
});

afterEach(() => {
  cleanup();
  globalThis.fetch = realFetch;
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.useRealTimers();
});

const text = (el: Element | null | undefined): string =>
  (el?.textContent ?? "").replace(/\s+/g, " ").trim();
const main = (c: HTMLElement): HTMLElement => c.querySelector("main")!;
const button = (c: HTMLElement, name: string): HTMLButtonElement => {
  const b = [...c.querySelectorAll<HTMLButtonElement>("main button")].find(
    (el) => text(el) === name || el.getAttribute("aria-label") === name,
  );
  if (!b) throw new Error(`no button named "${name}"`);
  return b;
};
const cardButtons = (c: HTMLElement): HTMLButtonElement[] => [
  ...c.querySelectorAll<HTMLButtonElement>(`[aria-label="${L.draftPack}"] button`),
];
// A drag swallows the click that follows it for 60 ms (draftDrag). A test that
// drags waits that out, or the next test's first click is the one eaten.
const afterDrag = (): Promise<void> => new Promise((r) => setTimeout(r, 80));

const click = (el: Element): void => {
  el.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  flushSync();
};

// ---- Fixtures ----

const SETS = {
  sets: [
    {
      code: "new",
      name: "Newest Set",
      released: "2026-09-01",
      booster: "play",
      cards: 270,
      draftable: false,
      blockers: ["Card One"],
    },
    {
      code: "blb",
      name: "Bloomburrow",
      released: "2024-08-02",
      booster: "play",
      cards: 261,
      draftable: true,
      blockers: [],
    },
    {
      code: "dmu",
      name: "Dominaria United",
      released: "2022-09-09",
      booster: "draft",
      cards: 250,
      draftable: true,
      blockers: [],
    },
  ],
  draftable: 2,
};

function card(id: string, name: string, over: Partial<DraftCard> = {}): DraftCard {
  return {
    id,
    name,
    scryfall_id: `sf-${id}`,
    rarity: "common",
    colors: ["U"],
    mana_cost: "{1}{U}",
    mana_value: 2,
    type_line: "Creature — Rat Rogue",
    ...over,
  };
}

const PACK = [
  card("c1", "Shoreline Looter"),
  card("c2", "Bonecache Overseer", { colors: ["B"], mana_cost: "{2}{B}", mana_value: 3 }),
  card("c3", "Fountainport Bell", {
    colors: [],
    mana_cost: "{1}",
    mana_value: 1,
    type_line: "Artifact",
  }),
];

function view(over: Partial<DraftView> = {}): DraftView {
  return {
    id: ID,
    name: "Friday draft",
    set: "blb",
    set_name: "Bloomburrow",
    booster: "play",
    mode: "pick_one",
    seats: 4,
    solo: false,
    state: "picking",
    seq: 12,
    round: 2,
    rounds: 3,
    pick: 5,
    picks_in_round: 14,
    take: 1,
    passing: "right",
    pick_seconds: 60,
    deadline: "2026-11-11T19:00:45Z",
    now: "2026-11-11T19:00:02Z",
    you: 0,
    players: [
      { seat: 0, name: "Ian", host: true, connected: true, picking: true, picked: 4 },
      { seat: 1, name: "Bot 1", bot: true, connected: true, picking: false, picked: 5 },
      { seat: 2, name: "Sam", connected: false, picking: true, picked: 4 },
      { seat: 3, name: "Bot 3", bot: true, connected: true, picking: true, picked: 4 },
    ],
    pack: PACK,
    picks: [card("p1", "Thundertrap Trainer")],
    ...over,
  };
}

/** Mount the draft's own page for a browser that holds a seat, and feed it a view. */
async function room(v: DraftView | null = view()): Promise<HTMLElement> {
  serve({});
  rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
  const { container } = render(Draft as never, { id: ID } as never);
  await settle();
  if (v) socket().frame("draft", v);
  return container;
}

// ---- The create form ----

describe("the create form", () => {
  it("lists only the draftable sets, newest first, and says what a pack is", async () => {
    serve({ "GET /draft/sets": { body: SETS } });
    const { container } = render(Draft as never, {} as never);
    await settle();

    expect(text(container.querySelector("h1"))).toBe(L.draftNewTitle);
    const options = [...container.querySelectorAll<HTMLOptionElement>("#draft-set option")];
    expect(options.map((o) => o.value)).toEqual(["blb", "dmu"]);
    expect(text(options[0])).toContain("Bloomburrow");
    expect(text(options[0])).toContain(L.draftPlayBooster);
    expect(text(options[1])).toContain(L.draftDraftBooster);
    expect(text(main(container))).not.toContain("Newest Set");

    expect(text(container.querySelector('[data-testid="packs-approximate"]'))).toBe(
      PACKS_ARE_APPROXIMATIONS,
    );
    // A visitor with no sign-in is told what they get: bots in every other seat.
    const note = text(container.querySelector('[data-testid="bots-note"]'));
    expect(note).toContain("solo draft");
    expect(note).toContain("every other seat is a bot");
    // The seats run 2 to 8, and both modes are explained.
    expect(
      [...container.querySelectorAll<HTMLOptionElement>("#draft-seats option")].map((o) => o.value),
    ).toEqual(["2", "3", "4", "5", "6", "7", "8"]);
    const modes = [...container.querySelectorAll(".mode")].map(text);
    expect(modes[0]).toContain(L.draftPickOne);
    expect(modes[0]).toContain("one card from each pack");
    expect(modes[1]).toContain(L.draftPickTwo);
    expect(modes[1]).toContain("two cards from each pack");
    expect(text(main(container))).not.toMatch(/\bpod\b/i);
  });

  it("offers pick two first at four seats, and keeps a choice the person made", async () => {
    serve({ "GET /draft/sets": { body: SETS } });
    const { container } = render(Draft as never, {} as never);
    await settle();
    const radio = (v: string) =>
      container.querySelector<HTMLInputElement>(`input[name="draft-mode"][value="${v}"]`)!;
    const seats = container.querySelector<HTMLSelectElement>("#draft-seats")!;
    const setSeats = (n: number): void => {
      seats.value = String(n);
      seats.dispatchEvent(new Event("change", { bubbles: true }));
      flushSync();
    };
    expect(seats.value).toBe("8");
    expect(radio("pick_one").checked).toBe(true);
    setSeats(4);
    expect(radio("pick_two").checked).toBe(true);
    setSeats(6);
    expect(radio("pick_one").checked).toBe(true);
    // Either mode is allowed at any size: a choice sticks.
    radio("pick_two").checked = true;
    radio("pick_two").dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    setSeats(8);
    expect(radio("pick_two").checked).toBe(true);
  });

  it("posts the chosen values, keeps the seat token and opens the draft", async () => {
    serve({
      "GET /draft/sets": { body: SETS },
      "POST /draft": {
        status: 201,
        body: {
          token: "seat-token",
          expires_at: "2099-01-01T00:00:00Z",
          draft: view({ state: "lobby" }),
        },
      },
    });
    const { container } = render(Draft as never, { set: "dmu" } as never);
    await settle();

    // The sets page's link chose the set.
    const set = container.querySelector<HTMLSelectElement>("#draft-set")!;
    expect(set.value).toBe("dmu");
    const seats = container.querySelector<HTMLSelectElement>("#draft-seats")!;
    seats.value = "4";
    seats.dispatchEvent(new Event("change", { bubbles: true }));
    const name = container.querySelector<HTMLInputElement>("#draft-name")!;
    name.value = "Friday draft";
    name.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();

    expect(text(button(container, L.draftCreate))).toBe(L.draftCreate);
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();

    const post = sent("POST", "/draft");
    expect(post).toHaveLength(1);
    expect(post[0].body).toEqual({ set: "dmu", mode: "pick_two", seats: 4, name: "Friday draft" });
    // The cookie rides along, so a signed-in person is recognised; the
    // seat token is the answer's, never a bearer on the way in.
    expect(post[0].credentials).toBe("same-origin");
    expect(post[0].headers.Authorization).toBeUndefined();
    expect(storedDraftSeat(ID)?.token).toBe("seat-token");
    expect(location.hash).toBe(`#/draft/${ID}`);
  });

  it("offers timed or untimed deck building, timed for 15 minutes by default", async () => {
    serve({ "GET /draft/sets": { body: SETS } });
    const { container } = render(Draft as never, {} as never);
    await settle();
    const radio = (v: string) =>
      container.querySelector<HTMLInputElement>(`input[name="draft-build-time"][value="${v}"]`)!;
    const minutes = (): HTMLSelectElement | null =>
      container.querySelector<HTMLSelectElement>("#draft-build-minutes");
    expect(radio("timed").checked).toBe(true);
    expect(radio("untimed").checked).toBe(false);
    expect(minutes()!.value).toBe("15");
    expect([...minutes()!.options].map((o) => o.value)).toEqual(
      Array.from({ length: 29 }, (_, i) => String(i + 2)),
    );
    expect(container.textContent).toContain(L.draftBuildTime);
    expect(container.textContent).toContain(L.draftBuildTimed);
    expect(container.textContent).toContain(L.draftBuildUntimed);
    // Untimed has no length to choose.
    radio("untimed").checked = true;
    radio("untimed").dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    expect(radio("untimed").checked).toBe(true);
    expect(minutes()).toBeNull();
  });

  it("posts build_seconds for a chosen length, and build_untimed for an untimed draft", async () => {
    serve({
      "GET /draft/sets": { body: SETS },
      "POST /draft": {
        status: 201,
        body: {
          token: "seat-token",
          expires_at: "2099-01-01T00:00:00Z",
          draft: view({ state: "lobby" }),
        },
      },
    });
    const { container } = render(Draft as never, { set: "dmu" } as never);
    await settle();
    const submit = async (): Promise<void> => {
      container
        .querySelector("form")!
        .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
      await settle();
    };
    const radio = (v: string) =>
      container.querySelector<HTMLInputElement>(`input[name="draft-build-time"][value="${v}"]`)!;

    const minutes = container.querySelector<HTMLSelectElement>("#draft-build-minutes")!;
    minutes.value = "20";
    minutes.dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    await submit();
    const first = sent("POST", "/draft")[0].body as Record<string, unknown>;
    expect(first).toMatchObject({ set: "dmu", build_seconds: 1200 });
    expect(first).not.toHaveProperty("build_untimed");

    location.hash = "#/draft";
    await settle();
    const again = container.querySelector("form");
    expect(again).not.toBeNull();
    radio("untimed").checked = true;
    radio("untimed").dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    await submit();
    const last = sent("POST", "/draft").at(-1)!.body as Record<string, unknown>;
    expect(last.build_untimed).toBe(true);
    expect(last).not.toHaveProperty("build_seconds");
  });

  it("says so when the link's set cannot be drafted, and picks one that can", async () => {
    serve({ "GET /draft/sets": { body: SETS } });
    const { container } = render(Draft as never, { set: "new" } as never);
    await settle();
    expect(text(main(container))).toContain("That set can’t be drafted yet");
    expect(container.querySelector<HTMLSelectElement>("#draft-set")!.value).toBe("blb");
  });

  it("shows the server's sentence when the server is full", async () => {
    serve({
      "GET /draft/sets": { body: SETS },
      "POST /draft": {
        status: 503,
        body: {
          error: "The server is full right now. Please try again in a few minutes.",
          code: "server_full",
        },
      },
    });
    const { container } = render(Draft as never, {} as never);
    await settle();
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(text(container.querySelector('[role="alert"]'))).toContain(
      "The server is full right now. Please try again in a few minutes.",
    );
    expect(location.hash).toBe("");
    expect(button(container, L.draftCreate).disabled).toBe(false);
  });

  it("points at the sets page when the server says the set is not draftable", async () => {
    serve({
      "GET /draft/sets": { body: SETS },
      "POST /draft": {
        status: 422,
        body: { error: "that set cannot be drafted yet", code: "set_not_draftable" },
      },
    });
    const { container } = render(Draft as never, {} as never);
    await settle();
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    const alert = container.querySelector('[role="alert"]')!;
    expect(text(alert)).toContain("that set cannot be drafted yet");
    expect(alert.querySelector("a")?.getAttribute("href")).toBe("#/draft/sets");
  });

  it("has no form when no set is ready", async () => {
    serve({ "GET /draft/sets": { body: { sets: [SETS.sets[0]], draftable: 0 } } });
    const { container } = render(Draft as never, {} as never);
    await settle();
    expect(container.querySelector("form")).toBeNull();
    expect(text(main(container))).toContain("No set can be drafted yet.");
  });

  it("offers the way back to a draft this browser holds a seat in", async () => {
    serve({ "GET /draft/sets": { body: SETS } });
    rememberDraftSeat(ID, { token: "t", expires_at: "2099-01-01T00:00:00Z" });
    const { container } = render(Draft as never, {} as never);
    await settle();
    const back = [...container.querySelectorAll<HTMLAnchorElement>("main a")].find((a) =>
      text(a).includes(L.draftReturn),
    );
    expect(back?.getAttribute("href")).toBe(`#/draft/${ID}`);
  });
});

// ---- A cube as the pack source (ADR 0222 §8, #5441) ----

// #9237: the server refuses a create that would end a draft other people
// are in, and names it; the page asks, and sends the id back on a yes.
describe("a create that would end a running draft", () => {
  const RUNNING = "0d000000-0000-4000-8000-000000000001";
  const refused = (others: number): Answer => ({
    status: 409,
    body: {
      error: "you already have a draft going with other people in it",
      code: "draft_running",
      running: { id: RUNNING, name: "Thursday draft", others },
    },
  });
  const made: Answer = {
    status: 201,
    body: {
      token: "seat-token",
      expires_at: "2099-01-01T00:00:00Z",
      draft: view({ state: "lobby" }),
    },
  };
  const dialog = (c: HTMLElement): HTMLElement | null =>
    c.querySelector(`[role="dialog"][aria-label="${L.draftReplaceDialog}"]`);
  const inDialog = (c: HTMLElement, name: string): HTMLElement =>
    [...dialog(c)!.querySelectorAll("button")].find((b) => text(b) === name)!;

  async function ask(others = 2): Promise<{ c: HTMLElement; routes: Record<string, Answer> }> {
    const routes: Record<string, Answer> = {
      "GET /draft/sets": { body: SETS },
      "POST /draft": refused(others),
    };
    serve(routes);
    rememberDraftSeat(RUNNING, { token: "old", expires_at: "2099-01-01T00:00:00Z" });
    const { container: c } = render(Draft as never, {} as never);
    await settle();
    expect(dialog(c)).toBeNull();
    c.querySelector("form")!.dispatchEvent(
      new Event("submit", { bubbles: true, cancelable: true }),
    );
    await settle();
    return { c, routes };
  }

  it("asks first, and a no sends nothing", async () => {
    const { c } = await ask();
    expect(text(dialog(c)!.querySelector("h2"))).toBe("End “Thursday draft”?");
    expect(text(dialog(c)!.querySelector("p"))).toBe(
      "You created that draft, and 2 other people are in it. You can have one draft going at a time, so creating this one ends that one for everyone.",
    );
    expect(document.activeElement).toBe(inDialog(c, L.draftReplaceKeep));
    expect(main(c).querySelector('[role="alert"]')).toBeNull();
    click(inDialog(c, L.draftReplaceKeep));
    await settle();
    expect(dialog(c)).toBeNull();
    expect(sent("POST", "/draft")).toHaveLength(1);
    expect(storedDraftSeat(RUNNING)?.token).toBe("old");
    expect(button(c, L.draftCreate).disabled).toBe(false);
  });

  it("names the draft it may end on a yes, and forgets the old seat", async () => {
    const { c, routes } = await ask(1);
    expect(text(dialog(c)!.querySelector("p"))).toContain("1 other person is in it.");
    routes["POST /draft"] = made;
    click(inDialog(c, L.draftReplaceConfirm));
    await settle();
    const posts = sent("POST", "/draft");
    expect(posts).toHaveLength(2);
    expect(posts[0].body).not.toHaveProperty("replace");
    expect(posts[1].body).toEqual({ ...posts[0].body, replace: RUNNING });
    expect(storedDraftSeat(RUNNING)).toBeNull();
    expect(location.hash).toBe(`#/draft/${ID}`);
  });
});

describe("the create form, for a cube", () => {
  const USER = "6f9619ff-8b86-4011-b42d-00c04fc964ff";
  const BIG = "11111111-0000-4000-8000-000000000000";
  const SMALL = "22222222-0000-4000-8000-000000000000";
  const BLOCKED = "33333333-0000-4000-8000-000000000000";
  const cubeCheck = (cards: number, over: Record<string, unknown> = {}) => ({
    cards,
    unknown: [],
    not_full: [],
    repeated: [],
    too_large: false,
    ready: true,
    max_seats: Math.min(8, Math.floor(cards / 45)),
    ...over,
  });
  const CUBES = {
    cubes: [
      {
        id: BLOCKED,
        name: "Blocked cube",
        singleton: true,
        check: cubeCheck(400, { ready: false, not_full: ["Not Built"] }),
        updated_at: "2026-11-11T19:02:11Z",
      },
      {
        id: SMALL,
        name: "Small cube",
        singleton: true,
        check: cubeCheck(200),
        updated_at: "2026-11-11T19:02:11Z",
      },
      {
        id: BIG,
        name: "Vintage cube",
        singleton: true,
        check: cubeCheck(540),
        updated_at: "2026-11-11T19:02:11Z",
      },
    ],
    max_cubes: 20,
    max_cards: 1080,
    max_name_length: 60,
    pack_size: 15,
    min_pack_size: 9,
    max_pack_size: 20,
    packs_per_seat: 3,
  };
  const made = {
    status: 201,
    body: {
      token: "seat-token",
      expires_at: "2099-01-01T00:00:00Z",
      draft: view({
        state: "lobby",
        set: "",
        set_name: "Vintage cube",
        booster: "cube",
        cube: true,
      }),
    },
  };
  const signIn = (): void =>
    setSession({
      ...sessionFromOAuth({ token: "tok", expiresAt: "2099-01-01T00:00:00Z", userID: USER }),
    });
  const pick = (el: HTMLSelectElement, value: string): void => {
    el.value = value;
    el.dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
  };
  const radio = (c: HTMLElement, value: string): HTMLInputElement =>
    c.querySelector<HTMLInputElement>(`input[name="draft-source"][value="${value}"]`)!;

  afterEach(() => setSession(null));

  it("gives a visitor a set and no cube, whatever the link says", async () => {
    serve({ "GET /draft/sets": { body: SETS }, "POST /draft": made });
    const { container } = render(Draft as never, { cube: BIG } as never);
    await settle();
    expect(sent("GET", "/me/cubes")).toHaveLength(0);
    expect(radio(container, "cube")).toBeNull();
    expect(container.querySelector("#draft-cube")).toBeNull();
    expect(container.querySelector<HTMLSelectElement>("#draft-set")!.value).toBe("blb");
    expect(text(container.querySelector('[data-testid="cube-needs-sign-in"]'))).toBe(
      "Signed in, you can also draft a cube: your own list of cards.",
    );
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(sent("POST", "/draft")[0].body).toEqual({ set: "blb", mode: "pick_one", seats: 8 });
  });

  it("offers a signed-in person a set or one of their cubes, a set first", async () => {
    signIn();
    serve({ "GET /draft/sets": { body: SETS }, "GET /me/cubes": { body: CUBES } });
    const { container } = render(Draft as never, {} as never);
    await settle();
    expect(radio(container, "set").checked).toBe(true);
    expect(radio(container, "cube").checked).toBe(false);
    expect(text(radio(container, "cube").closest("label"))).toContain(L.draftSourceCube);
    expect(container.querySelector("#draft-set")).not.toBeNull();
    expect(container.querySelector("#draft-cube")).toBeNull();
    expect(container.querySelector('[data-testid="packs-approximate"]')).not.toBeNull();

    radio(container, "cube").checked = true;
    radio(container, "cube").dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    expect(container.querySelector("#draft-set")).toBeNull();
    const cube = container.querySelector<HTMLSelectElement>("#draft-cube")!;
    // The first cube that can be drafted is chosen; one that cannot is listed, disabled.
    expect(cube.value).toBe(SMALL);
    const options = [...cube.options];
    expect(options.map((o) => o.disabled)).toEqual([true, false, false]);
    expect(text(options[0])).toBe("Blocked cube (400 cards, 1 card blocks it)");
    expect(container.querySelector<HTMLSelectElement>("#draft-pack-size")!.value).toBe("15");
    // A cube's packs approximate no retail product.
    expect(container.querySelector('[data-testid="packs-approximate"]')).toBeNull();
  });

  it("posts the cube and the pack size, and opens the draft", async () => {
    signIn();
    serve({
      "GET /draft/sets": { body: SETS },
      "GET /me/cubes": { body: CUBES },
      "POST /draft": made,
    });
    const { container } = render(Draft as never, { cube: BIG } as never);
    await settle();
    // The My cubes page's link chose the cube.
    expect(radio(container, "cube").checked).toBe(true);
    expect(container.querySelector<HTMLSelectElement>("#draft-cube")!.value).toBe(BIG);
    pick(container.querySelector<HTMLSelectElement>("#draft-pack-size")!, "12");
    pick(container.querySelector<HTMLSelectElement>("#draft-seats")!, "4");
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    const post = sent("POST", "/draft");
    expect(post).toHaveLength(1);
    expect(post[0].body).toEqual({ cube: BIG, pack_size: 12, mode: "pick_two", seats: 4 });
    expect(location.hash).toBe(`#/draft/${ID}`);
  });

  it("says so before the server would when the cube is too small for the seats", async () => {
    signIn();
    serve({
      "GET /draft/sets": { body: SETS },
      "GET /me/cubes": { body: CUBES },
      "POST /draft": made,
    });
    const { container } = render(Draft as never, { cube: SMALL } as never);
    await settle();
    // 8 seats x 3 packs x 15 cards is 360; the cube has 200.
    expect(text(container.querySelector('[data-testid="cube-too-small"]'))).toBe(
      "Small cube has 200 cards. 8 seats with packs of 15 need 360: choose fewer seats or smaller packs.",
    );
    expect(button(container, L.draftCreate).disabled).toBe(true);
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(sent("POST", "/draft")).toHaveLength(0);

    pick(container.querySelector<HTMLSelectElement>("#draft-seats")!, "4");
    expect(container.querySelector('[data-testid="cube-too-small"]')).toBeNull();
    expect(button(container, L.draftCreate).disabled).toBe(false);
  });

  it("lets a signed-in person draft a cube when no set is ready", async () => {
    signIn();
    serve({
      "GET /draft/sets": { body: { sets: [SETS.sets[0]], draftable: 0 } },
      "GET /me/cubes": { body: CUBES },
    });
    const { container } = render(Draft as never, {} as never);
    await settle();
    expect(container.querySelector("form")).not.toBeNull();
    expect(text(container.querySelector('[data-testid="no-sets"]'))).toContain(
      "No set can be drafted yet.",
    );
    expect(button(container, L.draftCreate).disabled).toBe(true);
    radio(container, "cube").checked = true;
    radio(container, "cube").dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    pick(container.querySelector<HTMLSelectElement>("#draft-seats")!, "4");
    expect(button(container, L.draftCreate).disabled).toBe(false);
  });

  it("points at My cubes when the person has none", async () => {
    signIn();
    serve({
      "GET /draft/sets": { body: SETS },
      "GET /me/cubes": { body: { ...CUBES, cubes: [] } },
    });
    const { container } = render(Draft as never, { cube: BIG } as never);
    await settle();
    const none = container.querySelector('[data-testid="no-cubes"]')!;
    expect(text(none)).toContain("You have no cubes yet.");
    expect(none.querySelector("a")?.getAttribute("href")).toBe("#/cubes");
    expect(button(container, L.draftCreate).disabled).toBe(true);
  });

  it("shows the server's sentence when it refuses the cube", async () => {
    signIn();
    serve({
      "GET /draft/sets": { body: SETS },
      "GET /me/cubes": { body: CUBES },
      "POST /draft": {
        status: 422,
        body: {
          error: '"Vintage cube" cannot be drafted yet. Open it in My cubes and drop or fix: X.',
          code: "cube_not_ready",
        },
      },
    });
    const { container } = render(Draft as never, { cube: BIG } as never);
    await settle();
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(text(main(container).querySelector('[role="alert"]'))).toContain(
      "cannot be drafted yet. Open it in My cubes",
    );
  });
});

describe("a cube draft's lobby", () => {
  it("names the cube, and says how its packs are made in place of the retail note", async () => {
    const c = await room(
      view({ state: "lobby", set: "", set_name: "Vintage cube", booster: "cube", cube: true }),
    );
    const chips = [...c.querySelectorAll(".chips .chip")].map(text);
    expect(chips).toContain("Vintage cube");
    expect(chips).toContain("cube");
    expect(c.querySelector('[data-testid="packs-approximate"]')).toBeNull();
    expect(text(c.querySelector('[data-testid="packs-cube"]'))).toContain(
      "The packs are cut from Vintage cube",
    );
  });

  it("keeps the retail note for a set's draft", async () => {
    const c = await room(view({ state: "lobby" }));
    expect(text(c.querySelector('[data-testid="packs-approximate"]'))).toBe(
      PACKS_ARE_APPROXIMATIONS,
    );
    expect(c.querySelector('[data-testid="packs-cube"]')).toBeNull();
  });
});

// ---- The invite page ----

describe("the invite page", () => {
  const PREVIEW = {
    id: ID,
    name: "Friday draft",
    set: "blb",
    set_name: "Bloomburrow",
    mode: "pick_two",
    seats: 8,
    taken: 3,
    state: "lobby",
    host: "Ian",
  };

  it("shows the draft, asks a guest for a name, joins and connects to the seat", async () => {
    serve({
      [`GET /draft/${ID}`]: { body: PREVIEW },
      [`POST /draft/${ID}/join`]: {
        body: {
          token: "joined-token",
          expires_at: "2099-01-01T00:00:00Z",
          draft: view({ state: "lobby" }),
        },
      },
    });
    const { container } = render(Draft as never, { id: ID, invite: "AbC" } as never);
    await settle();

    expect(sent("GET", `/draft/${ID}`)[0].url).toBe(`/draft/${ID}?invite=AbC`);
    expect(text(container.querySelector("h1"))).toBe("Friday draft");
    const facts = text(container.querySelector('[data-testid="draft-preview"]'));
    expect(facts).toContain("Bloomburrow");
    expect(facts).toContain(L.draftPickTwo);
    expect(facts).toContain("3 of 8 taken");
    expect(facts).toContain("Ian");
    expect(FakeSocket.opened).toHaveLength(0);

    const name = container.querySelector<HTMLInputElement>("#draft-guest-name")!;
    expect(container.querySelector('label[for="draft-guest-name"]')?.textContent).toBe(
      L.draftGuestName,
    );
    name.value = "Sam";
    name.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    expect(text(button(container, L.draftJoin))).toBe(L.draftJoin);
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();

    expect(sent("POST", `/draft/${ID}/join`)[0].body).toEqual({ invite: "AbC", name: "Sam" });
    expect(storedDraftSeat(ID)?.token).toBe("joined-token");
    expect(socket().url).toContain(`/draft/${ID}/ws?token=joined-token`);
  });

  it("says plainly when the invite leads nowhere", async () => {
    serve({ [`GET /draft/${ID}`]: { status: 404, body: { error: "not found" } } });
    const { container } = render(Draft as never, { id: ID, invite: "old" } as never);
    await settle();
    expect(text(container.querySelector("h1"))).toBe(L.draftGone);
    expect(container.querySelector("form")).toBeNull();
    expect(text(main(container))).toContain(L.draftNewDraft);
  });

  it("shows the server's reason when the draft is full", async () => {
    serve({
      [`GET /draft/${ID}`]: { body: { ...PREVIEW, taken: 8 } },
      [`POST /draft/${ID}/join`]: {
        status: 409,
        body: { error: "every seat is taken", code: "draft_full" },
      },
    });
    const { container } = render(Draft as never, { id: ID, invite: "AbC" } as never);
    await settle();
    container
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(text(container.querySelector('[role="alert"]'))).toContain("every seat is taken");
    expect(FakeSocket.opened).toHaveLength(0);
  });

  it("has nothing to join with for a link with no invite and no seat", async () => {
    serve({});
    const { container } = render(Draft as never, { id: ID } as never);
    await settle();
    expect(text(container.querySelector("h1"))).toBe(L.draftGone);
    expect(FakeSocket.opened).toHaveLength(0);
    expect(sent("GET", `/draft/${ID}`)).toHaveLength(0);
  });
});

// ---- The draft's lobby ----

describe("the draft lobby", () => {
  const lobby = (over: Partial<DraftView> = {}): DraftView =>
    view({
      state: "lobby",
      round: 0,
      pick: 0,
      take: 0,
      pack: undefined,
      picks: [],
      deadline: undefined,
      now: undefined,
      seats: 4,
      invite: "AbC",
      players: [
        { seat: 0, name: "Ian", host: true, connected: true },
        { seat: 1, name: "Sam", connected: true },
      ],
      ...over,
    });

  it("dials the draft socket with the stored seat token", async () => {
    await room(null);
    expect(FakeSocket.opened).toHaveLength(1);
    expect(socket().url).toMatch(new RegExp(`^wss?://[^/]+/draft/${ID}/ws\\?token=seat-token$`));
  });

  it("shows the seats taken and open, and gives the host the invite link and Start", async () => {
    const c = await room(lobby());
    const seats = [...c.querySelectorAll(`[aria-label="${L.draftSeats}"] li`)].map(text);
    expect(seats).toHaveLength(4);
    expect(seats[0]).toContain("Ian");
    expect(seats[0]).toContain("you");
    expect(seats[0]).toContain("host");
    expect(seats[1]).toContain("Sam");
    expect(seats[2]).toContain("Open seat");
    expect(seats[2]).toContain("a bot will sit here");

    const link = c.querySelector<HTMLInputElement>(`[aria-label="${L.draftInviteLink}"]`)!;
    expect(link.value).toContain(`#/draft/${ID}?invite=AbC`);
    expect(link.readOnly).toBe(true);

    const write = vi.fn(async () => {});
    vi.stubGlobal("navigator", { ...navigator, clipboard: { writeText: write } });
    click(button(c, L.draftCopyInvite));
    await settle();
    expect(write).toHaveBeenCalledWith(link.value);
    expect(text(main(c))).toContain("Copied.");

    click(button(c, L.draftStart));
    await settle();
    const start = sent("POST", `/draft/${ID}/start`);
    expect(start).toHaveLength(1);
    expect(start[0].headers.Authorization).toBe("Bearer seat-token");
    expect(text(c.querySelector('[data-testid="packs-approximate"]'))).toBe(
      PACKS_ARE_APPROXIMATIONS,
    );
  });

  it("gives a solo draft no invite link", async () => {
    const c = await room(
      lobby({
        solo: true,
        invite: undefined,
        players: [{ seat: 0, name: "Player", host: true, connected: true }],
      }),
    );
    expect(c.querySelector(`[aria-label="${L.draftInviteLink}"]`)).toBeNull();
    expect(text(main(c))).not.toContain(L.draftCopyInvite);
    expect(text(main(c))).toContain("solo draft");
    expect(text(button(c, L.draftStart))).toBe(L.draftStart);
  });

  it("gives a guest of the draft neither the link nor Start", async () => {
    const c = await room(lobby({ you: 1, invite: undefined }));
    expect(c.querySelector(`[aria-label="${L.draftInviteLink}"]`)).toBeNull();
    expect(text(main(c))).not.toContain(L.draftStart);
    expect(text(main(c))).toContain("Ian starts the draft");
  });

  it("leaves: posts with the seat token, forgets it and goes back to the form", async () => {
    const c = await room(lobby({ you: 1, invite: undefined }));
    click(button(c, L.draftLeave));
    await settle();
    const leave = sent("POST", `/draft/${ID}/leave`);
    expect(leave).toHaveLength(1);
    expect(leave[0].headers.Authorization).toBe("Bearer seat-token");
    expect(storedDraftSeat(ID)).toBeNull();
    expect(location.hash).toBe("#/draft");
  });
});

// ---- The pick ----

describe("the pick screen", () => {
  it("draws the pack as named buttons with the cards' images", async () => {
    const c = await room();
    const cards = cardButtons(c);
    expect(cards.map((b) => b.getAttribute("aria-label")!.split(",")[0])).toEqual([
      "Shoreline Looter",
      "Bonecache Overseer",
      "Fountainport Bell",
    ]);
    expect(cards.every((b) => b.getAttribute("aria-pressed") === "false")).toBe(true);
    // The public draft image route, never a session-gated one.
    const imgs = [...c.querySelectorAll<HTMLImageElement>(`[aria-label="${L.draftPack}"] img`)];
    expect(imgs.map((i) => i.getAttribute("src"))).toEqual(
      PACK.map((p) => `/draft/image/${p.scryfall_id}?size=normal`),
    );
    expect(text(c.querySelector('[data-testid="draft-progress"]'))).toBe(
      "Pack 2 of 3 · pick 5 of 14 · passing right to Bot 3",
    );
  });

  it("fills the width of a large screen, gutters kept, where the lobby keeps the site column (#5921)", async () => {
    const c = await room(view({ state: "lobby", pack: undefined, take: 0, picks: [] }));
    const page = (): HTMLElement => c.querySelector<HTMLElement>("main.site-page")!;
    expect(page().classList.contains("wide")).toBe(true);
    socket().frame("draft", view({ seq: 20 }));
    await settle();
    expect(page().classList.contains("full")).toBe(true);
    expect(page().classList.contains("wide")).toBe(false);
    // The Page's own rule: "full" has no max-width, the gutters stay.
    const css = readFileSync(join(__dirname, "../lib/components/Page.svelte"), "utf8");
    expect(css).toMatch(/\.site-page \{[^}]*padding: 32px var\(--page-gutter\) 64px;/);
    expect(css).not.toMatch(/\.site-page\.full \{[^}]*max-width/);
  });

  it("sends a draft_pick with the chosen card once it is confirmed", async () => {
    const c = await room();
    const confirm = button(c, "Pick 1 card");
    expect(confirm.disabled).toBe(true);
    click(cardButtons(c)[1]);
    expect(cardButtons(c)[1].getAttribute("aria-pressed")).toBe("true");
    expect(socket().picks()).toHaveLength(0);
    expect(confirm.disabled).toBe(false);
    click(confirm);
    const picks = socket().picks();
    expect(picks).toHaveLength(1);
    expect(picks[0].payload).toEqual({ cards: ["c2"] });
    // In flight: no second pick can be sent.
    expect(button(c, "Pick 1 card").disabled).toBe(true);
  });

  it("moves the choice with one card to take", async () => {
    const c = await room();
    click(cardButtons(c)[0]);
    click(cardButtons(c)[2]);
    expect(cardButtons(c).map((b) => b.getAttribute("aria-pressed"))).toEqual([
      "false",
      "false",
      "true",
    ]);
    click(button(c, "Pick 1 card"));
    expect(socket().picks()[0].payload).toEqual({ cards: ["c3"] });
  });

  it("picks at once on a double-click, and on Enter on the chosen card", async () => {
    let c = await room();
    cardButtons(c)[0].dispatchEvent(new MouseEvent("dblclick", { bubbles: true }));
    flushSync();
    expect(socket().picks()[0].payload).toEqual({ cards: ["c1"] });
    cleanup();

    FakeSocket.opened = [];
    c = await room();
    const enter = (): boolean =>
      cardButtons(c)[1].dispatchEvent(
        new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
      );
    // Enter on a card that is not chosen is left to the button (it chooses).
    expect(enter()).toBe(true);
    expect(socket().picks()).toHaveLength(0);
    click(cardButtons(c)[1]);
    expect(enter()).toBe(false);
    flushSync();
    expect(socket().picks()[0].payload).toEqual({ cards: ["c2"] });
  });

  it("needs two cards in pick two", async () => {
    const c = await room(view({ mode: "pick_two", take: 2 }));
    const confirm = button(c, "Pick 2 cards");
    expect(confirm.disabled).toBe(true);
    click(cardButtons(c)[0]);
    expect(confirm.disabled).toBe(true);
    click(confirm);
    expect(socket().picks()).toHaveLength(0);
    // A double-click never short-cuts a two-card pick.
    cardButtons(c)[1].dispatchEvent(new MouseEvent("dblclick", { bubbles: true }));
    flushSync();
    expect(socket().picks()).toHaveLength(0);

    click(cardButtons(c)[2]);
    expect(confirm.disabled).toBe(false);
    // A third choice replaces the oldest.
    click(cardButtons(c)[1]);
    expect(cardButtons(c).map((b) => b.getAttribute("aria-pressed"))).toEqual([
      "false",
      "true",
      "true",
    ]);
    click(confirm);
    expect(socket().picks()[0].payload).toEqual({ cards: ["c3", "c2"] });
  });

  it("takes one when one card is left in a pick-two pack", async () => {
    const c = await room(view({ mode: "pick_two", take: 1, pack: [PACK[0]] }));
    click(cardButtons(c)[0]);
    click(button(c, "Pick 1 card"));
    expect(socket().picks()[0].payload).toEqual({ cards: ["c1"] });
  });

  it("shows a refusal and lets the person choose again", async () => {
    const c = await room();
    click(cardButtons(c)[0]);
    click(button(c, "Pick 1 card"));
    socket().frame(
      "error",
      { code: "draft_pick_refused", message: "that card is not in your pack" },
      socket().picks()[0].id,
    );
    expect(text(c.querySelector('[role="alert"]'))).toContain("that card is not in your pack");
    expect(cardButtons(c)[0].disabled).toBe(false);
    expect(button(c, "Pick 1 card").disabled).toBe(false);
  });

  it("does not carry a refused drag to the Sideboard into a later pick", async () => {
    const mine = card("p1", "Thundertrap Trainer");
    const c = await room(view({ picks: [mine] }));
    dragToSide(c, cardButtons(c)[0]);
    const sent = socket().picks();
    expect(sent).toHaveLength(1);
    expect(sent[0].payload).toEqual({ cards: [PACK[0].id] });
    await afterDrag();

    // The server refuses it: the card is still in the pack.
    socket().frame(
      "error",
      { code: "draft_pick_refused", message: "that card is not in your pack" },
      sent[0].id,
    );
    await settle();
    expect(localStorage.getItem(`cmdctrl.draftSplit.${ID}`)).toBeNull();

    // Picked the ordinary way later, it lands in Main, not the Sideboard.
    socket().frame("draft", view({ seq: 15, pack: undefined, take: 0, picks: [mine, PACK[0]] }));
    await settle();
    expect(text(c.querySelector('[data-testid="draft-picks-side"]'))).not.toContain(PACK[0].name);
    expect(text(c.querySelector('[data-testid="draft-picks-main"]'))).toContain(PACK[0].name);
  });

  it("waits for the others once the pick has landed, and names them", async () => {
    const c = await room();
    click(cardButtons(c)[0]);
    click(button(c, "Pick 1 card"));
    const after = view({
      seq: 13,
      pack: undefined,
      take: 0,
      picks: [card("p1", "Thundertrap Trainer"), PACK[0]],
    });
    after.players = after.players.map((p) => ({ ...p, picking: p.seat >= 2 }));
    socket().frame("draft", after);
    await settle();

    expect(c.querySelector(`[aria-label="${L.draftPack}"]`)).toBeNull();
    const waiting = c.querySelector('[data-testid="draft-waiting"]')!;
    expect(text(waiting)).toContain(L.draftWaiting);
    expect(text(waiting)).toContain("Waiting for Sam and Bot 3.");
    // Focus follows the pick to the line that says what happens next.
    expect(document.activeElement).toBe(waiting.querySelector("h3"));
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "Pick made. Waiting for Sam and Bot 3.",
    );
    // The picks list has the new card and a count.
    expect(text(c.querySelector("#draft-picks-h"))).toBe(`${L.draftYourPicks} 2`);
    expect(text(c.querySelector('[data-testid="draft-pool"]'))).toContain("Shoreline Looter");
  });

  it("groups the picks by colour, with mana value and a count", async () => {
    const picks = [
      card("p1", "Thundertrap Trainer", { mana_value: 2 }),
      card("p2", "Mindwhisker", { mana_value: 3, mana_cost: "{2}{U}" }),
      card("p3", "Forest", {
        colors: [],
        mana_cost: undefined,
        mana_value: 0,
        type_line: "Basic Land — Forest",
        basic: true,
      }),
      card("p4", "Forest", {
        colors: [],
        mana_cost: undefined,
        mana_value: 0,
        type_line: "Basic Land — Forest",
        basic: true,
      }),
    ];
    const c = await room(view({ picks }));
    const groups = [...c.querySelectorAll('[data-testid="draft-pool"] section')];
    expect(groups.map((g) => g.getAttribute("data-group"))).toEqual(["U", "land"]);
    expect(text(groups[0].querySelector("h3"))).toBe(`${L.draftGroupBlue} 2`);
    const rows = [...groups[0].querySelectorAll("li")];
    expect(rows.map((li) => text(li.querySelector(".mv")))).toEqual([
      "mana value 2",
      "mana value 3",
    ]);
    expect(rows.map((li) => text(li.querySelector(".name")))).toEqual([
      "Thundertrap Trainer",
      "Mindwhisker",
    ]);
    // The cost is drawn as pips with a name of their own.
    expect(rows[1].querySelector('[role="img"]')?.getAttribute("data-cost")).toBe("{2}{U}");
    expect(text(groups[1])).toContain("2× Forest");
    expect(text(c.querySelector("#draft-picks-h"))).toBe(`${L.draftYourPicks} 4`);
  });

  it("lists every seat with who is picking, who has picked and who is away", async () => {
    const c = await room();
    const rows = [...c.querySelectorAll<HTMLElement>(`[aria-label="${L.draftSeats}"] li`)];
    expect(rows.map((r) => r.dataset.status)).toEqual(["picking", "picked", "away", "picking"]);
    expect(text(rows[0])).toContain("Ian");
    expect(text(rows[1])).toContain("bot");
    expect(text(rows[1])).toContain("picked");
    expect(text(rows[1])).toContain("5 cards");
    expect(text(rows[2])).toContain("away");
  });

  it("counts the timer down from the server's clock and turns urgent in the last 10 seconds", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "performance", "Date"] });
    serve({});
    rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
    // The viewer's clock is years off; the count must not care.
    vi.setSystemTime(new Date("2031-05-05T00:00:00Z"));
    const { container: c } = render(Draft as never, { id: ID } as never);
    flushSync();
    socket().frame("draft", view());

    const timer = (): HTMLElement =>
      c.querySelector<HTMLElement>(`[aria-label="${L.draftTimer}"]`)!;
    expect(timer().getAttribute("role")).toBe("timer");
    expect(timer().dataset.seconds).toBe("43");
    expect(text(timer())).toContain("0:43");
    expect(timer().classList.contains("urgent")).toBe(false);

    vi.advanceTimersByTime(13_000);
    flushSync();
    expect(timer().dataset.seconds).toBe("30");
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "30 seconds left to pick.",
    );

    vi.advanceTimersByTime(20_000);
    flushSync();
    expect(timer().dataset.seconds).toBe("10");
    expect(timer().classList.contains("urgent")).toBe(true);
    expect(text(timer())).toContain("pick now");
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "10 seconds left to pick.",
    );

    // Between the marks the live region is left alone.
    vi.advanceTimersByTime(4_000);
    flushSync();
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "10 seconds left to pick.",
    );
    vi.advanceTimersByTime(60_000);
    flushSync();
    expect(timer().dataset.seconds).toBe("0");
  });

  it("asks before leaving a draft that is picking", async () => {
    const c = await room();
    click(button(c, L.draftLeave));
    await settle();
    expect(sent("POST", `/draft/${ID}/leave`)).toHaveLength(0);
    expect(text(main(c))).toContain("A bot takes your seat for the rest of the draft");
    click(button(c, L.draftStay));
    expect(text(main(c))).not.toContain("A bot takes your seat");
    click(button(c, L.draftLeave));
    click(button(c, L.draftLeaveConfirm));
    await settle();
    expect(sent("POST", `/draft/${ID}/leave`)).toHaveLength(1);
    expect(location.hash).toBe("#/draft");
  });
});

// ---- Hidden information ----

describe("another seat's cards (CR 905.1c)", () => {
  it("renders nothing about another seat but its name, status and count", async () => {
    // The server never sends these. A view that carried them anyway
    // must still draw none of them: the page reads only its own
    // `pack`, `picks` and `pool`.
    const leaky = view();
    const secret = [card("s1", "Secret Rare"), card("s2", "Hidden Bomb")];
    Object.assign(leaky.players[1], { pack: secret, picks: secret, pool: secret, cards: secret });
    Object.assign(leaky, { packs: [secret], others: secret });
    const c = await room(leaky);
    expect(text(c)).not.toContain("Secret Rare");
    expect(text(c)).not.toContain("Hidden Bomb");
    expect(c.innerHTML).not.toContain("sf-s1");
    const bot = text(c.querySelector(`[aria-label="${L.draftSeats}"] li[data-seat="1"]`));
    expect(bot).toBe("2 Bot 1 bot picked 5 cards");

    socket().frame("draft", { ...leaky, state: "done", seq: 99, pack: undefined, pool: [PACK[0]] });
    expect(text(c)).not.toContain("Secret Rare");
    expect(text(c)).toContain("Shoreline Looter");
  });

  it("reads cards only from the viewer's own pack, picks and pool", () => {
    // vitest runs from client/; under jsdom import.meta.url is no file URL.
    const here = join(process.cwd(), "src/routes");
    const dir = join(here, "../lib/components/draft");
    const files = [
      join(here, "Draft.svelte"),
      ...readdirSync(dir).map((f) => join(dir, f)),
      join(here, "../lib/draft.ts"),
      join(here, "../lib/draftSocket.ts"),
    ];
    expect(files.length).toBeGreaterThan(6);
    // Every `.pack`, `.picks` or `.pool` read is on the view itself (or
    // the previous and next view), never on a player or anything else.
    const VIEWS = new Set(["view", "prev", "next", "v"]);
    const reads: string[] = [];
    for (const file of files) {
      const src = readFileSync(file, "utf8");
      for (const m of src.matchAll(/([A-Za-z_$][\w$]*)\??\.(pack|picks|pool)\b/g)) {
        if (!VIEWS.has(m[1])) reads.push(`${file}: ${m[0]}`);
      }
      // A player row is never asked for cards under any name.
      expect(src, file).not.toMatch(
        /\b(p|player|players\[[^\]]*\])\??\.(cards|pack|picks|pool|hand)\b/,
      );
    }
    expect(reads).toEqual([]);
    // The seat list reads no card field at all.
    const seats = readFileSync(join(dir, "DraftSeats.svelte"), "utf8");
    expect(seats).not.toMatch(/\.(pack|picks|pool)\b|DraftCard\b|scryfall/);
  });
});

// ---- After the picks: the build and the rounds (#5440) ----

const FOREST = card("p9", "Forest", {
  colors: [],
  mana_cost: undefined,
  mana_value: 0,
  type_line: "Basic Land — Forest",
  basic: true,
});

const afterPicks = (over: Partial<DraftView> = {}): DraftView =>
  view({
    state: "done",
    seq: 80,
    pack: undefined,
    take: 0,
    deadline: undefined,
    now: undefined,
    picks: PACK,
    pool: [...PACK, FOREST],
    best_of: 1,
    ...over,
  });

describe("building a deck", () => {
  const building = (over: Partial<DraftView> = {}): DraftView =>
    afterPicks({
      phase: "building",
      build: {
        deadline: "2026-11-11T19:15:00Z",
        now: "2026-11-11T19:00:00Z",
        seconds: 900,
        deck_min: 40,
        submitted: false,
      },
      players: [
        { seat: 0, name: "Ian", host: true, connected: true, picked: 4 },
        { seat: 1, name: "Bot 1", bot: true, connected: true, picked: 4, built: true },
        { seat: 2, name: "Sam", connected: true, picked: 4 },
        { seat: 3, name: "Bot 3", bot: true, connected: true, picked: 4, built: true },
      ],
      ...over,
    });
  const decks = (): { id: string; payload: { main: string[]; basics: Record<string, number> } }[] =>
    socket()
      .sent.map((raw) => JSON.parse(raw))
      .filter((f) => f.kind === "draft_deck");
  const zone = (c: HTMLElement, id: "draft-deck" | "draft-side"): HTMLElement =>
    c.querySelector(`[data-testid="${id}"]`)!;

  // The button that moves the named card, in one of the two areas.
  const moveBtn = (c: HTMLElement, id: "draft-deck" | "draft-side", name: string): HTMLElement =>
    [...zone(c, id).querySelectorAll("button")].find((b) =>
      b.getAttribute("aria-label")!.includes(`: ${name}, `),
    )!;

  it("opens on the whole pool in main, with the build timer and the count", async () => {
    const c = await room(building());
    expect(text(c.querySelector("#draft-build-h"))).toBe(L.draftBuildDeck);
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 4`);
    expect(text(c.querySelector("#draft-side-h"))).toBe(`${L.draftSideboardZone} 0`);
    const timer = c.querySelector(`[aria-label="${L.draftBuildTimer}"]`)!;
    expect(timer.getAttribute("data-seconds")).toBe("900");
    expect(text(timer)).toContain("15:00");
    expect(c.querySelector(`[aria-label="${L.draftTimer}"]`)).toBeNull();
    expect(text(c.querySelector('[data-testid="draft-deck-count"]'))).toContain("4/40");
    // Below the minimum the one primary is disabled and the page says why.
    expect(button(c, L.draftSubmitDeck).disabled).toBe(true);
    expect(text(c.querySelector('[data-testid="draft-build-status"]'))).toBe(
      "Your deck has 4 cards. Add 36 more to reach 40.",
    );
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "The picks are done. Build your deck.",
    );
  });

  it("shows no countdown when the build is untimed, and says the rounds wait for everyone", async () => {
    const c = await room(
      building({
        build: {
          now: "2026-11-11T19:00:00Z",
          seconds: 0,
          untimed: true,
          deck_min: 40,
          submitted: false,
        },
      }),
    );
    expect(text(c.querySelector("#draft-build-h"))).toBe(L.draftBuildDeck);
    expect(c.querySelector(`[aria-label="${L.draftBuildTimer}"]`)).toBeNull();
    expect(c.querySelector('[role="timer"]')).toBeNull();
    const help = text(c.querySelector('[data-testid="draft-build"] .help'));
    expect(help).toContain("the rounds begin when everyone has submitted a deck");
    expect(help).not.toContain("When the timer ends");
    // The deck is built and submitted as ever.
    expect(button(c, L.draftSubmitDeck).disabled).toBe(true);
  });

  it("says a deck is built when the timer ends, for a timed build", async () => {
    const c = await room(building());
    const help = text(c.querySelector('[data-testid="draft-build"] .help'));
    expect(help).toContain(
      "When the timer ends, a deck is built for anyone who has not submitted one",
    );
    expect(help).not.toContain("There is no timer");
  });

  it("says a deck is short of lands, and still lets it be submitted (#8771)", async () => {
    const pool = Array.from({ length: 45 }, (_, i) => ({
      id: `b${i}`,
      name: `Bear ${i}`,
      colors: ["G"],
      mana_cost: "{1}{G}",
      mana_value: 2,
      type_line: "Creature",
    }));
    const c = await room(building({ pool }));
    const status = () => text(c.querySelector('[data-testid="draft-build-status"]'));
    expect(status()).toBe(
      "45 cards, but only 0 lands. Add basic lands before you submit, or submit it as it is.",
    );
    expect(button(c, L.draftSubmitDeck).disabled).toBe(false);
    click(button(c, L.draftUseSuggestion));
    expect(status()).toMatch(/Ready to submit\.$/);
  });

  it("moves a card with a click, adds basics with the steppers, and submits the deck", async () => {
    const c = await room(building());
    // Each card is a button named for what a click does and for the card.
    const out = moveBtn(c, "draft-deck", "Shoreline Looter");
    expect(out.getAttribute("aria-label")).toMatch(/^Move to sideboard: Shoreline Looter, costs /);
    expect(out.getAttribute("aria-label")).toContain("Creature — Rat Rogue");
    click(out);
    expect(moveBtn(c, "draft-side", "Shoreline Looter").getAttribute("aria-label")).toMatch(
      /^Move to main: Shoreline Looter/,
    );
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 3`);
    expect(text(c.querySelector("#draft-side-h"))).toBe(`${L.draftSideboardZone} 1`);
    expect(text(zone(c, "draft-side"))).toContain("Shoreline Looter");
    expect(text(zone(c, "draft-deck"))).not.toContain("Shoreline Looter");
    // Focus follows the card to the area it went to, and the move is said once.
    await settle();
    expect(document.activeElement).toBe(moveBtn(c, "draft-side", "Shoreline Looter"));
    expect(text(c.querySelector('[data-testid="draft-split-said"]'))).toBe(
      "Moved Shoreline Looter to sideboard.",
    );
    // And back again.
    click(moveBtn(c, "draft-side", "Shoreline Looter"));
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 4`);
    // Everything but the first card goes to the sideboard.
    for (const name of ["Bonecache Overseer", "Fountainport Bell", "Forest"]) {
      click(moveBtn(c, "draft-deck", name));
    }
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 1`);

    const forest = c.querySelector(`[aria-label="${L.draftBasicStepper("Forest")}"]`)!;
    expect(
      forest.querySelector<HTMLButtonElement>('[aria-label="one fewer Forest"]')!.disabled,
    ).toBe(true);
    const more = forest.querySelector<HTMLButtonElement>('[aria-label="one more Forest"]')!;
    for (let i = 0; i < 38; i++) click(more);
    expect(text(forest.querySelector("output"))).toBe("38");
    expect(button(c, L.draftSubmitDeck).disabled).toBe(true);
    click(more);
    expect(text(c.querySelector('[data-testid="draft-deck-count"]'))).toContain("40/40");
    expect(text(c.querySelector('[data-testid="draft-build-status"]'))).toBe(
      "40 cards. Ready to submit.",
    );

    click(button(c, L.draftSubmitDeck));
    const sentDecks = decks();
    expect(sentDecks).toHaveLength(1);
    expect(sentDecks[0].payload).toEqual({ main: ["c1"], basics: { Forest: 39 } });
    expect(button(c, "Submitting…").disabled).toBe(true);

    // The server took it: the page says so, and who it is waiting for.
    socket().frame(
      "draft",
      building({
        seq: 81,
        deck: { main: ["c1"], basics: { Forest: 39 } },
        build: {
          deadline: "2026-11-11T19:15:00Z",
          now: "2026-11-11T19:02:00Z",
          seconds: 900,
          deck_min: 40,
          submitted: true,
        },
      }),
    );
    expect(text(c.querySelector('[data-testid="draft-build-status"]'))).toBe(
      "Deck submitted. Waiting for Sam. You can still change your deck.",
    );
    expect(button(c, L.draftSubmitDeck).disabled).toBe(true);
    // A change after submitting offers the button again.
    click(more);
    expect(button(c, L.draftSubmitDeck).disabled).toBe(false);
    expect(text(c.querySelector('[data-testid="draft-build-status"]'))).toContain(
      "You changed your deck since you submitted it.",
    );
  });

  it("opens on the deck the server already holds, as on a reload", async () => {
    const c = await room(
      building({ deck: { main: ["c1", "c2"], basics: { Island: 9, Swamp: 8 } } }),
    );
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 2`);
    expect(text(c.querySelector('[data-testid="draft-deck-count"]'))).toContain("19/40");
    expect(text(c.querySelector(`[aria-label="${L.draftBasicStepper("Island")}"] output`))).toBe(
      "9",
    );
  });

  it("suggests a land count from the deck and sets the steppers to it", async () => {
    const c = await room(building());
    for (const name of ["Fountainport Bell", "Forest"]) click(moveBtn(c, "draft-deck", name));
    // Two cards that are not lands: a blue one and a black one. 38 lands
    // make 40, split evenly.
    expect(text(c.querySelector('[data-testid="draft-land-suggestion"]'))).toBe(
      "Suggested: 38 lands for 2 cards that are not lands: 19 Island, 19 Swamp.",
    );
    click(button(c, L.draftUseSuggestion));
    expect(text(c.querySelector('[data-testid="draft-deck-count"]'))).toContain("40/40");
    expect(button(c, L.draftSubmitDeck).disabled).toBe(false);
    expect(main(c).querySelector(`button[aria-label="${L.draftUseSuggestion}"]`)).toBeNull();
    // The curve is one image with the counts in its name.
    expect(
      c
        .querySelector('[role="img"][aria-label^="mana curve of your deck"]')!
        .getAttribute("aria-label"),
    ).toBe(`${L.draftCurve}: 0 at 0, 0 at 1, 1 at 2, 1 at 3, 0 at 4, 0 at 5, 0 at 6 or more`);
  });

  it("shows the server's sentence for a deck it refused", async () => {
    const c = await room(building({ deck: { main: ["c1"], basics: { Forest: 39 } } }));
    click(c.querySelector('[aria-label="one more Forest"]')!);
    click(button(c, L.draftSubmitDeck));
    const id = decks()[0].id;
    socket().frame(
      "error",
      { code: "draft_deck_refused", message: "Decks are not being built right now." },
      id,
    );
    expect(text(main(c).querySelector('[role="alert"]'))).toBe(
      "Decks are not being built right now.",
    );
    expect(button(c, L.draftSubmitDeck).disabled).toBe(false);
  });

  it("asks before leaving, because a bot plays on with the seat", async () => {
    const c = await room(building());
    click(button(c, L.draftLeave));
    expect(text(main(c))).toContain("A bot takes your seat and plays on with your deck");
    expect(sent("POST", `/draft/${ID}/leave`)).toHaveLength(0);
  });
});

describe("the rounds", () => {
  const TABLE = "0c0ffee0-0000-4000-8000-000000000000";
  const rounds = (over: Partial<DraftView> = {}): DraftView =>
    afterPicks({
      phase: "rounds",
      deck: { main: ["c1"], basics: { Forest: 39 } },
      players: [
        { seat: 0, name: "Ian", host: true, connected: true, picked: 4, built: true },
        { seat: 1, name: "Bot 1", bot: true, connected: true, picked: 4, built: true },
        { seat: 2, name: "Sam", connected: true, picked: 4, built: true },
        { seat: 3, name: "Bot 3", bot: true, connected: true, picked: 4, built: true },
      ],
      play: {
        round: 1,
        rounds: 3,
        matches: [
          [
            { a: 2, b: 0, done: false, wins_a: 0, wins_b: 0 },
            { a: 1, b: 3, done: true, winner: 3, wins_a: 0, wins_b: 1, coin: true },
          ],
        ],
        standings: [
          { seat: 0, wins: 0, losses: 0, draws: 0 },
          { seat: 1, wins: 0, losses: 1, draws: 0 },
          { seat: 2, wins: 0, losses: 0, draws: 0 },
          { seat: 3, wins: 1, losses: 0, draws: 0 },
        ],
        yours: { a: 2, b: 0, done: false, wins_a: 0, wins_b: 0 },
        table: TABLE,
      },
      ...over,
    });

  it("offers no table and calls no match in play once the draft has ended (#9237)", async () => {
    const opening = rounds();
    const c = await room({ ...opening, play: { ...opening.play!, table: undefined } });
    socket().frame("draft", { ...rounds(), seq: 81 });
    flushSync();
    const said = c.querySelector('[data-testid="draft-announce"]');
    expect(text(said)).toBe("Your table is ready.");
    socket().drop(1000, "draft replaced");
    flushSync();
    expect(text(said)).toBe("");
    expect(c.querySelector('[data-testid="draft-ended"]')).not.toBeNull();
    expect(c.querySelector('[data-testid="draft-your-match"]')).toBeNull();
    expect(text(main(c))).toContain("Sam against Ian: no result here");
    expect(text(main(c))).not.toContain(": playing");
    cleanup();
    const b = await room(
      afterPicks({
        phase: "building",
        build: {
          deadline: "2026-11-11T19:15:00Z",
          now: "2026-11-11T19:00:00Z",
          seconds: 900,
          deck_min: 40,
          submitted: false,
        },
      }),
    );
    expect(text(main(b))).toContain("When the timer ends");
    socket().drop(1000, "draft replaced");
    flushSync();
    expect(text(main(b))).not.toContain("When the timer ends");
  });

  it("names the opponent, every match and the win-loss table", async () => {
    const c = await room(rounds());
    const panel = c.querySelector('[data-testid="draft-rounds"]')!;
    expect(text(panel.querySelector("h2"))).toBe(L.draftRound(1, 3));
    expect(text(panel)).toContain("Best of one");
    expect(text(c.querySelector('[data-testid="draft-your-match"]'))).toBe(
      "You play Sam. Your table is ready.",
    );
    expect(button(c, L.draftPlayMatch).disabled).toBe(false);
    const lines = [...c.querySelectorAll('[data-round="1"] li')].map(text);
    expect(lines).toEqual([
      "Sam against Ian: playing",
      "Bot 3 beat Bot 1 1–0, decided by a coin toss",
    ]);
    const table = [...c.querySelectorAll('[data-testid="draft-records"] tbody tr')].map((tr) =>
      [...tr.children].map(text).join(" | "),
    );
    expect(table).toEqual([
      "Bot 3 bot | 1 | 0 | 0",
      "Ian you | 0 | 0 | 0",
      "Sam | 0 | 0 | 0",
      "Bot 1 bot | 0 | 1 | 0",
    ]);
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(
      "Round 1 of 3. You play Sam. Your table is ready.",
    );
    // The pool is still there to read.
    expect(text(c.querySelector("#draft-pool-h"))).toBe(`${L.draftYourPool} 4`);
  });

  it("says when the deck was built for the viewer, and only then (#8793)", async () => {
    const note = (c: HTMLElement) => c.querySelector('[data-testid="draft-deck-auto"]');
    expect(note(await room(rounds()))).toBeNull();
    expect(text(note(await room(rounds({ deck_auto: true }))))).toBe(
      "You had not submitted a deck, so one was built for you from your picks.",
    );
  });

  it("waits for the table, and says so, before it can be played", async () => {
    const v = rounds();
    const c = await room({ ...v, play: { ...v.play!, table: undefined } });
    expect(text(c.querySelector('[data-testid="draft-your-match"]'))).toBe(
      "You play Sam. Your table is being set.",
    );
    expect(button(c, L.draftPlayMatch).disabled).toBe(true);
  });

  it("takes the seat at the match's table and goes there, remembering the way back", async () => {
    const c = await room(rounds());
    serve({
      [`POST /draft/${ID}/match`]: {
        body: {
          token: "table-seat",
          expires_at: "2099-01-01T00:00:00Z",
          principal: { role: "player", game_id: TABLE, player_id: "pl-1", name: "Ian" },
          player_id: "pl-1",
          game: { id: TABLE },
        },
      },
    });
    click(button(c, L.draftPlayMatch));
    await settle();
    const asked = sent("POST", `/draft/${ID}/match`);
    expect(asked).toHaveLength(1);
    expect(asked[0].headers.Authorization).toBe("Bearer seat-token");
    expect(location.hash).toBe(`#/games/${TABLE}`);
    expect(draftOfMatch(TABLE)).toBe(ID);
    expect(currentSession()?.token).toBe("table-seat");
    // The draft seat is still this browser's: the draft page is the way back.
    expect(storedDraftSeat(ID)?.token).toBe("seat-token");
    setSession(null);
  });

  it("says why when the seat cannot be taken", async () => {
    const c = await room(rounds());
    serve({
      [`POST /draft/${ID}/match`]: {
        status: 409,
        body: { error: "you have no match to play right now" },
      },
    });
    click(button(c, L.draftPlayMatch));
    await settle();
    expect(text(main(c).querySelector('[role="alert"]'))).toBe(
      "you have no match to play right now",
    );
    expect(location.hash).toBe("");
  });

  it("tells a seat that sits the round out, and one whose match is over", async () => {
    const v = rounds();
    const bye = await room({
      ...v,
      play: {
        ...v.play!,
        yours: { a: 0, bye: true, done: true, wins_a: 0, wins_b: 0 },
        table: undefined,
      },
    });
    expect(text(bye.querySelector('[data-testid="draft-your-match"]'))).toContain(
      "You sit this round out",
    );
    expect(main(bye).querySelector("button.primary")).toBeNull();
    cleanup();
    FakeSocket.opened = [];
    const won = await room({
      ...v,
      play: {
        ...v.play!,
        yours: { a: 2, b: 0, done: true, winner: 0, wins_a: 0, wins_b: 1 },
        table: undefined,
      },
    });
    expect(text(won.querySelector('[data-testid="draft-your-match"]'))).toBe(
      "You beat Sam. The next round starts when the other matches finish.",
    );
  });
});

describe("a finished draft", () => {
  const done = (): DraftView =>
    afterPicks({
      phase: "finished",
      deck: { main: ["c1"], basics: { Forest: 39 } },
      play: {
        round: 3,
        rounds: 3,
        matches: [[{ a: 0, b: 1, done: true, winner: 0, wins_a: 1, wins_b: 0 }]],
        standings: [
          { seat: 0, wins: 2, losses: 1, draws: 0 },
          { seat: 1, wins: 1, losses: 2, draws: 0 },
          { seat: 2, wins: 2, losses: 1, draws: 0 },
          { seat: 3, wins: 1, losses: 2, draws: 0 },
        ],
      },
    });

  it("shows the record, the pool and the way to another draft, and says it is not kept for a guest", async () => {
    const c = await room(done());
    const panel = c.querySelector('[data-testid="draft-rounds"]')!;
    expect(text(panel.querySelector("h2"))).toBe(L.draftFinished);
    expect(text(panel)).toContain("You finished 2–1 with 4 cards from Bloomburrow.");
    expect(text(panel)).toContain("This draft is not kept");
    const links = [...main(c).querySelectorAll("a")].map(text);
    expect(links.some((l) => l.includes(L.draftNewDraft))).toBe(true);
    expect(links.some((l) => l.includes(L.myDrafts))).toBe(false);
    expect(main(c).querySelector("button.primary")).toBeNull();

    expect(text(c.querySelector("#draft-pool-h"))).toBe(`${L.draftYourPool} 4`);
    const groups = [...c.querySelectorAll('[data-testid="draft-pool"] section')];
    expect(groups.map((g) => g.getAttribute("data-group"))).toEqual([
      "U",
      "B",
      "colorless",
      "land",
    ]);
    const imgs = [...c.querySelectorAll<HTMLImageElement>('[data-testid="draft-pool"] img')];
    expect(imgs[0].alt).toBe("Shoreline Looter");
    expect(imgs[0].getAttribute("src")).toBe("/draft/image/sf-c1?size=normal");
    expect(c.querySelector(`[aria-label="${L.draftTimer}"]`)).toBeNull();
    expect(text(c.querySelector('[data-testid="draft-announce"]'))).toBe(`${L.draftFinished}.`);
  });

  it("keeps the pool on screen when the finished draft closes", async () => {
    const c = await room(done());
    socket().drop(1000, "draft closed");
    expect(text(c.querySelector("h1"))).toBe("Friday draft");
    expect(text(main(c))).toContain("This draft has closed, or your seat in it has ended.");
    expect(text(main(c))).toContain("What is on this page stays until you leave it.");
    expect(text(c.querySelector('[data-testid="draft-pool"]'))).toContain("Shoreline Looter");
  });
});

// ---- Losing the draft, or the connection ----

describe("a draft that is gone, and a lost connection", () => {
  it("says the draft is gone when the server closes it, and does not redial", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"] });
    serve({});
    rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
    const { container: c } = render(Draft as never, { id: ID } as never);
    flushSync();
    socket().frame("draft", view());
    socket().drop(1000, "draft closed");
    expect(text(c.querySelector("h1"))).toBe(L.draftGone);
    expect(text(main(c))).toContain("This draft has closed, or your seat in it has ended.");
    expect(c.querySelector(`[aria-label="${L.draftPack}"]`)).toBeNull();
    expect(storedDraftSeat(ID)).toBeNull();
    vi.advanceTimersByTime(120_000);
    expect(FakeSocket.opened).toHaveLength(1);
  });

  // #9237: one text served every ending, and was false for most of them.
  const ENDINGS: [reason: string, title: string, says: string][] = [
    [
      "draft replaced",
      L.draftGone,
      "The person who created this draft has created another one, and that ended this one for everyone in it.",
    ],
    [
      "draft left",
      L.draftLeftTitle,
      "You left this draft in another tab or on another device, so it has ended on this page too.",
    ],
    [
      "session revoked",
      L.draftSignedOutTitle,
      "You were signed out, so this page lost your seat in the draft. The draft itself was not closed: while it runs, its invite link takes you back to your seat once you sign in to the same account again.",
    ],
    [
      "draft idle",
      L.draftGone,
      "This draft was closed because nobody had done anything in it for a while.",
    ],
  ];
  it.each(ENDINGS)("says why the draft ended: %s", async (reason, title, says) => {
    let c = await room();
    socket().drop(1000, reason);
    expect(text(c.querySelector("h1"))).toBe(title);
    expect(text(c.querySelector('[data-testid="draft-ended"] [role="status"]'))).toBe(says);
    // Nothing of the pick is left running on the page.
    expect(c.querySelector('[role="timer"], [data-testid="draft-stats-button"]')).toBeNull();
    expect(storedDraftSeat(ID)).toBeNull();

    // While a deck is built the page keeps it, says why, and takes no deck.
    cleanup();
    c = await room(
      afterPicks({
        phase: "building",
        build: {
          deadline: "2026-11-11T19:15:00Z",
          now: "2026-11-11T19:00:00Z",
          seconds: 900,
          deck_min: 40,
          submitted: false,
        },
      }),
    );
    socket().drop(1000, reason);
    expect(text(c.querySelector("h1"))).toBe("Friday draft");
    expect(text(c.querySelector('[data-testid="draft-ended"]'))).toBe(says);
    expect(text(main(c))).not.toContain("Reconnecting");
    expect(c.querySelector('[role="timer"]')).toBeNull();
    expect(button(c, L.draftSubmitDeck).disabled).toBe(true);
  });

  it("does not call leaving from this page an ending in another tab", async () => {
    const c = await room();
    let answer: (r: Response) => void = () => {};
    globalThis.fetch = vi.fn(() => new Promise<Response>((r) => (answer = r))) as never;
    click(button(c, L.draftLeave));
    click(button(c, L.draftLeaveConfirm));
    // The socket closes before the answer lands.
    socket().drop(1000, "draft left");
    expect(c.querySelector('[data-testid="draft-ended"]')).toBeNull();
    expect(c.querySelector('[data-testid="draft-reconnecting"]')).toBeNull();
    answer(new Response(null, { status: 204 }));
    await settle();
    expect(location.hash).toBe("#/draft");
  });

  it("forgets the seat and says so plainly when the server no longer knows it", async () => {
    serve({ [`GET /draft/${ID}`]: { status: 404, body: { error: "not found" } } });
    rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
    const { container: c } = render(Draft as never, { id: ID } as never);
    await settle();
    // The upgrade is refused; a browser sees only 1006.
    socket().drop(1006);
    await settle();
    const asked = sent("GET", `/draft/${ID}`);
    expect(asked).toHaveLength(1);
    expect(asked[0].headers.Authorization).toBe("Bearer seat-token");
    expect(storedDraftSeat(ID)).toBeNull();
    expect(text(c.querySelector("h1"))).toBe(L.draftGone);
    expect(text(main(c))).toContain("This browser holds no seat in that draft");
  });

  // #9238: a draft lives in the server's memory, so a restart ends it. The
  // page promised the picks were kept, then forgot it had been in a draft.
  describe("after a server restart", () => {
    const lost: Answer = {
      status: 404,
      body: { error: "the server restarted", code: "draft_lost_in_restart" },
    };
    /** In a draft, the server goes away, and is back without it. */
    async function restart(v: DraftView | null, props: object = {}): Promise<HTMLElement> {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"] });
      serve({ [`GET /draft/${ID}`]: lost });
      rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
      const { container: c } = render(Draft as never, { id: ID, ...props } as never);
      flushSync();
      if (v) socket().frame("draft", v);
      socket().drop(1001, "server shutting down");
      if (v) {
        const note = text(c.querySelector('[data-testid="draft-reconnecting"]'));
        expect(note).toContain("a server restart ends it");
        expect(note).not.toContain("are kept");
      }
      for (let i = 0; i < 6 && !c.querySelector('[data-testid="draft-ended"]'); i++) {
        await vi.advanceTimersByTimeAsync(5_000);
        if (socket().readyState === 1) socket().drop(1006);
        await vi.advanceTimersByTimeAsync(0);
        flushSync();
      }
      return c;
    }
    const says = (what: string): string =>
      `The server has restarted since you were last in ${what}, and a draft can’t be kept through a restart.`;

    it("says so in place of the pick, also on a link that carries an invite", async () => {
      for (const props of [{}, { invite: "AbC" }]) {
        const c = await restart(view(), props);
        expect(text(c.querySelector("h1"))).toBe(L.draftGone);
        expect(text(c.querySelector('[data-testid="draft-ended"] [role="status"]'))).toBe(
          says("“Friday draft”"),
        );
        expect(c.querySelector(`[aria-label="${L.draftPack}"]`)).toBeNull();
        expect(storedDraftSeat(ID)).toBeNull();
        cleanup();
      }
    });

    it("says so to a page opened after it, which never saw the draft", async () => {
      const c = await restart(null);
      expect(text(c.querySelector('[data-testid="draft-ended"] [role="status"]'))).toBe(
        says("this draft"),
      );
    });

    it("leaves the finished pool on the page, as the page says it does", async () => {
      const c = await restart(afterPicks({ phase: "finished" }));
      expect(text(c.querySelector("h1"))).toBe("Friday draft");
      expect(text(c.querySelector('[data-testid="draft-ended"]'))).toBe(says("“Friday draft”"));
      expect(text(c.querySelector('[data-testid="draft-pool"]'))).toContain("Shoreline Looter");
    });
  });

  it("offers the invite page again when a dead seat's link still carries its invite", async () => {
    serve({ [`GET /draft/${ID}`]: { status: 401, body: { error: "unauthorized" } } });
    rememberDraftSeat(ID, { token: "dead", expires_at: "2099-01-01T00:00:00Z" });
    const { container: c } = render(Draft as never, { id: ID, invite: "AbC" } as never);
    await settle();
    socket().drop(1006);
    await settle();
    expect(storedDraftSeat(ID)).toBeNull();
    // The join page asked with the invite this time.
    expect(sent("GET", `/draft/${ID}`).map((x) => x.url)).toContain(`/draft/${ID}?invite=AbC`);
    expect(c.querySelector(`[aria-label="${L.draftPack}"]`)).toBeNull();
  });

  it("says it is reconnecting, keeps the picks, and blocks the pick until it is back", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"] });
    serve({});
    rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
    const { container: c } = render(Draft as never, { id: ID } as never);
    flushSync();
    socket().frame("draft", view());
    click(cardButtons(c)[0]);
    socket().drop(1006);

    const note = c.querySelector('[data-testid="draft-reconnecting"]')!;
    expect(note.getAttribute("role")).toBe("status");
    expect(text(note)).toContain("Connection lost. Reconnecting…");
    expect(text(note)).toContain("a card is picked for you after 10 seconds");
    expect(text(c.querySelector('[data-testid="draft-pool"]'))).toContain("Thundertrap Trainer");
    expect(button(c, "Pick 1 card").disabled).toBe(true);

    vi.advanceTimersByTime(1000);
    expect(FakeSocket.opened).toHaveLength(2);
    socket().frame("draft", view({ seq: 13 }));
    expect(c.querySelector('[data-testid="draft-reconnecting"]')).toBeNull();
    // The choice made before the drop is still there.
    expect(cardButtons(c)[0].getAttribute("aria-pressed")).toBe("true");
    expect(button(c, "Pick 1 card").disabled).toBe(false);
  });

  it("shows the server's sentence when the socket is refused at the connection cap", async () => {
    const c = await room(null);
    socket().frame("error", {
      code: "server_full",
      message: "The server is full right now. Please try again in a few minutes.",
    });
    expect(text(main(c))).toContain(
      "The server is full right now. Please try again in a few minutes.",
    );
  });
});

// #5703 (ADR 0222 §7): the rating beside each card, its credit and switch,
// and the set's colour pairs beside the pack.
describe("card ratings and colour pairs in the room", () => {
  const LANDS = {
    source: "17lands",
    value: 58.3,
    tier: "B+",
    games: 900,
    set: "blb",
    format: "PremierDraft",
    fetched: "2026-11-11",
  };
  const rated = (): DraftView =>
    view({
      pack: [
        card("c1", "Shoreline Looter", { rating: LANDS }),
        card("c2", "Bonecache Overseer", { rating: { source: "c2", value: 3.4 } }),
        card("c3", "Fountainport Bell"),
      ],
    });
  const pairs = {
    set: "blb",
    name: "Bloomburrow",
    pairs: [{ colors: "WU", label: "Birds and flyers", signposts: [] }],
  };
  const open = async (v: DraftView): Promise<HTMLElement> => {
    serve({ "GET /draft/sets/blb/archetypes": { body: pairs } });
    rememberDraftSeat(ID, { token: "seat-token", expires_at: "2099-01-01T00:00:00Z" });
    const { container } = render(Draft as never, { id: ID } as never);
    await settle();
    socket().frame("draft", v);
    await settle();
    return container;
  };

  afterEach(() => {
    ratingsPref.set(true);
    clearArchetypeCache();
  });

  it("puts a badge on each rated card, names the source in the card's name, and credits 17Lands", async () => {
    const c = await open(rated());
    // The pack is shown in its own order (#5701), so cards are found by name.
    const buttons = cardButtons(c);
    const byName = (name: string): HTMLElement =>
      buttons.find((b) => b.getAttribute("aria-label")?.startsWith(name))!;
    const looter = byName("Shoreline Looter");
    const overseer = byName("Bonecache Overseer");
    const bell = byName("Fountainport Bell");
    const badge = (b: HTMLElement): Element | null =>
      b.querySelector('[data-testid="rating-badge"]');
    expect(badge(looter)?.getAttribute("data-source")).toBe("17lands");
    expect(badge(overseer)?.getAttribute("data-source")).toBe("c2");
    expect(badge(bell)).toBeNull();
    expect(text(badge(looter))).toBe("B+ 58.3%");
    expect(text(badge(overseer))).toBe("3.4 C2");
    expect(looter.getAttribute("aria-label")).toContain("17Lands win rate 58.3 percent, grade B+");
    expect(overseer.getAttribute("aria-label")).toContain("C2 rating 3.4");
    expect(bell.getAttribute("aria-label")).not.toContain("rating");
    const credit = [...c.querySelectorAll<HTMLAnchorElement>("a")].find(
      (a) => text(a) === L.draftRatingsCredit,
    )!;
    expect(credit.getAttribute("href")).toBe("https://www.17lands.com/");
  });

  it("hides the badges and the credit when the viewer switches ratings off", async () => {
    const c = await open(rated());
    const box = [...c.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')].find((i) =>
      text(i.closest("label")).includes(L.draftRatingsShow),
    )!;
    box.checked = false;
    box.dispatchEvent(new Event("change", { bubbles: true }));
    flushSync();
    expect(c.querySelectorAll('[data-testid="rating-badge"]')).toHaveLength(0);
    expect(cardButtons(c)[0].getAttribute("aria-label")).not.toContain("17Lands");
    expect([...c.querySelectorAll("a")].some((a) => text(a) === L.draftRatingsCredit)).toBe(false);
  });

  it("shows no ratings bar for a pack of cards with none", async () => {
    const c = await open(view());
    expect(c.querySelector('[data-testid="ratings-bar"]')).toBeNull();
  });

  it("shows the set's colour pairs beside the pick, and not in a cube", async () => {
    const c = await open(rated());
    const panel = c.querySelector('[data-testid="draft-pairs"]')!;
    expect(text(panel)).toContain(L.draftArchetypesTitle);
    expect(text(panel)).toContain("Birds and flyers");
    expect(calls.some((x) => x.url === "/draft/sets/blb/archetypes")).toBe(true);
    cleanup();

    const cube = await open(view({ cube: true, set: "", set_name: "My cube", booster: "cube" }));
    expect(cube.querySelector('[data-testid="draft-pairs"]')).toBeNull();
  });

  it("shows no colour pairs in the lobby", async () => {
    const c = await open(view({ state: "lobby", pack: undefined }));
    expect(c.querySelector('[data-testid="draft-pairs"]')).toBeNull();
  });

  it("puts a badge on each pick in Main and in the Sideboard, inside the move button", async () => {
    const picks = [
      card("p1", "Thundertrap Trainer", { colors: ["U"], mana_value: 2, rating: LANDS }),
      card("p2", "Mindwhisker", { colors: ["U"], rating: { source: "c2", value: 2.1 } }),
    ];
    localStorage.setItem(
      `cmdctrl.draftSplit.${ID}`,
      JSON.stringify({ side: ["p2"], at: Date.now() }),
    );
    const c = await open(view({ picks }));
    const inArea = (area: string, id: string): HTMLElement =>
      c.querySelector(`[data-testid="${area}"] [data-move-id="${id}"]`)!;
    const main = inArea("draft-picks-main", "p1");
    const side = inArea("draft-picks-side", "p2");
    // The badge is inside the row's button, so a click on it moves the card,
    // and the colour edge is a separate element before it.
    expect(text(main.querySelector('[data-testid="rating-badge"]'))).toBe("B+ 58.3%");
    expect(text(side.querySelector('[data-testid="rating-badge"]'))).toBe("2.1 C2");
    expect(main.getAttribute("aria-label")).toContain("17Lands win rate 58.3 percent");
    click(main);
    expect(c.querySelector('[data-testid="draft-picks-side"] [data-move-id="p1"]')).not.toBeNull();
    // One credit and one switch for the whole screen.
    expect(c.querySelectorAll('[data-testid="ratings-bar"]').length).toBe(1);
  });

  it("puts a badge on each card of the build screen, inside its move button", async () => {
    const picks = [
      card("p1", "Thundertrap Trainer", { colors: ["U"], mana_value: 2, rating: LANDS }),
      card("p2", "Mindwhisker", { colors: ["U"], rating: { source: "c2", value: 2.1 } }),
    ];
    const c = await open(
      view({
        state: "done",
        phase: "building",
        pack: undefined,
        take: 0,
        deadline: undefined,
        now: undefined,
        picks,
        pool: picks,
        build: {
          deadline: "2026-11-11T19:15:00Z",
          now: "2026-11-11T19:00:00Z",
          seconds: 900,
          deck_min: 40,
          submitted: false,
        },
      }),
    );
    const badges = [
      ...c.querySelectorAll('[data-testid="draft-deck"] button [data-testid="rating-badge"]'),
    ];
    expect(badges.map((b) => b.getAttribute("data-source")).sort()).toEqual(["17lands", "c2"]);
    expect(c.querySelectorAll('[data-testid="ratings-bar"]').length).toBe(1);
    // The pairs are still there, after the stage, for the wide layout to put on the left.
    const stage = c.querySelector(".stage")!;
    const pairs = c.querySelector('[data-testid="draft-pairs"]')!;
    expect(stage.compareDocumentPosition(pairs) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(stage.contains(pairs)).toBe(false);
  });

  it("keeps the colour-pair panel closed once the viewer closed it", async () => {
    try {
      localStorage.removeItem("c2.draft.archetypes");
    } catch {
      // no storage: the panel stays open, which the first assertion allows
    }
    const c = await open(rated());
    const panel = (el: HTMLElement): HTMLElement =>
      el.querySelector<HTMLElement>('[data-testid="archetypes-panel"]')!;
    expect(panel(c).getAttribute("data-open")).toBe("true");
    click(c.querySelector<HTMLButtonElement>(`[aria-label="${L.draftArchetypesHide}"]`)!);
    expect(localStorage.getItem("c2.draft.archetypes")).toBe("closed");
    // The room's column follows: the pack takes the width (#5848 §4).
    expect(c.querySelector(".roomgrid")!.classList).toContain("pairs-closed");
    cleanup();

    const again = await open(rated());
    expect(panel(again).getAttribute("data-open")).toBe("false");
    expect(again.querySelector(".roomgrid")!.classList).toContain("pairs-closed");
    localStorage.removeItem("c2.draft.archetypes");
  });
});

// ---- Order, picks beside the pack, stats, colour edges (#5699, #5701, #5702, #5704) ----

describe("the pack's order", () => {
  it("shows mythic, rare, uncommon, common, then basic land, by colour and name inside a rarity", async () => {
    const pack = [
      card("a1", "Forest", {
        colors: [],
        mana_cost: undefined,
        type_line: "Basic Land — Forest",
        basic: true,
      }),
      card("a2", "Zesty Common", { colors: ["W"] }),
      card("a3", "Green Rare", { colors: ["G"], rarity: "rare" }),
      card("a4", "Blue Rare", { colors: ["U"], rarity: "rare" }),
      card("a5", "Mythic Gold", { colors: ["W", "B"], rarity: "mythic" }),
      card("a6", "Plain Uncommon", { colors: ["R"], rarity: "uncommon" }),
    ];
    const c = await room(view({ pack }));
    expect(cardButtons(c).map((b) => b.getAttribute("aria-label")!.split(",")[0])).toEqual([
      "Mythic Gold",
      "Blue Rare",
      "Green Rare",
      "Plain Uncommon",
      "Zesty Common",
      "Forest",
    ]);
  });

  it("keeps the order as cards leave the pack", async () => {
    const pack = [
      card("a1", "Alpha", { rarity: "rare", colors: ["W"] }),
      card("a2", "Beta", { rarity: "common", colors: ["U"] }),
      card("a3", "Gamma", { rarity: "mythic", colors: ["B"] }),
    ];
    const c = await room(view({ pack }));
    const names = (): string[] =>
      cardButtons(c).map((b) => b.getAttribute("aria-label")!.split(",")[0]);
    expect(names()).toEqual(["Gamma", "Alpha", "Beta"]);
    socket().frame("draft", view({ seq: 13, pack: pack.filter((p) => p.id !== "a1") }));
    expect(names()).toEqual(["Gamma", "Beta"]);
  });
});

describe("the colour edge", () => {
  it("is on each card of the pack and each pick, from its colour identity", async () => {
    const pack = [
      card("a1", "Mono", { colors: ["R"] }),
      card("a2", "Gold", { colors: ["U", "R"] }),
      card("a3", "Rock", { colors: [], type_line: "Artifact" }),
    ];
    const picks = [
      card("p1", "Forest", {
        colors: [],
        color_identity: ["G"],
        mana_cost: undefined,
        type_line: "Basic Land — Forest",
        basic: true,
      }),
    ];
    const c = await room(view({ pack, picks }));
    const identity = (id: string): string | null =>
      c
        .querySelector(`[aria-label="${L.draftPack}"] [data-card="${id}"]`)!
        .getAttribute("data-identity");
    expect(identity("a1")).toBe("R");
    expect(identity("a2")).toBe("UR");
    expect(identity("a3")).toBe("");
    // A land in the picks takes its colour identity.
    const row = c.querySelector('[data-testid="draft-picks-main"] [data-move-id="p1"]')!;
    expect(row.getAttribute("data-identity")).toBe("G");
    expect(row.querySelector(".edge")!.getAttribute("aria-hidden")).toBe("true");
  });
});

describe("the picks beside the pack", () => {
  const picks = [
    card("p1", "Thundertrap Trainer", { colors: ["U"], mana_value: 2 }),
    card("p2", "Mindwhisker", {
      colors: ["U"],
      mana_value: 3,
      mana_cost: "{2}{U}",
      type_line: "Instant",
    }),
    card("p3", "Wall of Bark", {
      colors: ["G"],
      mana_value: 1,
      mana_cost: "{G}",
      type_line: "Artifact Creature — Wall",
    }),
  ];
  type Area = "draft-picks-main" | "draft-picks-side";
  const area = (c: HTMLElement, id: Area): HTMLElement => c.querySelector(`[data-testid="${id}"]`)!;
  const moveBtn = (c: HTMLElement, id: Area, name: string): HTMLElement =>
    [...area(c, id).querySelectorAll("button")].find((b) =>
      b.getAttribute("aria-label")!.includes(`: ${name}, `),
    )!;

  it("puts the picks in the area beside the pack, with every pick in Main", async () => {
    const c = await room(view({ picks }));
    const beside = c.querySelector("aside")!;
    expect(beside.getAttribute("aria-labelledby")).toBe("draft-picks-h");
    expect(text(c.querySelector("#draft-picks-h"))).toBe(`${L.draftYourPicks} 3`);
    expect(text(c.querySelector("#draft-picks-main-h"))).toBe(`${L.draftDeckZone} 3`);
    expect(text(c.querySelector("#draft-picks-side-h"))).toBe(`${L.draftSideboardZone} 0`);
    // The pack comes before the picks in the page, so a narrow screen has them below.
    const pack = c.querySelector(`[aria-label="${L.draftPack}"]`)!;
    expect(pack.compareDocumentPosition(beside) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("moves a pick to the sideboard and back with a click, and keeps the split for a reload", async () => {
    const c = await room(view({ picks }));
    click(moveBtn(c, "draft-picks-main", "Mindwhisker"));
    expect(text(c.querySelector("#draft-picks-main-h"))).toBe(`${L.draftDeckZone} 2`);
    expect(text(c.querySelector("#draft-picks-side-h"))).toBe(`${L.draftSideboardZone} 1`);
    expect(text(area(c, "draft-picks-side"))).toContain("Mindwhisker");
    expect(JSON.parse(localStorage.getItem(`cmdctrl.draftSplit.${ID}`)!).side).toEqual(["p2"]);

    // A reload: a new page for the same seat finds the split where it was.
    cleanup();
    const again = await room(view({ picks, seq: 14 }));
    expect(text(again.querySelector("#draft-picks-side-h"))).toBe(`${L.draftSideboardZone} 1`);
    expect(text(area(again, "draft-picks-side"))).toContain("Mindwhisker");

    // A card picked since lands in Main.
    socket().frame(
      "draft",
      view({ seq: 15, picks: [...picks, card("p4", "New Pick", { colors: ["B"] })] }),
    );
    expect(text(area(again, "draft-picks-main"))).toContain("New Pick");
    expect(text(area(again, "draft-picks-side"))).not.toContain("New Pick");

    click(moveBtn(again, "draft-picks-side", "Mindwhisker"));
    expect(localStorage.getItem(`cmdctrl.draftSplit.${ID}`)).toBeNull();
  });

  it("moves a pick by dragging it onto the other area with the pointer", async () => {
    const c = await room(view({ picks }));
    const pointer = (target: Element | Window, type: string, x: number, y: number): void => {
      const ev = new MouseEvent(type, { bubbles: true, cancelable: true, clientX: x, clientY: y });
      Object.defineProperty(ev, "pointerId", { value: 1 });
      Object.defineProperty(ev, "pointerType", { value: "mouse" });
      target.dispatchEvent(ev);
      flushSync();
    };
    const row = moveBtn(c, "draft-picks-main", "Thundertrap Trainer");
    expect(row.getAttribute("draggable")).toBeNull();
    document.elementFromPoint = () => area(c, "draft-picks-side");
    try {
      pointer(row, "pointerdown", 10, 10);
      pointer(window, "pointermove", 200, 300);
      pointer(window, "pointerup", 200, 300);
    } finally {
      delete (document as { elementFromPoint?: unknown }).elementFromPoint;
    }
    await afterDrag();
    expect(text(area(c, "draft-picks-side"))).toContain("Thundertrap Trainer");
    expect(text(c.querySelector("#draft-picks-main-h"))).toBe(`${L.draftDeckZone} 2`);
  });

  it("drops the split of a draft whose seat is gone", async () => {
    localStorage.setItem(
      "cmdctrl.draftSplit.over",
      JSON.stringify({ side: ["x"], at: Date.now() }),
    );
    await room(view({ picks }));
    expect(localStorage.getItem("cmdctrl.draftSplit.over")).toBeNull();
  });

  it("shows the colours and the curve of Main under the picks, and follows a move", async () => {
    const c = await room(view({ picks }));
    const pips = (colour: string): string =>
      text(c.querySelector(`[data-testid="draft-stats"] [data-pips="${colour}"]`));
    const strip = c.querySelector('[data-testid="draft-stats"]')!;
    expect(strip.getAttribute("aria-label")).toBe(L.draftStatsStripName);
    expect(pips("U")).toBe("2");
    expect(pips("G")).toBe("1");
    expect(strip.querySelector('[role="img"]')!.getAttribute("aria-label")).toBe(
      `${L.draftCurve}: 0 at 0, 1 at 1, 1 at 2, 1 at 3, 0 at 4, 0 at 5, 0 at 6 or more`,
    );

    // Setting Wall of Bark aside takes it out of Main's colours and curve.
    click(moveBtn(c, "draft-picks-main", "Wall of Bark"));
    await settle();
    expect(c.querySelector('[data-testid="draft-stats"] [data-pips="G"]')).toBeNull();
    expect(pips("U")).toBe("2");
    expect(
      c.querySelector('[data-testid="draft-stats"] [role="img"]')!.getAttribute("aria-label"),
    ).toBe(`${L.draftCurve}: 0 at 0, 0 at 1, 1 at 2, 1 at 3, 0 at 4, 0 at 5, 0 at 6 or more`);
  });
});

describe("the build screen starts from the split", () => {
  const picksBefore = [
    card("p1", "Thundertrap Trainer", { colors: ["U"], mana_value: 2 }),
    card("p2", "Mindwhisker", { colors: ["U"], mana_value: 3, mana_cost: "{2}{U}" }),
  ];
  const buildView = (over: Partial<DraftView> = {}): DraftView =>
    view({
      state: "done",
      phase: "building",
      seq: 80,
      pack: undefined,
      take: 0,
      deadline: undefined,
      now: undefined,
      picks: picksBefore,
      pool: picksBefore,
      build: {
        deadline: "2026-11-11T19:15:00Z",
        now: "2026-11-11T19:00:00Z",
        seconds: 900,
        deck_min: 40,
        submitted: false,
      },
      ...over,
    });
  // Main's blue mana symbols, from the strip across the top.
  const stat = (c: HTMLElement): string =>
    text(c.querySelector('[data-testid="draft-stats"] [data-pips="U"]'));

  it("opens with the sideboard the picks screen left, and shows the stats", async () => {
    localStorage.setItem(
      `cmdctrl.draftSplit.${ID}`,
      JSON.stringify({ side: ["p2"], at: Date.now() }),
    );
    const c = await room(buildView());
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 1`);
    expect(text(c.querySelector("#draft-side-h"))).toBe(`${L.draftSideboardZone} 1`);
    expect(text(c.querySelector('[data-testid="draft-deck"]'))).toContain("Thundertrap Trainer");
    expect(text(c.querySelector('[data-testid="draft-side"]'))).toContain("Mindwhisker");
    expect(stat(c)).toBe("1");
  });

  it("keeps a move made here, for a reload, and the stats follow it", async () => {
    const c = await room(buildView());
    expect(stat(c)).toBe("2");
    const move = [...c.querySelectorAll<HTMLElement>('[data-testid="draft-deck"] button')].find(
      (b) => b.getAttribute("aria-label")!.includes(": Mindwhisker, "),
    )!;
    click(move);
    await settle();
    expect(JSON.parse(localStorage.getItem(`cmdctrl.draftSplit.${ID}`)!).side).toEqual(["p2"]);
    expect(stat(c)).toBe("1");
  });

  it("keeps the basic lands added here, for a reload (#9244)", async () => {
    const lands = (el: HTMLElement): string[] =>
      [...el.querySelectorAll(".stepper output")].map(text);
    let c = await room(buildView());
    click(c.querySelector('[aria-label="one more Forest"]')!);
    click(c.querySelector('[aria-label="one more Forest"]')!);
    click(c.querySelector('[aria-label="one more Island"]')!);
    expect(lands(c)).toEqual(["0", "1", "0", "0", "2"]);
    await settle();

    cleanup();
    c = await room(buildView());
    expect(lands(c)).toEqual(["0", "1", "0", "0", "2"]);
    expect(text(c.querySelector("#draft-deck-h"))).toBe(`${L.draftDeckZone} 2`);
    // Another seat of the draft starts with none.
    cleanup();
    c = await room(buildView({ you: 2 }));
    expect(lands(c)).toEqual(["0", "0", "0", "0", "0"]);
    // A deck the server holds is the one that opens, lands and all.
    cleanup();
    c = await room(buildView({ deck: { main: ["p1"], basics: { Swamp: 7 } } }));
    expect(lands(c)).toEqual(["0", "0", "7", "0", "0"]);
  });

  it("forgets the split once the rounds begin", async () => {
    localStorage.setItem(
      `cmdctrl.draftSplit.${ID}`,
      JSON.stringify({ side: ["p2"], at: Date.now() }),
    );
    await room(buildView({ phase: "rounds", deck: { main: ["p1"], basics: {} } }));
    await settle();
    expect(localStorage.getItem(`cmdctrl.draftSplit.${ID}`)).toBeNull();
  });
});

// ---- The room's layout: the fuse, Deck view, the corner buttons (#5848 §4, §5, §7, §8) ----

describe("the pick clock as a fuse (#5848 §7)", () => {
  const fuse = (c: HTMLElement): HTMLElement | null =>
    c.querySelector<HTMLElement>('[data-testid="draft-fuse"]');
  const burn = (c: HTMLElement): HTMLElement => fuse(c)!.querySelector<HTMLElement>(".burn")!;
  const frames = async (): Promise<void> => {
    await new Promise((r) => setTimeout(r, 60));
    flushSync();
  };

  it("burns from the server's deadline, blue with plenty of time, and keeps the text clock", async () => {
    // 43 seconds left of 60.
    const c = await room();
    await frames();
    expect(fuse(c)).not.toBeNull();
    expect(fuse(c)!.getAttribute("aria-hidden")).toBe("true");
    const width = parseFloat(burn(c).style.width);
    expect(width).toBeGreaterThan(70);
    expect(width).toBeLessThan(72);
    expect(burn(c).style.getPropertyValue("--fuse")).toBe("rgb(61, 139, 255)");
    expect(fuse(c)!.classList.contains("flash")).toBe(false);
    // The text clock is still there.
    expect(c.querySelector('[role="timer"]')).not.toBeNull();
  });

  it("is red and flashing in the last eight seconds", async () => {
    // 4 seconds left of 60: under 15 %.
    const c = await room(view({ deadline: "2026-11-11T19:00:06Z" }));
    await frames();
    expect(fuse(c)!.classList.contains("flash")).toBe(true);
    const [r, g] = burn(c).style.getPropertyValue("--fuse").match(/\d+/g)!.map(Number);
    expect(r).toBeGreaterThan(200);
    expect(g).toBeLessThan(70);
  });

  it("does not flash with more than eight seconds left", async () => {
    const c = await room(view({ deadline: "2026-11-11T19:00:11Z" }));
    await frames();
    expect(fuse(c)!.classList.contains("flash")).toBe(false);
  });

  it("only exists while a pick is being made", async () => {
    const lobby = await room(view({ state: "lobby", pack: undefined, deadline: undefined }));
    expect(fuse(lobby)).toBeNull();
    cleanup();
    const untimed = await room(view({ deadline: undefined, now: undefined }));
    expect(fuse(untimed)).toBeNull();
    cleanup();
    const building = await room(
      view({
        state: "done",
        phase: "building",
        pack: undefined,
        deadline: undefined,
        now: undefined,
        pool: [card("p1", "Thundertrap Trainer")],
        build: {
          deadline: "2026-11-11T19:15:00Z",
          now: "2026-11-11T19:00:00Z",
          seconds: 900,
          deck_min: 40,
          submitted: false,
        },
      }),
    );
    expect(fuse(building)).toBeNull();
  });
});

describe("Deck view during the draft (#5848 §5)", () => {
  const picks = [
    card("p1", "Thundertrap Trainer", { mana_value: 2 }),
    card("p2", "Mindwhisker", { mana_value: 3 }),
    card("p3", "Dire Downdraft", { mana_value: 7, type_line: "Instant" }),
  ];
  const deckBtn = (c: HTMLElement): HTMLButtonElement =>
    c.querySelector<HTMLButtonElement>('[data-testid="draft-deck-view-button"]')!;
  const deckPane = (c: HTMLElement): HTMLElement | null =>
    c.querySelector<HTMLElement>('[data-testid="draft-deck-columns"]');
  const press = (key: string, target: EventTarget = document.body): void => {
    target.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    flushSync();
  };

  it("has a corner button with the pick count that swaps the pack for the picks as a deck, and back", async () => {
    const c = await room(view({ picks }));
    expect(text(deckBtn(c))).toContain(L.draftDeckView);
    expect(text(deckBtn(c))).toContain("3 picks");
    expect(cardButtons(c).length).toBe(3);
    expect(deckPane(c)).toBeNull();

    click(deckBtn(c));
    expect(deckPane(c)).not.toBeNull();
    expect(cardButtons(c).length).toBe(0);
    expect(text(deckBtn(c))).toContain(L.draftBackToPack);
    // The note says the clock still runs, and the clock is in it.
    const note = c.querySelector('[data-testid="draft-deck-view-note"]')!;
    expect(text(note)).toContain("The pick clock is still running");
    expect(note.querySelector('[role="timer"]')).not.toBeNull();
    // The fuse keeps burning.
    expect(c.querySelector('[data-testid="draft-fuse"]')).not.toBeNull();

    click(deckBtn(c));
    expect(deckPane(c)).toBeNull();
    expect(cardButtons(c).length).toBe(3);
  });

  it("lays Main out in columns by mana value, with 6 and more last", async () => {
    const c = await room(view({ picks }));
    click(deckBtn(c));
    const col = (mv: string): string[] =>
      [...deckPane(c)!.querySelectorAll(`.col[data-mv="${mv}"] [data-move-id]`)].map(
        (el) => (el as HTMLElement).dataset.moveId!,
      );
    expect(col("2")).toEqual(["p1"]);
    expect(col("3")).toEqual(["p2"]);
    expect(col("6")).toEqual(["p3"]);
  });

  it("opens and closes with D, but not while typing, and not with a modifier", async () => {
    const c = await room(view({ picks }));
    press("d");
    expect(deckPane(c)).not.toBeNull();
    press("D");
    expect(deckPane(c)).toBeNull();

    const field = document.createElement("input");
    document.body.appendChild(field);
    press("d", field);
    expect(deckPane(c)).toBeNull();
    field.remove();

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "d", ctrlKey: true, bubbles: true }));
    flushSync();
    expect(deckPane(c)).toBeNull();
  });

  it("carries a move back to the pack screen", async () => {
    const c = await room(view({ picks }));
    click(deckBtn(c));
    click(deckPane(c)!.querySelector('[data-move-id="p2"]')!);
    expect(
      deckPane(c)!.querySelector('[data-testid="draft-deckview-side"] [data-move-id="p2"]'),
    ).not.toBeNull();
    click(deckBtn(c));
    expect(c.querySelector('[data-testid="draft-picks-side"] [data-move-id="p2"]')).not.toBeNull();
    expect(c.querySelector('[data-testid="draft-picks-main"] [data-move-id="p2"]')).toBeNull();
  });

  it("names the card in a toast when the clock runs out and picks for the viewer", async () => {
    const c = await room(view({ picks }));
    click(deckBtn(c));
    expect(c.querySelector('[data-testid="draft-toast"]')).toBeNull();
    // The server's next frame: a card more in the picks, the next pack, none of our pick sent.
    socket().frame(
      "draft",
      view({
        seq: 13,
        pick: 6,
        picks: [...picks, card("p4", "Bonecache Overseer")],
        picked_for: ["p4"],
        pack: [card("c9", "Plumecreed Escort")],
      }),
    );
    const toast = c.querySelector('[data-testid="draft-toast"]')!;
    expect(toast.getAttribute("role")).toBe("status");
    expect(text(toast)).toBe("Time ran out. Took Bonecache Overseer for you.");
    // Still in Deck view, with the new card in Main.
    expect(deckPane(c)).not.toBeNull();
    expect(deckPane(c)!.querySelector('[data-move-id="p4"]')).not.toBeNull();
  });

  it("names the card on the pack screen too (#8792)", async () => {
    const c = await room(view({ picks }));
    const next = { pick: 6, picks: [...picks, card("p4", "Bonecache Overseer")] };
    socket().frame("draft", view({ seq: 13, ...next, picked_for: ["p4"] }));
    expect(text(c.querySelector('[data-testid="draft-toast"]')!)).toBe(
      "Time ran out. Took Bonecache Overseer for you.",
    );
  });

  it("makes no toast for a pick the server did not make for the viewer", async () => {
    const c = await room(view({ picks, picked_for: ["p1"] }));
    const next = { pick: 6, picks: [...picks, card("p4", "Bonecache Overseer")] };
    socket().frame("draft", view({ seq: 13, ...next, picked_for: ["p1"] }));
    expect(c.querySelector('[data-testid="draft-toast"]')).toBeNull();
  });

  it("makes no toast for a pick the viewer sent before opening Deck view", async () => {
    const c = await room(view({ picks }));
    click(cardButtons(c)[0]);
    click(button(c, L.draftConfirmPick(1)));
    expect(socket().picks().length).toBe(1);
    click(deckBtn(c));
    socket().frame(
      "draft",
      view({
        seq: 13,
        picks: [...picks, card("c1", "Shoreline Looter")],
        pack: undefined,
        take: 0,
      }),
    );
    expect(c.querySelector('[data-testid="draft-toast"]')).toBeNull();
  });

  it("is only on the pick screen", async () => {
    const lobby = await room(view({ state: "lobby", pack: undefined, deadline: undefined }));
    expect(lobby.querySelector('[data-testid="draft-deck-view-button"]')).toBeNull();
    press("d");
    expect(lobby.querySelector('[data-testid="draft-deck-columns"]')).toBeNull();
  });
});

describe("the corner buttons (#5848 §8)", () => {
  it("are one group in the corner, and the room is padded so the last row clears them", async () => {
    const c = await room();
    expect(c.querySelectorAll('[data-testid="draft-corner-buttons"]').length).toBe(1);
    expect(c.querySelector(".roomgrid")!.classList).toContain("corner");
  });
});

// ---- Colours, curve and the full stats overlay (#5848 §6) ----

describe("the full stats overlay (#5848 §6)", () => {
  const picks = [
    card("p1", "Serra Angel", {
      colors: ["W"],
      mana_cost: "{3}{W}{W}",
      mana_value: 5,
      type_line: "Creature — Angel",
      keywords: ["Flying", "Vigilance"],
      power: "4",
      toughness: "4",
    }),
    card("p2", "Doom Blade", {
      colors: ["B"],
      mana_cost: "{1}{B}",
      mana_value: 2,
      type_line: "Instant",
      oracle_text: "Destroy target nonblack creature.",
    }),
    card("p3", "Pacifism", {
      colors: ["W"],
      mana_cost: "{1}{W}",
      mana_value: 2,
      type_line: "Enchantment — Aura",
      oracle_text: "Enchanted creature can't attack or block.",
    }),
    card("p4", "Mind Stone", {
      colors: [],
      mana_cost: "{2}",
      mana_value: 2,
      type_line: "Artifact",
      oracle_text: "{T}: Add {C}.",
    }),
  ];
  const overlay = (c: HTMLElement): HTMLElement | null =>
    c.querySelector<HTMLElement>('[data-testid="draft-stats-overlay"]');
  const button = (c: HTMLElement): HTMLButtonElement =>
    c.querySelector<HTMLButtonElement>('[data-testid="draft-stats-button"]')!;
  const closeBtn = (c: HTMLElement): HTMLButtonElement =>
    c.querySelector<HTMLButtonElement>('[data-testid="draft-stats-close"]')!;
  const press = (key: string, target: EventTarget = document.body): void => {
    target.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    flushSync();
  };

  it("is closed on load, beside Deck view, with its key", async () => {
    const c = await room(view({ picks }));
    expect(overlay(c)).toBeNull();
    expect(text(button(c))).toContain(L.draftFullStats);
    expect(button(c).getAttribute("aria-keyshortcuts")).toBe("S");
    // One group of corner buttons: Full stats first, Deck view last.
    const fabs = [...c.querySelectorAll('[data-testid="draft-corner-buttons"] .fab')];
    expect(fabs.map((b) => b.getAttribute("data-testid"))).toEqual([
      "draft-stats-button",
      "draft-deck-view-button",
    ]);
  });

  it("opens as a modal dialog with a sticky header, locks the page's scroll and focuses Close", async () => {
    const c = await room(view({ picks }));
    click(button(c));
    await settle();
    const dlg = overlay(c)!;
    expect(dlg.getAttribute("role")).toBe("dialog");
    expect(dlg.getAttribute("aria-modal")).toBe("true");
    expect(text(c.querySelector(`#${dlg.getAttribute("aria-labelledby")}`))).toBe(L.deckStats);
    expect(text(c.querySelector('[data-testid="draft-stats-counts"]'))).toBe(
      "Main 4 · Sideboard 0",
    );
    // The pick clock is in the header while drafting.
    expect(dlg.querySelector('.head [role="timer"]')).not.toBeNull();
    expect(text(closeBtn(c))).toBe(L.draftStatsClose);
    expect(document.documentElement.style.overflow).toBe("hidden");
    expect(document.activeElement).toBe(closeBtn(c));
  });

  it("closes with Close, Esc or S, gives the scroll and the focus back, and is not remembered", async () => {
    const c = await room(view({ picks }));
    for (const close of [() => click(closeBtn(c)), () => press("Escape"), () => press("s")]) {
      click(button(c));
      await settle();
      expect(overlay(c)).not.toBeNull();
      close();
      await settle();
      expect(overlay(c)).toBeNull();
      expect(document.documentElement.style.overflow).toBe("");
      expect(document.activeElement).toBe(button(c));
    }
    // A new page load opens closed.
    cleanup();
    const again = await room(view({ picks }));
    expect(overlay(again)).toBeNull();
  });

  it("opens with S, but not while typing or with a modifier held", async () => {
    const c = await room(view({ picks }));
    const field = document.createElement("input");
    document.body.appendChild(field);
    press("s", field);
    expect(overlay(c)).toBeNull();
    field.remove();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "s", ctrlKey: true, bubbles: true }));
    flushSync();
    expect(overlay(c)).toBeNull();
    press("S");
    expect(overlay(c)).not.toBeNull();
  });

  it("keeps Tab on Close", async () => {
    const c = await room(view({ picks }));
    click(button(c));
    await settle();
    const ev = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true });
    overlay(c)!.dispatchEvent(ev);
    expect(ev.defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(closeBtn(c));
  });

  it("lays out colours, card types, the curve and More detail, each row with its card names", async () => {
    const c = await room(view({ picks }));
    click(button(c));
    await settle();
    const o = overlay(c)!;
    const row = (key: string): HTMLElement => o.querySelector<HTMLElement>(`[data-row="${key}"]`)!;
    // Colours: white has 3 pips (Serra Angel WW, Pacifism W), black 1.
    expect(text(o.querySelector('[data-pips="W"]'))).toBe("3");
    expect(text(o.querySelector('[data-pips="B"]'))).toBe("1");
    expect(text(o.querySelector('[data-testid="draft-basics"]'))).toBe(
      "17 basics by pips: 13 Plains · 4 Swamp",
    );
    // Card types: a row for each, the names listed, a zero row faded.
    expect(text(row("creature"))).toBe(`${L.draftTypeCreature} 1 Serra Angel`);
    expect(row("sorcery").classList.contains("zero")).toBe(true);
    expect(text(row("other"))).toContain("Doom Blade, Pacifism, Mind Stone");
    expect(text(o.querySelector('[data-testid="draft-creature-note"]'))).toBe(
      L.draftStatsCreatureNote(1),
    );
    // The curve, larger, with its average mana value.
    expect(text(o.querySelector('[data-testid="draft-curve-average"]'))).toBe(
      L.draftStatsAverageMv("2.75"),
    );
    // More detail: type lines, creatures, roles, timing, all in the page.
    const more = o.querySelector('[data-testid="draft-more-detail"]')!;
    expect(more).not.toBeNull();
    expect(more.closest("details")).toBeNull();
    expect(text(row("line-Enchantment (Aura)"))).toContain("Pacifism");
    expect(text(row("medium"))).toBe(`${L.draftStatsMedium} 1 Serra Angel`);
    expect(row("big").classList.contains("zero")).toBe(true);
    expect(text(row("evasive"))).toContain("Serra Angel");
    expect(text(row("removal"))).toContain("Doom Blade, Pacifism");
    expect(text(row("fliers"))).toContain("Serra Angel");
    expect(text(row("ramp"))).toContain("Mind Stone");
    expect(row("counters").classList.contains("zero")).toBe(true);
    expect(text(row("instant-speed"))).toContain("Doom Blade");
    expect(text(row("colourless"))).toContain("Mind Stone");
  });

  it("counts Main and Sideboard apart, and Main only for the stats", async () => {
    const c = await room(view({ picks }));
    click(
      [...c.querySelectorAll<HTMLElement>('[data-testid="draft-picks-main"] [data-move-id]')].find(
        (b) => b.dataset.moveId === "p2",
      )!,
    );
    await settle();
    click(button(c));
    await settle();
    expect(text(c.querySelector('[data-testid="draft-stats-counts"]'))).toBe(
      "Main 3 · Sideboard 1",
    );
    expect(overlay(c)!.querySelector('[data-pips="B"]')).toBeNull();
  });

  it("closes itself when the picks are over", async () => {
    const c = await room(view({ picks }));
    click(button(c));
    await settle();
    socket().frame(
      "draft",
      view({
        state: "done",
        phase: "building",
        seq: 99,
        pack: undefined,
        take: 0,
        picks,
        pool: picks,
      }),
    );
    await settle();
    expect(overlay(c)).toBeNull();
    expect(document.documentElement.style.overflow).toBe("");
  });
});

describe("colours and curve across the top of Deck view (#5848 §6)", () => {
  it("shows the compact strip above the columns, and no separate curve panel", async () => {
    const picks = [card("p1", "Thundertrap Trainer", { colors: ["U"], mana_cost: "{1}{U}" })];
    const c = await room(view({ picks }));
    click(c.querySelector('[data-testid="draft-deck-view-button"]')!);
    const pane = c.querySelector('[data-testid="draft-deck-view"]')!;
    const kids = [...pane.children].map((k) => k.getAttribute("data-testid"));
    expect(kids.indexOf("draft-stats")).toBeGreaterThan(-1);
    expect(kids.indexOf("draft-stats")).toBeLessThan(kids.indexOf("draft-deck-columns"));
    expect(c.querySelectorAll('[data-testid="draft-stats"]').length).toBe(1);
  });
});

describe("the card chosen when the timer runs out (#8792)", () => {
  const chosen = (c: HTMLElement): string[] =>
    cardButtons(c)
      .filter((b) => b.getAttribute("aria-pressed") === "true")
      .map((b) => b.getAttribute("aria-label")!.split(",")[0]);

  it("tells the server what is chosen, changed and cleared", async () => {
    const c = await room(view());
    const v = view();
    const [a, b] = cardButtons(c);
    click(a);
    click(b);
    click(b);
    const sent = socket().selects();
    expect(sent.map((s) => s.cards.length)).toEqual([1, 1, 0]);
    expect(sent[0].cards).not.toEqual(sent[1].cards);
    expect(sent.every((s) => s.round === v.round && s.pick === v.pick)).toBe(true);
    expect(socket().picks()).toEqual([]);
  });

  it("opens on what the server kept, and sends nothing for it", async () => {
    const id = view().pack![1].id;
    const c = await room(view({ selected: [id] }));
    expect(chosen(c)).toHaveLength(1);
    expect(socket().selects()).toEqual([]);
  });

  it("keeps what is chosen through Deck view", async () => {
    const c = await room(view());
    click(cardButtons(c)[0]);
    const before = chosen(c);
    const deck = c.querySelector<HTMLButtonElement>('[data-testid="draft-deck-view-button"]')!;
    click(deck);
    expect(chosen(c)).toEqual([]);
    click(deck);
    expect(before).toHaveLength(1);
    expect(chosen(c)).toEqual(before);
  });

  it("starts the next pack with nothing chosen", async () => {
    const c = await room(view());
    click(cardButtons(c)[0]);
    socket().frame("draft", view({ seq: 13, pick: view().pick! + 1 }));
    expect(chosen(c)).toEqual([]);
    expect(socket().selects()).toHaveLength(1);
  });

  it("sends what is chosen again on a new socket", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const c = await room(view());
    click(cardButtons(c)[0]);
    const [first] = socket().selects();
    const old = socket();
    old.drop(1006);
    await vi.advanceTimersByTimeAsync(5000);
    expect(socket()).not.toBe(old);
    socket().emit("open", {});
    socket().frame("draft", view({ seq: 13 }));
    expect(chosen(c)).toHaveLength(1);
    expect(socket().selects()).toEqual([first]);
  });

  it("puts a card dragged to the Sideboard there when the clock takes it", async () => {
    const c = await room(view({ mode: "pick_two", take: 2, picks: [] }));
    dragToSide(c, cardButtons(c)[0]);
    expect(socket().picks()).toEqual([]);
    const { cards } = socket().selects()[0];
    const [mine, other] = [PACK.find((p) => p.id === cards[0])!, card("p9", "Mindwhisker")];
    socket().frame(
      "draft",
      view({ seq: 13, pick: 9, picks: [mine, other], picked_for: [mine.id, other.id] }),
    );
    const pile = (z: string): string => text(c.querySelector(`[data-testid="draft-picks-${z}"]`)!);
    expect(pile("side")).toContain(mine.name);
    expect(pile("main")).toContain(other.name);
    await afterDrag();
  });
});

describe("the corner buttons and the pick bar on a phone (#8884)", () => {
  it("lifts the buttons by the bar's height while there is a pack to pick from", async () => {
    vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(109);
    const c = await room(view());
    const fabs = c.querySelector<HTMLElement>('[data-testid="draft-corner-buttons"]')!;
    expect(fabs.classList.contains("lifted")).toBe(true);
    expect(fabs.style.getPropertyValue("--lift")).toBe("109px");
    // Deck view has no pick bar, nor has the wait for the others.
    const deck = fabs.querySelector<HTMLButtonElement>('[data-testid="draft-deck-view-button"]')!;
    click(deck);
    expect(fabs.classList.contains("lifted")).toBe(false);
    click(deck);
    expect(fabs.classList.contains("lifted")).toBe(true);
    socket().frame("draft", view({ seq: 13, pack: undefined, take: 0 }));
    expect(fabs.classList.contains("lifted")).toBe(false);
  });
});
