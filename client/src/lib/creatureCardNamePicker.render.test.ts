// @vitest-environment jsdom
//
// #6097 — the "choose a creature card name" picker (Psychic Paper): a
// choose_card_name prompt with creature_card_name set. The server refuses
// any name that is not a creature card's, so the picker searches the card
// database as the player types and sends only names it has listed, never
// raw text.

import { describe, it, expect, afterEach, vi } from "vitest";

const searches: string[] = [];
vi.mock("./api", async (orig) => {
  const actual = (await orig()) as Record<string, unknown>;
  return {
    ...actual,
    searchCreatureNames: (_game: string, _choice: string, q: string) => {
      searches.push(q);
      return Promise.resolve(q.toLowerCase().startsWith("grizz") ? ["Grizzly Bears"] : []);
    },
  };
});

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import type { ActionType, GameView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  searches.length = 0;
});

const snapWithCreatureNamePrompt = (): GameView =>
  ({
    id: "g",
    state: "active",
    seats: [
      { id: "me", name: "Me" },
      { id: "them", name: "Them" },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { number: 3, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    mulligans_open: false,
    pending_choices: [
      {
        id: "choice-paper",
        kind: "choose_card_name",
        chooser: "me",
        from_player: "me",
        reason: "Psychic Paper — choose a creature card name for the equipped creature",
        name_options: ["Serra Angel"],
        creature_card_name: true,
        options: [],
      },
    ],
  }) as unknown as GameView;

interface Sent {
  type: ActionType;
  params?: unknown;
}

function mount(): { container: HTMLElement; sent: Sent[] } {
  const sent: Sent[] = [];
  const view = render(
    ChoiceDockHarness as never,
    {
      snap: snapWithCreatureNamePrompt(),
      viewerID: "me",
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      lastError: null,
    } as never,
  );
  return { container: view.container, sent };
}

const box = (container: HTMLElement): HTMLInputElement =>
  container.querySelector("input.type-filter") as HTMLInputElement;

function type(container: HTMLElement, text: string): void {
  box(container).value = text;
  box(container).dispatchEvent(new Event("input", { bubbles: true }));
  flushSync();
}

function pressEnter(container: HTMLElement): void {
  box(container).dispatchEvent(
    new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
  );
  flushSync();
}

const picks = (container: HTMLElement): (string | undefined)[] =>
  Array.from(container.querySelectorAll("button.type-pick")).map((b) => b.textContent?.trim());

describe("ChoicePromptModal — choose a creature card name (#6097)", () => {
  it("offers the visible creature card names and sends one that is clicked", () => {
    const { container, sent } = mount();
    expect(picks(container)).toEqual(["Serra Angel"]);
    click(container.querySelector("button.type-pick") as HTMLElement);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-paper", card_name: "Serra Angel" } },
    ]);
  });

  it("searches the card database and sends the found name in its listed spelling", async () => {
    vi.useFakeTimers();
    const { container, sent } = mount();
    type(container, "grizzly bears");
    await vi.advanceTimersByTimeAsync(250);
    flushSync();
    expect(searches).toContain("grizzly bears");
    expect(picks(container)).toEqual(["Grizzly Bears"]);
    pressEnter(container);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-paper", card_name: "Grizzly Bears" } },
    ]);
  });

  it("never sends a name it has not listed", async () => {
    vi.useFakeTimers();
    const { container, sent } = mount();
    type(container, "Lightning Bolt");
    await vi.advanceTimersByTimeAsync(250);
    flushSync();
    pressEnter(container);
    expect(sent).toEqual([]);
    expect(container.textContent).toContain("No creature card matches");
  });
});
