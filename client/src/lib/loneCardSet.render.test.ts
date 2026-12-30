// @vitest-environment jsdom
//
// #9902: ChoicePromptModal sends a discard or edict with one legal set
// without a click, and names what went in the dock's notice store. A
// two-card hand discarding one still asks.

import { describe, it, expect, afterEach } from "vitest";
import { get } from "svelte/store";

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import type { ActionType, CardView, GameView, PendingChoiceView } from "./protocol";
import { render, cleanup } from "./test/render.svelte";
import { loneCardSetNotice } from "./loneCardSet";

afterEach(() => {
  cleanup();
  loneCardSetNotice.set(null);
});

const card = (id: string, name: string): CardView =>
  ({ instance_id: id, name, owner: "me", controller: "me" }) as CardView;

const snapWith = (hand: CardView[], choice: Partial<PendingChoiceView>): GameView =>
  ({
    id: "g",
    state: "active",
    seats: [
      { id: "me", name: "Me", hand: { kind: "hand", count: hand.length, cards: hand } },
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
        kind: "choose_cards",
        chooser: "me",
        from_player: "me",
        count: 1,
        source: "Necrogoyf",
        reason: "Discard a card",
        choose_min: 1,
        choose_max: 1,
        options: hand,
        ...choice,
      },
    ],
  }) as unknown as GameView;

interface Sent {
  type: ActionType;
  params?: unknown;
}

function mount(hand: CardView[], choice: Partial<PendingChoiceView> = {}): Sent[] {
  const sent: Sent[] = [];
  render(
    ChoiceDockHarness as never,
    {
      snap: snapWith(hand, choice),
      viewerID: "me",
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      lastError: null,
    } as never,
  );
  return sent;
}

describe("ChoicePromptModal — a card-set prompt with one answer (#9902)", () => {
  it("discards the only card in hand without a click, and says so", async () => {
    const sent = mount([card("elves", "Llanowar Elves")]);
    await Promise.resolve();
    expect(sent).toEqual([
      { type: "resolve_choice", params: { choice_id: "choice-1", card_ids: ["elves"] } },
    ]);
    expect(get(loneCardSetNotice)?.text).toBe("Necrogoyf: Llanowar Elves, your only choice");
  });

  it("still asks a two-card hand to discard one", async () => {
    const sent = mount([card("elves", "Llanowar Elves"), card("bolt", "Lightning Bolt")]);
    await Promise.resolve();
    expect(sent).toEqual([]);
    expect(get(loneCardSetNotice)).toBeNull();
  });
});
