// @vitest-environment jsdom
//
// S8-35 (#6479) — the "choose_word" picker: "choose an artist" (a closed
// vocabulary the server checks, searched as the player types, only listed
// names sent) and "choose a word" (letters only within the card's bounds,
// checked before it is sent).

import { describe, it, expect, afterEach, vi } from "vitest";

const searches: string[] = [];
vi.mock("./api", async (orig) => {
  const actual = (await orig()) as Record<string, unknown>;
  return {
    ...actual,
    searchWordOptions: (_game: string, _choice: string, q: string) => {
      searches.push(q);
      return Promise.resolve(q.toLowerCase().startsWith("reb") ? ["Rebecca Guay"] : []);
    },
  };
});

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import type { ActionType, GameView, PendingChoiceView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";
import { L } from "./labels";
import { wordProblem, wordRule } from "./wordPrompt";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  searches.length = 0;
});

const snapWith = (choice: Partial<PendingChoiceView>): GameView =>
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
        id: "choice-word",
        kind: "choose_word",
        chooser: "me",
        from_player: "me",
        options: [],
        ...choice,
      },
    ],
  }) as unknown as GameView;

interface Sent {
  type: ActionType;
  params?: unknown;
}

function mount(choice: Partial<PendingChoiceView>): { container: HTMLElement; sent: Sent[] } {
  const sent: Sent[] = [];
  const view = render(
    ChoiceDockHarness as never,
    {
      snap: snapWith(choice),
      viewerID: "me",
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      lastError: null,
    } as never,
  );
  return { container: view.container, sent };
}

const box = (container: HTMLElement, name: string): HTMLInputElement =>
  container.querySelector(`input[aria-label="${name}"]`) as HTMLInputElement;

function type(input: HTMLInputElement, text: string): void {
  input.value = text;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  flushSync();
}

function pressEnter(input: HTMLInputElement): void {
  input.dispatchEvent(
    new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
  );
  flushSync();
}

const picks = (container: HTMLElement): (string | undefined)[] =>
  Array.from(container.querySelectorAll("button.type-pick")).map((b) => b.textContent?.trim());

describe("ChoicePromptModal — choose an artist (S8-35)", () => {
  const artist = {
    reason: "Drawn Together — choose an artist",
    word_vocabulary: "artist" as const,
    word_options: ["Mark Tedin"],
  };

  it("offers the visible artists and sends one that is clicked", () => {
    const { container, sent } = mount(artist);
    expect(box(container, L.wordArtistSearch)).not.toBeNull();
    expect(picks(container)).toEqual(["Mark Tedin"]);
    click(container.querySelector("button.type-pick") as HTMLElement);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-word", word: "Mark Tedin" } },
    ]);
  });

  it("searches every artist and sends the found one in its listed spelling", async () => {
    vi.useFakeTimers();
    const { container, sent } = mount(artist);
    const input = box(container, L.wordArtistSearch);
    type(input, "rebecca guay");
    await vi.advanceTimersByTimeAsync(250);
    flushSync();
    expect(searches).toContain("rebecca guay");
    expect(picks(container)).toEqual(["Rebecca Guay"]);
    pressEnter(input);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-word", word: "Rebecca Guay" } },
    ]);
  });

  it("never sends typing that names no listed artist", () => {
    const { container, sent } = mount(artist);
    const input = box(container, L.wordArtistSearch);
    type(input, "Nobody At All");
    pressEnter(input);
    expect(sent).toEqual([]);
  });
});

describe("ChoicePromptModal — guess the artist of a covered card (S82 gap11 k015)", () => {
  const guess = {
    reason: "Squirrel Farm — guess the artist of the revealed card",
    word_vocabulary: "artist" as const,
    word_options: ["Mark Tedin"],
    covered_card: {
      name: "Guay Bear",
      mana_cost: "{1}{G}",
      type_line: "Creature — Bear",
      oracle_text: "Trample",
      pt: "2/2",
    },
  };

  it("shows the revealed card as text only, with no image and no credit", () => {
    const { container, sent } = mount(guess);
    const card = container.querySelector(`[aria-label="${L.coveredCard}"]`) as HTMLElement;
    expect(card).not.toBeNull();
    expect(card.textContent).toContain("Guay Bear");
    expect(card.textContent).toContain("Creature — Bear");
    expect(card.textContent).toContain("Trample");
    expect(card.textContent).toContain("2/2");
    expect(card.querySelector("img")).toBeNull();
    // The guess is the artist picker's answer.
    click(container.querySelector("button.type-pick") as HTMLElement);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-word", word: "Mark Tedin" } },
    ]);
  });

  it("shows no covered card on an ordinary artist prompt", () => {
    const { container } = mount({ ...guess, covered_card: undefined });
    expect(container.querySelector(`[aria-label="${L.coveredCard}"]`)).toBeNull();
  });
});

describe("ChoicePromptModal — choose a word (S8-35)", () => {
  const word = {
    reason: "Meddling Kids — choose a word with four or more letters",
    word_vocabulary: "word" as const,
    word_min: 4,
  };

  it("sends a letters-only word of the right length as typed", () => {
    const { container, sent } = mount(word);
    const input = box(container, L.wordLettersInput);
    type(input, "  Flying ");
    pressEnter(input);
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-word", word: "Flying" } },
    ]);
  });

  it("holds a word that is too short or not letters, and says why", () => {
    const { container, sent } = mount(word);
    const input = box(container, L.wordLettersInput);
    type(input, "fly");
    pressEnter(input);
    type(input, "two words");
    pressEnter(input);
    expect(sent).toEqual([]);
    expect(container.querySelector("#word-issue")?.textContent).toContain("Letters only");
  });
});

describe("wordPrompt", () => {
  it("states the card's bounds", () => {
    expect(wordRule(4)).toBe("4 or more letters");
    expect(wordRule(undefined, 4)).toBe("up to 4 letters");
    expect(wordRule(6, 8)).toBe("6 to 8 letters");
    expect(wordRule()).toBe("letters only");
  });

  it("refuses what the server would", () => {
    expect(wordProblem("draw", 5)).toContain("5 or more letters");
    expect(wordProblem("drawing", 5)).toBeUndefined();
    expect(wordProblem("café")).toBeUndefined();
    expect(wordProblem("can't")).toContain("Letters only");
    expect(wordProblem("Guay", 1, 0, ["guay"])).toContain("can't be chosen");
  });
});
