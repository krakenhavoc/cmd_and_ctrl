// @vitest-environment jsdom
//
// ADR 0215 slice 3: the scheduled-table pages (#/scheduled/new and
// #/scheduled/<id>) and Tables' Scheduled section, against a stubbed
// /scheduled API.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

import ScheduledSection from "./components/ScheduledSection.svelte";
import Scheduled from "../routes/Scheduled.svelte";
import ScheduleTable from "../routes/ScheduleTable.svelte";
import { L } from "./labels";
import { movedLine, movedShort, type Plan } from "./scheduled";
import { session, setSession, type Session } from "./session";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

const ME = "5b0d6a3e-8f7f-4e0e-9b1a-0f3c1d2e4a5b";
const GAME = "9c0c0c0c-0c0c-4c0c-8c0c-0c0c0c0c0c0c";
const START = Date.now() + 2 * 86_400_000;

function sess(role: Session["principal"]["role"], userID?: string): Session {
  const expires = new Date(Date.now() + 86_400_000).toISOString();
  return {
    token: `${role}-tok`,
    expiresAt: expires,
    principal: { role, user_id: userID, name: "Ann", issued_at: expires, expires_at: expires },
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

function base(over: Partial<Plan> = {}): Plan {
  return {
    id: "p1",
    name: "Friday pod",
    host: "Ann",
    host_zone: "UTC",
    starts_at: START,
    ends_at: START + 3 * 3_600_000,
    doors_open_at: START - 15 * 60_000,
    held_until: START + 10 * 60_000,
    length_minutes: 180,
    players: 4,
    status: "scheduled",
    open_seats: 2,
    waitlist: 1,
    options: {},
    ...over,
  };
}

let calls: { method: string; path: string; body?: unknown }[] = [];
let current: Plan = base();
let afterWrite: Plan = base();

beforeEach(() => {
  calls = [];
  current = base();
  afterWrite = base();
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init: RequestInit = {}) => {
      const method = init.method ?? "GET";
      const body = init.body ? JSON.parse(init.body as string) : undefined;
      calls.push({ method, path, body });
      if (path === "/scheduled" && method === "GET")
        return reply(200, { plans: [current], max_upcoming_per_host: 3 });
      if (path === "/scheduled" && method === "POST") return reply(201, { ...base(), id: "new1" });
      if (path === "/scheduled/p1" && method === "GET") return reply(200, current);
      if (path === "/scheduled/p1/claim")
        return reply(200, {
          token: "seat-tok",
          expires_at: new Date(Date.now() + 86_400_000).toISOString(),
          principal: { role: "player", user_id: ME, name: "Bea" },
          game: { id: GAME },
          player_id: "pl1",
        });
      if (path === "/me/setup") return reply(200, {});
      if (path.startsWith("/scheduled/p1")) return reply(200, afterWrite);
      return reply(404, { error: "unexpected " + path });
    }),
  );
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  setSession(null);
  location.hash = "";
});

async function settle(): Promise<void> {
  for (let i = 0; i < 6; i++) {
    await Promise.resolve();
    await new Promise((r) => setTimeout(r, 0));
    flushSync();
  }
}
function button(root: HTMLElement, text: string): HTMLButtonElement | undefined {
  return [...root.querySelectorAll<HTMLButtonElement>("button")].find(
    (b) => b.textContent?.trim() === text,
  );
}
function link(root: HTMLElement, text: string): HTMLAnchorElement | undefined {
  return [...root.querySelectorAll<HTMLAnchorElement>("a")].find(
    (a) => a.textContent?.trim() === text,
  );
}

describe("a scheduled table's page", () => {
  it("shows a signed-out visitor the counts, no names, and Sign in", async () => {
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(container.textContent).toContain("Friday pod");
    expect(container.textContent).toContain("Hosted by Ann");
    expect(container.textContent).toContain("2 of 4 seats open · 1 on the waitlist");
    expect(link(container, L.scheduledSignIn)?.getAttribute("href")).toBe("#/login");
    expect(button(container, L.reserveSeat)).toBeUndefined();
    expect(container.querySelector(`[aria-label="${L.scheduledPeople}"]`)).toBeNull();
  });

  it("lets a signed-in stranger reserve, then leave after a confirm", async () => {
    setSession(sess("identified", ME));
    afterWrite = base({
      open_seats: 1,
      you: { state: "seat", position: 2 },
      list: [
        { display_name: "Ann", state: "seat", host: true },
        { display_name: "Bea", state: "seat", you: true },
      ],
    });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    click(button(container, L.reserveSeat)!);
    await settle();
    expect(calls.some((c) => c.method === "PUT" && c.path === "/scheduled/p1/rsvp")).toBe(true);
    expect(container.textContent).toContain("You have a seat (2 of 4).");
    const names = container.querySelector(`[aria-label="${L.scheduledPeople}"]`);
    expect(names?.textContent).toContain("Ann");
    expect(names?.textContent).toContain("Bea (you)");

    afterWrite = base();
    click(button(container, L.leaveScheduled)!);
    await settle();
    expect(container.textContent).toContain("Your place goes to the next person.");
    click(button(container, L.leaveScheduled)!);
    await settle();
    expect(calls.some((c) => c.method === "DELETE" && c.path === "/scheduled/p1/rsvp")).toBe(true);
  });

  it("offers the waitlist when every seat is reserved", async () => {
    setSession(sess("identified", ME));
    current = base({ open_seats: 0 });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(button(container, L.joinWaitlist)).toBeDefined();
  });

  it("gives the host the list with Remove, and Cancel table", async () => {
    setSession(sess("identified", ME));
    current = base({
      is_host: true,
      moves_left: 3,
      you: { state: "seat", position: 1 },
      list: [
        { display_name: "Ann", state: "seat", host: true, you: true, discord_id: "1" },
        { display_name: "Bea", state: "seat", discord_id: "2" },
        { display_name: "Cal", state: "waiting", discord_id: "3" },
      ],
    });
    afterWrite = current;
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(container.textContent).toContain("You're the host: you hold seat 1.");
    expect(button(container, L.reserveSeat)).toBeUndefined();
    expect(button(container, L.leaveScheduled)).toBeUndefined();
    const removes = [...container.querySelectorAll("button")].filter(
      (b) => b.textContent?.trim() === L.removeReservation,
    );
    expect(removes).toHaveLength(2); // Bea and Cal, never the host
    click(removes[1]);
    await settle();
    expect(container.textContent).toContain("Remove Cal?");
    const confirm = container.querySelector('[aria-label="confirm"]') as HTMLElement;
    click(button(confirm, L.removeReservation)!);
    await settle();
    expect(calls.some((c) => c.method === "DELETE" && c.path === "/scheduled/p1/rsvps/3")).toBe(
      true,
    );

    click(button(container, L.cancelScheduled)!);
    await settle();
    click(button(container, L.cancelScheduled)!);
    await settle();
    expect(calls.some((c) => c.method === "DELETE" && c.path === "/scheduled/p1")).toBe(true);
  });

  it("takes a held seat once the doors open, and goes to the table", async () => {
    setSession(sess("identified", ME));
    current = base({
      status: "open",
      game_id: GAME,
      you: { state: "held", position: 2, held_until: START + 600_000 },
      list: [
        { display_name: "Ann", state: "held", host: true },
        { display_name: "Bea", state: "held", you: true, held_until: START + 600_000 },
      ],
    });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(container.textContent).toContain("Your seat is held until");
    click(button(container, L.takeYourSeat)!);
    await settle();
    expect(calls.some((c) => c.method === "POST" && c.path === "/scheduled/p1/claim")).toBe(true);
    expect(get(session)?.gameID).toBe(GAME);
    expect(location.hash).toBe(`#/games/${GAME}`);
  });

  it("says waitlist when the last seat went while the page was open (#8809)", async () => {
    setSession(sess("identified", ME));
    current = base({ open_seats: 1 });
    afterWrite = base({ open_seats: 0, you: { state: "waiting", position: 1 } });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    click(button(container, L.reserveSeat)!);
    await settle();
    expect(container.textContent).toContain("You’re on the waitlist.");
    expect(container.textContent).not.toContain("You have a seat");
  });

  it("reads the plan again when you come back to the tab (#8809)", async () => {
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    current = base({ open_seats: 0, waitlist: 0 });
    document.dispatchEvent(new Event("visibilitychange"));
    await settle();
    expect(container.textContent).toContain("All 4 seats taken");
  });

  it("claims nothing about a place at a cancelled table (#8809)", async () => {
    setSession(sess("identified", ME));
    current = base({ status: "cancelled", you: { state: "seat", position: 2 } });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(container.textContent).not.toContain("You have a seat");
    expect(container.textContent).not.toContain("seats open");
  });

  it("changes only what the host edited (#8810)", async () => {
    setSession(sess("identified", ME));
    current = base({ is_host: true, moves_left: 2, you: { state: "seat", position: 1 } });
    afterWrite = { ...current, name: "Saturday pod", players: 3 };
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    click(button(container, L.changeScheduled)!);
    await settle();
    const form = container.querySelector<HTMLFormElement>(
      `form[aria-label="${L.changeScheduled}"]`,
    )!;
    expect(form.textContent).toContain("The start can change 2 more times.");
    expect(button(form, L.saveScheduledChanges)!.disabled).toBe(true);
    const name = form.querySelector<HTMLInputElement>("#cp-name")!;
    expect(document.activeElement).toBe(name);
    name.value = "Saturday pod";
    name.dispatchEvent(new Event("input"));
    const players = form.querySelector<HTMLSelectElement>("#cp-players")!;
    players.value = "3";
    players.dispatchEvent(new Event("change"));
    flushSync();
    expect(form.textContent).toContain("front of the waitlist");
    form.dispatchEvent(new Event("submit", { cancelable: true }));
    await settle();
    expect(calls.find((c) => c.method === "PATCH")).toMatchObject({
      path: "/scheduled/p1",
      body: { name: "Saturday pod", players: 3 },
    });
    expect(container.querySelector("form")).toBeNull();
    expect(container.textContent).toContain("Saturday pod");
  });

  it("fixes the start once the moves are spent, and still changes the rest (#8810)", async () => {
    setSession(sess("identified", ME));
    current = base({ is_host: true, moves_left: 0, you: { state: "seat", position: 1 } });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    click(button(container, L.changeScheduled)!);
    await settle();
    expect(container.querySelector<HTMLInputElement>("#cp-date")!.disabled).toBe(true);
    expect(container.querySelector<HTMLInputElement>("#cp-name")!.disabled).toBe(false);
    expect(container.textContent).toContain("can’t change again");
  });

  it("says the time changed until the doors open (#8877)", async () => {
    setSession(sess("identified", ME));
    const moved = { moved_from: START - 86_400_000, you: { state: "seat", position: 2 } } as const;
    current = base(moved);
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(movedLine(current)).toMatch(/^Time changed\. It was /);
    expect(container.textContent).toContain(movedLine(current));

    current = base({ ...moved, status: "open", you: { state: "held", position: 2 } });
    document.dispatchEvent(new Event("visibilitychange"));
    await settle();
    expect(container.textContent).toContain("The doors are open.");
    expect(container.textContent).not.toContain("Time changed");
  });

  it("says nothing of a change to someone it isn't news to (#8877)", async () => {
    setSession(sess("identified", ME));
    current = base({ you: { state: "seat", position: 2 } });
    const { container } = render(Scheduled, { id: "p1" });
    await settle();
    expect(container.textContent).toContain("You have a seat");
    expect(container.textContent).not.toContain("Time changed");
  });

  it("says a plan is gone on a 404", async () => {
    const { container } = render(Scheduled, { id: "nope" });
    await settle();
    expect(container.textContent).toContain("That scheduled table isn’t there.");
  });
});

describe("the Schedule a table form", () => {
  it("sends the start as an instant with the chosen zone, then opens the plan", async () => {
    setSession(sess("identified", ME));
    const { container } = render(ScheduleTable, {});
    await settle();
    const form = container.querySelector(
      `[aria-label="${L.scheduleTableForm}"]`,
    ) as HTMLFormElement;
    expect(form).not.toBeNull();
    const zone = container.querySelector<HTMLSelectElement>("#st-zone")!;
    zone.value = "UTC";
    zone.dispatchEvent(new Event("change"));
    const date = container.querySelector<HTMLInputElement>("#st-date")!;
    const day = new Date(START).toISOString().slice(0, 10);
    date.value = day;
    date.dispatchEvent(new Event("input"));
    const time = container.querySelector<HTMLInputElement>("#st-time")!;
    time.value = "20:00";
    time.dispatchEvent(new Event("input"));
    const three = container.querySelector<HTMLInputElement>('input[name="st-players"][value="3"]')!;
    click(three);
    // #8970: the Vanguard and Rank cards options, by their labels.
    for (const name of [L.vanguardSetting, L.ranksSetting]) {
      const opt = [...container.querySelectorAll("label.opt")].find((l) =>
        l.textContent?.trim().startsWith(name),
      );
      click(opt!.querySelector("input")!);
    }
    flushSync();
    form.dispatchEvent(new Event("submit", { cancelable: true }));
    await settle();
    const post = calls.find((c) => c.method === "POST" && c.path === "/scheduled");
    expect(post?.body).toMatchObject({
      zone: "UTC",
      players: 3,
      length_minutes: 180,
      starts_at: Date.parse(`${day}T20:00:00Z`),
      vanguard: true,
      ranks: true,
    });
    expect(location.hash).toBe("#/scheduled/new1");
  });

  it("refuses a start too soon before sending anything", async () => {
    setSession(sess("identified", ME));
    const { container } = render(ScheduleTable, {});
    await settle();
    const zone = container.querySelector<HTMLSelectElement>("#st-zone")!;
    zone.value = "UTC";
    zone.dispatchEvent(new Event("change"));
    const date = container.querySelector<HTMLInputElement>("#st-date")!;
    date.value = "2020-01-01";
    date.dispatchEvent(new Event("input"));
    const form = container.querySelector("form")!;
    form.dispatchEvent(new Event("submit", { cancelable: true }));
    await settle();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
    expect(container.textContent).toContain("at least 30 minutes from now");
  });
});

describe("Tables' Scheduled section", () => {
  it("lists plans with your place, linking to each page", async () => {
    current = base({ is_host: true });
    const { container } = render(ScheduledSection, {});
    await settle();
    const list = container.querySelector(`[aria-label="${L.scheduledList}"]`);
    expect(list).not.toBeNull();
    expect(container.textContent).toContain(L.scheduledHeading);
    expect(list?.textContent).toContain("Friday pod");
    expect(list?.textContent).toContain("Host");
    expect(list?.querySelector("a")?.getAttribute("href")).toBe("#/scheduled/p1");
  });

  it("says a row's time changed until the doors open (#8877)", async () => {
    const moved = base({ id: "m1", moved_from: START - 86_400_000 });
    const rows = [moved, base({ id: "m2", moved_from: moved.moved_from, status: "open" }), base()];
    const { container } = render(ScheduledSection, { load: async () => ({ plans: rows }) });
    await settle();
    const text = (id: string) =>
      container.querySelector(`a[href="#/scheduled/${id}"]`)?.textContent ?? "";
    expect(movedShort(moved)).toMatch(/^Time changed from /);
    expect(text("m1")).toContain(movedShort(moved));
    expect(text("m2")).toContain("Doors open");
    expect(text("m2")).not.toContain("Time changed");
    expect(text("p1")).not.toContain("Time changed");
  });

  it("draws nothing with nothing to list", async () => {
    const { container } = render(ScheduledSection, {
      load: async () => ({ plans: [] }),
    });
    await settle();
    expect(container.textContent?.trim()).toBe("");
  });
});
