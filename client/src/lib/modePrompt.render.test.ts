// @vitest-environment jsdom
//
// #764: the mode_pick arm of ChoicePromptModal — a modal TRIGGERED
// ability asking its controller which bullet to take as the ability
// is put on the stack (CR 603.3c).
//
// Two things live only in the markup and so need a DOM. One: the
// bullets on the prompt are the ONLY ones offered — the server drops
// a bullet whose clause has no legal target, and mode_indexes is what
// says which ModeSpec index each surviving label belongs to, so a
// picker that answered with the render index would answer the wrong
// question. Two: the repeatable case (CR 700.2d) is a count per
// option, not a toggle, and the answer is a multiset in click order.

import { describe, it, expect, afterEach } from "vitest";

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import type { ActionType, GameView, PendingChoiceView } from "./protocol";
import { barPrimary } from "./test/dockView";
import { render, click, cleanup } from "./test/render.svelte";
import { L } from "./labels";

afterEach(cleanup);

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
        id: "choice-1",
        kind: "mode_pick",
        chooser: "me",
        from_player: "me",
        reason: "Choose one",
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

const optionButtons = (c: HTMLElement): HTMLElement[] =>
  Array.from(c.querySelectorAll(".prompt-options .prompt-opt")) as HTMLElement[];

const text = (c: HTMLElement): string => (c.textContent ?? "").replace(/\s+/g, " ");

const primary = (c: HTMLElement): HTMLButtonElement => barPrimary(c) as HTMLButtonElement;

describe("ChoicePromptModal — mode_pick (#764, CR 603.3c)", () => {
  it("offers only the bullets the server sent, and answers with their ModeSpec index", () => {
    // Glissa Sunslayer with no enchantment and no counter on the
    // board: bullets 0 and 2 survive, bullet 1 does not.
    const { container, sent } = mount({
      mode_options: ["You draw a card and lose 1 life.", "Remove up to three counters."],
      mode_indexes: [0, 2],
      mode_min: 1,
      mode_max: 1,
    });
    const opts = optionButtons(container);
    expect(opts.length).toBe(2);
    expect(opts[1].textContent).toContain("Remove up to three counters.");

    // The submit is dead until a bullet is chosen (min 1).
    expect(primary(container).disabled).toBe(true);
    click(opts[1]);
    expect(primary(container).disabled).toBe(false);
    click(primary(container));

    expect(sent.length).toBe(1);
    expect(sent[0].type).toBe("resolve_choice");
    // 2, not 1: the answer names the ModeSpec index, not the row.
    expect(sent[0].params).toMatchObject({ choice_id: "choice-1", modes: [2] });
  });

  it("a repeatable prompt counts occurrences and keeps click order (CR 700.2d)", () => {
    const { container, sent } = mount({
      reason: "Choose three",
      mode_options: ["Bounce a creature.", "Draw a card."],
      mode_indexes: [0, 1],
      mode_min: 3,
      mode_max: 3,
      mode_repeatable: true,
    });
    const opts = optionButtons(container);
    click(opts[1]);
    click(opts[0]);
    click(opts[1]);
    expect(primary(container).disabled).toBe(false);
    // A fourth click is refused — max 3.
    click(opts[1]);
    click(primary(container));
    expect(sent[0].params).toMatchObject({ modes: [1, 0, 1] });
  });

  it("shows a mode already chosen this turn greyed out, in printed order, and never sends it (ADR 0097)", () => {
    // Gala Greeters' second trigger of the turn: the Treasure is used.
    const { container, sent } = mount({
      reason: "Choose one that hasn't been chosen this turn",
      mode_options: ["Put a +1/+1 counter on this creature.", "You gain 2 life."],
      mode_indexes: [0, 2],
      mode_used_options: ["Create a tapped Treasure token."],
      mode_used_indexes: [1],
      mode_not_chosen: "this_turn",
      mode_min: 1,
      mode_max: 1,
    });
    const opts = optionButtons(container);
    expect(opts.length).toBe(3);
    expect(opts[1].textContent).toContain("Create a tapped Treasure token.");
    expect(opts[1].textContent).toContain("already chosen this turn");
    expect((opts[1] as HTMLButtonElement).disabled).toBe(true);
    click(opts[1]);
    expect(primary(container).disabled).toBe(true);
    click(opts[2]);
    click(primary(container));
    expect(sent[0].params).toMatchObject({ choice_id: "choice-1", modes: [2] });
  });

  it("says a mode with no duration was already chosen, not 'this turn'", () => {
    const { container } = mount({
      mode_options: ["Draw a card."],
      mode_indexes: [1],
      mode_used_options: ["Put two +1/+1 counters on this creature."],
      mode_used_indexes: [0],
      mode_not_chosen: "ever",
      mode_min: 1,
      mode_max: 1,
    });
    const used = optionButtons(container)[0];
    expect(used.textContent).toContain("already chosen");
    expect(used.textContent).not.toContain("this turn");
  });

  it("says the ability is not on the stack until the mode is chosen", () => {
    const { container } = mount({
      mode_options: ["Draw a card."],
      mode_indexes: [0],
      mode_min: 1,
      mode_max: 1,
    });
    const hint = container.querySelector(".prompt-hint")?.textContent ?? "";
    expect(hint).toContain("not on the stack");
  });
});

// #4617: "choose up to X" — the wire leaves a zero mode_min out, and
// mode_max is the X paid for the spell, capped at the bullets offered.
describe("ChoicePromptModal — a choose-up-to mode_pick (#4617, CR 700.2b)", () => {
  // The Ruinous Wrecking Crew cast for X = 2, no token on the board.
  const crew = {
    reason: "Choose up to X (X is 2)",
    mode_options: [
      "Discard a card, then draw a card.",
      "Target opponent loses 2 life.",
      "Each player sacrifices a creature of their choice.",
    ],
    mode_indexes: [0, 1, 3],
    mode_max: 2,
  };

  it("answers no bullet with an empty list, and says that is what it does", () => {
    const { container, sent } = mount(crew);
    const hint = container.querySelector(".prompt-hint")?.textContent ?? "";
    expect(hint).toContain("up to 2, or none");
    const button = primary(container);
    expect(button.disabled).toBe(false);
    expect(button.textContent).toContain("Choose none");
    click(button);
    expect(sent[0].params).toMatchObject({ choice_id: "choice-1", modes: [] });
  });

  it("stops at X bullets", () => {
    const { container, sent } = mount(crew);
    const opts = optionButtons(container);
    click(opts[2]);
    click(opts[0]);
    // A third pick is refused: max 2.
    click(opts[1]);
    expect(primary(container).textContent).toContain("Choose");
    expect(primary(container).textContent).not.toContain("none");
    click(primary(container));
    expect(sent[0].params).toMatchObject({ modes: [3, 0] });
  });

  it("lets a 'choose up to one' bullet be taken back", () => {
    const { container, sent } = mount({
      reason: "Choose up to one",
      mode_options: ["Counter target spell.", "Destroy another target creature."],
      mode_indexes: [0, 1],
      mode_max: 1,
    });
    const opts = optionButtons(container);
    click(opts[1]);
    click(opts[1]);
    expect(primary(container).textContent).toContain("Choose none");
    click(primary(container));
    expect(sent[0].params).toMatchObject({ modes: [] });
  });
});

describe("ChoicePromptModal — an opponent chooses the mode (#5771, CR 700.2e)", () => {
  it("names the spell and its caster when an opponent chooses the mode (#5771, CR 700.2e)", () => {
    // Them is casting Fatal Lore; Me chooses its mode.
    const { container, sent } = mount({
      reason: "Them's Fatal Lore: choose one",
      mode_options: [
        "You draw three cards.",
        "You destroy up to two target creatures that player controls.",
      ],
      mode_indexes: [0, 1],
      mode_min: 1,
      mode_max: 1,
      mode_chosen_for: "them",
      mode_spell_name: "Fatal Lore",
    });
    const group = container.querySelector(".prompt-options") as HTMLElement;
    expect(group.getAttribute("aria-label")).toBe(L.opponentModeChoice("Them", "Fatal Lore"));
    expect(text(container)).toContain("Them is casting Fatal Lore, and you choose its mode");
    expect(text(container)).not.toContain("CR 603.3c");
    const opts = optionButtons(container);
    click(opts[1]);
    click(primary(container));
    expect(sent[0].params).toMatchObject({ choice_id: "choice-1", modes: [1] });
  });

  it("keeps a trigger's own mode prompt unnamed", () => {
    const { container } = mount({
      mode_options: ["Draw a card."],
      mode_indexes: [0],
      mode_min: 1,
      mode_max: 1,
    });
    const group = container.querySelector(".prompt-options") as HTMLElement;
    expect(group.getAttribute("aria-label")).toBeNull();
    expect(text(container)).toContain("CR 603.3c");
  });
});

describe("ChoicePromptModal — a mode_pick with one answer (#6805, CR 700.2)", () => {
  it("answers a choose-one prompt with one choosable bullet without a click", async () => {
    const { sent } = mount({
      reason: "Choose one that hasn't been chosen this turn",
      mode_options: ["Create a 2/2 black Zombie Druid creature token."],
      mode_indexes: [2],
      mode_min: 1,
      mode_max: 1,
    });
    await Promise.resolve();
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-1", modes: [2] } },
    ]);
  });

  it("still asks with two bullets, or with 'choose up to one'", async () => {
    const two = mount({ mode_options: ["a", "b"], mode_indexes: [0, 1], mode_min: 1, mode_max: 1 });
    const upTo = mount({ mode_options: ["a"], mode_indexes: [0], mode_max: 1 });
    await Promise.resolve();
    expect(two.sent).toEqual([]);
    expect(upTo.sent).toEqual([]);
  });
});
