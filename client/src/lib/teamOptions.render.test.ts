// @vitest-environment jsdom
//
// #9355: the create form and the settings panel offer one team option at a
// time, and none in a two-seat format. #10196: the create form groups them
// under Seating, and a box that can't be ticked says why.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import Lobby from "../routes/Lobby.svelte";
import TableSettingsPanel from "./components/TableSettingsPanel.svelte";
import { loadAppConfig, resetAppConfigForTests } from "./env";
import { L } from "./labels";
import type { TableSettingsView } from "./protocol";
import { setSession, type Session } from "./session";
import { DEFAULT_TABLE_SETTINGS } from "./tableSettings";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

let posted: Record<string, unknown>[] = [];

beforeEach(async () => {
  posted = [];
  const answers: Record<string, unknown> = {
    "/config": { env: "prod", features: { two_headed_giant: true, emperor: true, star: true } },
    "/games": { games: [] },
    "/me/setup": { setup: null },
    "/bot/options": { enabled: true, tiers: [], decks: [] },
  };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init: RequestInit = {}) => {
      if (init.method === "POST" && url === "/games") posted.push(JSON.parse(String(init.body)));
      return new Response(JSON.stringify(answers[url] ?? {}), { status: 200 });
    }),
  );
  await loadAppConfig();
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  resetAppConfigForTests();
  setSession(null);
});

async function settle(): Promise<void> {
  for (let i = 0; i < 8; i++) {
    await new Promise((r) => setTimeout(r, 0));
    flushSync();
  }
}

describe("the new-table form", () => {
  async function form(): Promise<HTMLFormElement> {
    const at = new Date().toISOString();
    const later = new Date(Date.now() + 86_400_000).toISOString();
    const user = "6f9619ff-8b86-d011-b42d-00c04fc964ff";
    setSession({
      token: "t",
      expiresAt: later,
      principal: {
        role: "identified",
        user_id: user,
        name: "Alice",
        issued_at: at,
        expires_at: later,
      },
    } as Session);
    const { container } = render(Lobby as never, {} as never);
    await settle();
    click(container.querySelector<HTMLButtonElement>('button[aria-label="new table"]')!);
    flushSync();
    return container.querySelector<HTMLFormElement>("form.new-table")!;
  }
  const box = (f: HTMLElement, name: string): HTMLInputElement | null =>
    [...f.querySelectorAll<HTMLLabelElement>(".use-setup")]
      .find((l) => l.textContent?.trim().startsWith(name))
      ?.querySelector("input") ?? null;

  it("offers one team option at a time", async () => {
    const f = await form();
    const names = [L.twoHeadedGiantSetting, L.emperorSetting, L.starSetting];
    for (const name of names) {
      click(box(f, name)!);
      flushSync();
      expect(names.filter((n) => box(f, n)!.disabled)).toEqual(names.filter((n) => n !== name));
      click(box(f, name)!);
      flushSync();
    }
  });

  it("groups them under Seating and says why a box can't be ticked", async () => {
    const f = await form();
    const group = f.querySelector<HTMLFieldSetElement>("fieldset.nt-seating")!;
    expect(group.querySelector("legend")?.textContent).toBe(L.tableSeating);
    expect(group.textContent).toContain(L.tableSeatingSummary);
    for (const name of [L.twoHeadedGiantSetting, L.emperorSetting, L.starSetting]) {
      expect(group.contains(box(f, name))).toBe(true);
    }
    expect(group.querySelector(".why")).toBeNull();
    click(box(f, L.twoHeadedGiantSetting)!);
    flushSync();
    const why = (name: string) => box(f, name)!.closest("label")!.querySelector(".why");
    expect(why(L.twoHeadedGiantSetting)).toBeNull();
    for (const other of [L.emperorSetting, L.starSetting]) {
      expect(why(other)?.textContent).toBe(`Turn off ${L.twoHeadedGiantSetting} first.`);
    }
    click(box(f, L.twoHeadedGiantSetting)!);
    flushSync();
    expect(group.querySelector(".why")).toBeNull();
    click(box(f, L.starSetting)!);
    flushSync();
    expect(why(L.emperorSetting)?.textContent).toBe(`Turn off ${L.starSetting} first.`);
    f.dispatchEvent(new SubmitEvent("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(posted).toHaveLength(1);
    expect(posted[0].star).toBe(true);
    expect(posted[0].emperor).toBeUndefined();
  });

  it("names the five- and six-seat variants in a four-seat format's line", async () => {
    const f = await form();
    const line = (id: string) =>
      f.querySelector(`input[value="${id}"]`)!.closest("label")!.querySelector(".format-sum")!
        .textContent;
    for (const id of ["commander", "oathbreaker"]) {
      expect(line(id)).toContain(
        `up to 4 players (5 with the ${L.starSetting}, 6 with the ${L.emperorSetting})`,
      );
    }
    expect(line("standard")).toMatch(/^2 players, /);
  });

  it("offers none in Standard, and doesn't send one ticked before", async () => {
    const f = await form();
    click(box(f, L.twoHeadedGiantSetting)!);
    click(f.querySelector<HTMLInputElement>('input[value="standard"]')!);
    flushSync();
    expect(box(f, L.twoHeadedGiantSetting)).toBeNull();
    expect(box(f, L.emperorSetting)).toBeNull();
    expect(box(f, L.starSetting)).toBeNull();
    expect(f.querySelector("fieldset.nt-seating")).toBeNull();
    f.dispatchEvent(new SubmitEvent("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(posted).toHaveLength(1);
    expect(posted[0].format).toBe("standard");
    expect(posted[0].two_headed_giant).toBeUndefined();
  });
});

describe("the settings panel", () => {
  function panel(settings: Partial<TableSettingsView>): (name: string) => HTMLElement {
    const { container } = render(
      TableSettingsPanel as never,
      {
        settings: { ...DEFAULT_TABLE_SETTINGS, ...settings },
        canManage: true,
        gameState: "lobby",
        onpatch: () => {},
      } as never,
    );
    return (name) => container.querySelector<HTMLElement>(`[data-field="${name}"]`)!;
  }
  const off = (el: HTMLElement): boolean => el.querySelector("input")!.disabled;

  it("disables the other team options and says which to turn off", () => {
    const field = panel({ two_headed_giant: true, starting_life: 30 });
    expect(off(field("two_headed_giant"))).toBe(false);
    for (const other of ["emperor", "star"]) {
      expect(off(field(other))).toBe(true);
      expect(field(other).textContent).toContain(`Turn off ${L.twoHeadedGiantSetting} first.`);
    }
    expect(field("starting_life").querySelector("input")!.value).toBe("30");
    expect(field("starting_life").textContent).toContain(
      `What each team starts on. ${L.twoHeadedGiantSetting} is 30.`,
    );
  });

  it("disables them all in a two-seat format", () => {
    const field = panel({ format: "standard", starting_life: 20 });
    for (const name of ["two_headed_giant", "emperor", "star"]) {
      expect(off(field(name))).toBe(true);
      expect(field(name).textContent).toContain("Standard is for two players.");
    }
  });
});
