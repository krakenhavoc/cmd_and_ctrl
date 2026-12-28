// targetingDock.test.ts — ADR 0111 Delivery PR 4. What the dock's
// targeting and insufficient-mana requests say and offer. The sentences
// were TargetingBanner's (#1211, #1659), which is gone: the dock's
// question line carries them now.
//
// #1211: the sentence is the only thing that tells a player WHICH half
// of the stack they may click: an ability row and a spell row are drawn
// identically in the stack overlay, and the legal set (which decides
// legality) is invisible until a click is refused. So the three stack
// modes each get their own line, and this is the test that they reach
// it rather than falling through to the "a target" default, which is
// what a mode the switch does not know produces, silently.

import { describe, it, expect, afterEach, vi } from "vitest";
import { get } from "svelte/store";

import {
  begin,
  beginChoice,
  cancel,
  targeting,
  togglePick,
  type TargetingState,
} from "./targeting";
import { insufficientManaRequest, playerRow, targetingRequest } from "./targetingDock";
import { dockKeyAction, takesBar } from "./dock";
import { L } from "./labels";
import type { CardView, GameView, PendingChoiceView, PlayerView } from "./protocol";

afterEach(() => {
  targeting.set(null);
});

const card = (name: string, over: Partial<CardView> = {}): CardView => ({
  instance_id: name.toLowerCase(),
  name,
  owner: "me",
  controller: "me",
  ...over,
});

const handlers = () => ({ onDone: vi.fn(), onCancel: vi.fn() });

function current() {
  return targetingRequest(get(targeting)!, null, handlers());
}
const lineOf = (r: ReturnType<typeof current>) =>
  [r.question, r.detail].filter(Boolean).join(" · ");

describe("the dock's targeting prompt names the stack half it is asking about (#1211)", () => {
  for (const [mode, sentence] of [
    ["stack_spell", "a spell on the stack"],
    ["stack_ability", "an ability on the stack"],
    ["stack_item", "a spell or ability on the stack"],
  ] as const) {
    it(mode, () => {
      begin(card("Stifle"), mode);
      const line = lineOf(current());
      expect(line).toContain(sentence);
      if (mode !== "stack_spell") expect(line).not.toContain("Click a target to target");
      cancel();
    });
  }
});

// #3259: a card in exile lives in a player's exile pile, which the viewer
// has to open, so the sentence says where to look (and is not the "a
// target" a mode the switch does not know falls through to).
describe("the dock's targeting prompt names where an exile pick is made (#3259)", () => {
  it("card_in_exile", () => {
    begin(card("The Darkness Crystal"), "card_in_exile");
    const line = lineOf(current());
    expect(line).toContain("a card in exile");
    expect(line).toContain("exile pile");
    expect(line).not.toContain("Click a target to target");
    cancel();
  });
});

// #1659: the amount being divided is named while the player is still
// picking, not only once DivideDamageModal opens.
describe("#1659 — the dock's targeting prompt shows the divided amount", () => {
  it("a fixed divide names the amount and the target ceiling", () => {
    begin(
      card("Arc Lightning", { legal_targets: { min: 1, max: 3, divide: { total: 3 } } }),
      "any",
    );
    expect(lineOf(current())).toContain("divide 3 among up to 3 targets");
  });

  // #9288: the card's text says what is divided, once it is there.
  it("names what is divided, from the card's text", () => {
    begin(card("Contagion", { legal_targets: { min: 1, max: 2, divide: { total: 2 } } }), "any");
    const text = "Distribute two -2/-1 counters among one or two target creatures.";
    const r = targetingRequest(get(targeting)!, null, { ...handlers(), divideText: text });
    expect(lineOf(r)).toContain("divide 2 -2/-1 counters among up to 2 targets");
  });

  // #8889: Verdurous Gearhulk divides +1/+1 counters, and was said to divide
  // damage. The clause carries only the number.
  it("does not say what is divided without the card's text", () => {
    begin(
      card("Verdurous Gearhulk", { legal_targets: { min: 0, max: 0, divide: { total: 4 } } }),
      "creature",
    );
    const line = lineOf(current());
    expect(line).toContain("divide 4 among any number of targets");
    expect(line).not.toContain("damage");
  });

  it("an X-based divide shows the announced X once it is known", () => {
    begin(
      card("Rolling Thunder", { legal_targets: { min: 0, max: 0, divide: { from_x: true } } }),
      "any",
      { xValue: 5 },
    );
    expect(lineOf(current())).toContain("divide 5 among any number of targets");
  });

  it("an X-based divide falls back to 'X' rather than inventing 0", () => {
    begin(
      card("Rolling Thunder", { legal_targets: { min: 0, max: 0, divide: { from_x: true } } }),
      "any",
    );
    const line = lineOf(current());
    expect(line).toContain("divide X among any number of targets");
    expect(line).not.toContain("divide 0");
  });

  it("a clause with no divide shows nothing about dividing", () => {
    begin(card("Lightning Bolt"), "any");
    expect(lineOf(current())).not.toContain("divide");
  });
});

describe("the targeting request (ADR 0111 §6)", () => {
  it("is the dialog the e2e suite waits on, and a flow that takes the bar", () => {
    begin(card("Lightning Bolt"), "any");
    const r = current();
    expect(r.label).toBe("Select target for Lightning Bolt");
    expect(r.rank).toBe("flow");
    expect(takesBar(r)).toBe(true);
    expect(r.question).toBe("Click a player or creature to target Lightning Bolt");
  });

  it("a single pick has Cancel and no Done: the click on the board commits", () => {
    begin(card("Lightning Bolt"), "any");
    const r = current();
    expect(r.primary).toBeNull();
    expect(r.secondary?.map((a) => a.label)).toEqual(["Cancel"]);
    expect(dockKeyAction(r, "Escape")?.label).toBe("Cancel");
    expect(dockKeyAction(r, "Enter")).toBeNull();
  });

  it("a pick list has Done, disabled until enough are picked, and Enter presses it then", () => {
    begin(card("Arc Lightning", { legal_targets: { min: 1, max: 3 } }), "any");
    let r = current();
    expect(r.primary?.label).toBe("Done");
    expect(r.primary?.disabled).toBe(true);
    expect(r.detail).toContain("0/3 picked");
    expect(dockKeyAction(r, "Enter")).toBeNull();

    targeting.set(togglePick(get(targeting)!, { kind: "player", id: "opp" }));
    const h = handlers();
    r = targetingRequest(get(targeting)!, null, h);
    expect(r.primary?.disabled).toBe(false);
    expect(r.detail).toContain("1/3 picked");
    dockKeyAction(r, "Enter")!.onPress();
    expect(h.onDone).toHaveBeenCalledTimes(1);
    dockKeyAction(r, "Escape")!.onPress();
    expect(h.onCancel).toHaveBeenCalledTimes(1);
  });

  it("a trigger's target is a choice with no Cancel: the trigger needs one", () => {
    const choice = {
      id: "ch",
      kind: "pick_target",
      chooser: "me",
      from_player: "me",
      count: 0,
      reason: "destroy target artifact",
      pick_target: { cards: ["x"], min: 1, max: 1 },
    } as PendingChoiceView;
    beginChoice(choice, card("Reclamation Sage"));
    const r = current();
    expect(r.rank).toBe("choice");
    expect(r.label).toBe("Select target for Reclamation Sage");
    expect(r.question).toContain("Reclamation Sage triggered — click");
    expect(r.secondary).toEqual([]);
    expect(dockKeyAction(r, "Escape")).toBeNull();
  });
});

// #3817: twenty Blood Artists and two deaths are forty target prompts,
// and each one looked exactly like the last, so a player answering the
// third read it as the click not working. The prompt says how many there
// are and which one it is.
describe("a trigger's target prompt among a batch of the same trigger (#3817)", () => {
  const artist = (id: string) => card("Blood Artist", { instance_id: id });
  const prompt = (id: string, source: string) =>
    ({
      id,
      kind: "pick_target",
      chooser: "me",
      from_player: "me",
      count: 0,
      source,
      reason: "target player",
      pick_target: { players: ["me", "bot"], min: 1, max: 1 },
    }) as PendingChoiceView;
  const view = (choices: PendingChoiceView[], answered: string[] = []) =>
    ({
      battlefield: { kind: "battlefield", count: 2, cards: [artist("a1"), artist("a2")] },
      stack: { kind: "stack", count: 0, cards: [] },
      seats: [
        { id: "me", name: "LUke" },
        { id: "bot", name: "Bot 1" },
      ],
      pending_choices: choices,
      pending_triggers: answered.map((src, i) => ({
        id: `t${i}`,
        kind: "triggered",
        controller: "me",
        owner: "me",
        source_card_id: src,
        label: "Blood Artist — drain 1",
      })),
    }) as unknown as GameView;

  it("says how many triggered and which one this is", () => {
    const choices = [prompt("p1", "a1"), prompt("p2", "a2"), prompt("p3", "a1")];
    beginChoice(choices[0], artist("a1"));
    const r = targetingRequest(get(targeting)!, view(choices, ["a2", "a1"]), handlers());
    expect(r.question).toBe("Blood Artist triggered 5 times — click target player");
    expect(r.detail).toMatch(/^trigger 3 of 5 · 2 legal/);
  });

  it("says which player of the team a step's trigger is for (#9448)", () => {
    const choices = [{ ...prompt("p1", "a1"), about_player: "bot" }];
    beginChoice(choices[0], artist("a1"));
    const r = targetingRequest(get(targeting)!, view(choices), handlers());
    expect(r.question).toBe("Blood Artist triggered — for Bot 1, click target player");
  });

  it("says nothing extra for a lone trigger", () => {
    const choices = [prompt("p1", "a1")];
    beginChoice(choices[0], artist("a1"));
    const r = targetingRequest(get(targeting)!, view(choices), handlers());
    expect(r.question).toBe("Blood Artist triggered — click target player");
    expect(r.detail).toBe("2 legal");
  });
});

describe("the insufficient-mana request (S15, ADR 0111 PR 4)", () => {
  it("offers Auto-tap & cast as the primary, Cast anyway and Cancel beside it", () => {
    const h = { onAutoTap: vi.fn(), onCastAnyway: vi.fn(), onCancel: vi.fn() };
    const r = insufficientManaRequest(["{G}", "{1}"], "Llanowar Elves", h);
    expect(r.rank).toBe("flow");
    expect(r.label).toBe("insufficient mana");
    expect(r.question).toBe("Insufficient mana for Llanowar Elves");
    expect(r.detail).toBe("missing {G} {1}");
    expect(r.primary?.label).toBe("Auto-tap & cast");
    expect(r.secondary?.map((a) => a.label)).toEqual(["Cancel", "Cast anyway"]);

    dockKeyAction(r, "Enter")!.onPress();
    expect(h.onAutoTap).toHaveBeenCalledTimes(1);
    dockKeyAction(r, "Escape")!.onPress();
    expect(h.onCancel).toHaveBeenCalledTimes(1);
    // Cast anyway is a click only: no key reaches the override.
    expect(h.onCastAnyway).not.toHaveBeenCalled();
    expect(r.secondary?.find((a) => a.label === "Cast anyway")?.title).toBe(
      "cast it: the mana in your pool pays what it can and you pay the rest on paper; the game log says so",
    );
  });

  // ADR 0118 §1 (amends ADR 0111 PR 4): a clicked cast is auto-tapped
  // under strict, so its refusal means the planner found no plan, and
  // the preview would find none either.
  it("drops Auto-tap & cast after a refused cast that was already auto-tapped", () => {
    const h = { onAutoTap: vi.fn(), onCastAnyway: vi.fn(), onCancel: vi.fn() };
    const r = insufficientManaRequest(["{4}"], "Craw Wurm", h, { autoTapped: true });
    expect(r.label).toBe("insufficient mana");
    expect(r.question).toBe("Insufficient mana for Craw Wurm");
    expect(r.detail).toBe("missing {4}");
    expect(r.primary?.label).toBe("Cancel");
    expect(r.secondary?.map((a) => a.label)).toEqual(["Cast anyway"]);
    expect([r.primary, ...(r.secondary ?? [])].some((a) => a?.label === "Auto-tap & cast")).toBe(
      false,
    );

    // Escape cancels; Enter reaches nothing, and Cast anyway has no key.
    expect(dockKeyAction(r, "Enter")).toBeNull();
    dockKeyAction(r, "Escape")!.onPress();
    expect(h.onCancel).toHaveBeenCalledTimes(1);
    expect(r.secondary?.[0].keyShortcuts).toBeUndefined();
    expect(r.secondary?.[0].title).toBe(
      "cast it: the mana in your pool pays what it can and you pay the rest on paper; the game log says so",
    );
    r.secondary![0].onPress();
    expect(h.onCastAnyway).toHaveBeenCalledTimes(1);
    expect(h.onAutoTap).not.toHaveBeenCalled();
  });

  it("keeps all three buttons when the refused cast was not auto-tapped", () => {
    const h = { onAutoTap: vi.fn(), onCastAnyway: vi.fn(), onCancel: vi.fn() };
    const r = insufficientManaRequest(["{G}"], "Llanowar Elves", h, { autoTapped: false });
    expect(r.primary?.label).toBe("Auto-tap & cast");
    expect(r.secondary?.map((a) => a.label)).toEqual(["Cancel", "Cast anyway"]);
  });
});

// #3860, CR 601.2f: Terror of the Peaks charges life for a spell that
// targets it. The server prices each candidate; the picker says so, and a
// candidate the viewer cannot pay for is off the legal set (a player who
// can't pay can't target it), with the dock saying why.
describe("a spell's target prompt names the life a taxed target costs (#3860)", () => {
  const spell = (over: Partial<NonNullable<CardView["legal_targets"]>> = {}) =>
    card("Lightning Bolt", {
      legal_targets: {
        cards: ["dragon", "bear"],
        min: 1,
        max: 1,
        life_taxes: { dragon: 3 },
        ...over,
      },
    });
  const view = () =>
    ({
      battlefield: {
        kind: "battlefield",
        count: 2,
        cards: [
          card("Terror of the Peaks", { instance_id: "dragon" }),
          card("Bear", { instance_id: "bear" }),
        ],
      },
      stack: { kind: "stack", count: 0, cards: [] },
      seats: [{ id: "me", name: "LUke" }],
      pending_choices: [],
      pending_triggers: [],
    }) as unknown as GameView;

  it("says what naming the Dragon costs, and keeps it targetable", () => {
    begin(spell(), "any");
    const t = get(targeting)!;
    expect(t.legal?.cards.has("dragon")).toBe(true);
    const r = targetingRequest(t, view(), handlers());
    expect(r.detail).toContain("Terror of the Peaks costs 3 life to target");
    expect(r.detail).not.toContain("you can't pay it");
  });

  it("drops a target the viewer cannot pay for and says why", () => {
    begin(spell({ life_taxes_unpayable: ["dragon"] }), "any");
    const t = get(targeting)!;
    expect(t.legal?.cards.has("dragon")).toBe(false);
    expect(t.legal?.cards.has("bear")).toBe(true);
    const r = targetingRequest(t, view(), handlers());
    expect(r.detail).toContain("Terror of the Peaks costs 3 life to target (you can't pay it)");
  });

  it("says nothing when no target is taxed", () => {
    begin(card("Lightning Bolt", { legal_targets: { cards: ["bear"], min: 1, max: 1 } }), "any");
    const r = targetingRequest(get(targeting)!, view(), handlers());
    expect(r.detail ?? "").not.toContain("life to target");
  });
});

// Casualties of War: each chosen mode's target is a step of its own, and
// the step carries the mode's sentence. "click Destroy target land." is not
// one; a clause's plain target still follows "click".
describe("the dock's targeting prompt for a mode's step", () => {
  const step = (label: string) => {
    begin(card("Casualties of War"), "permanent");
    const state = get(targeting)!;
    return targetingRequest(
      { ...state, label, steps: [state.steps[0]!, state.steps[0]!] },
      null,
      handlers(),
    ).question;
  };

  it("reads the mode's sentence as it is", () => {
    expect(step("Destroy target land.")).toBe("Casualties of War — Destroy target land.");
  });

  it("asks for a click on a plain target", () => {
    expect(step("target land")).toBe("Casualties of War — click target land");
  });
});

// #9687: "for each opponent" has a clause for every opponent the largest
// table has. The ones nobody sits at are passed over, and not counted.
describe("the dock's step count leaves out clauses with nothing to pick (#9687)", () => {
  const clause = (...cards: string[]) => ({ cards, min: 0, max: 1, label: "target creature" });
  const open = (...clauses: ReturnType<typeof clause>[]) => {
    begin(card("Shellshock", { legal_targets: clauses[0], clauses }), "creature");
    return lineOf(current());
  };

  it("counts the opponents who have a target", () => {
    expect(open(clause("a"), clause(), clause("b"), clause(), clause())).toContain("step 1 of 2");
    expect(open(clause(), clause("a"), clause("b"), clause())).toContain("step 1 of 2");
  });

  it("says nothing about steps when only one is asked", () => {
    expect(open(clause("a"), clause(), clause())).not.toContain("step ");
  });
});

// #9950: at a Two-Headed Giant table the row of legal players groups each
// team under its lead and shared life (CR 810.9); either player stays a
// separate target.
describe("playerRow at a team table", () => {
  it("leads each team once, its players together in seat order", () => {
    const p = (id: string, n: number, team: number) =>
      ({ id, name: id.toUpperCase(), seat: n, team, life: 30 }) as PlayerView;
    const view = {
      seats: [p("a", 0, 1), p("b", 1, 1), p("c", 2, 2), p("d", 3, 2)],
      teams: [
        { team: 1, players: ["a", "b"], life: 30 },
        { team: 2, players: ["c", "d"], life: 22 },
      ],
    } as unknown as GameView;
    const state = {
      card: { instance_id: "x", name: "Shock" },
      mode: "player",
      legal: { players: new Set(["a", "c", "d"]), cards: new Set<string>() },
      picked: [],
    } as unknown as TargetingState;
    const row = playerRow(state, view, () => {});
    expect(row.map((a) => [a.label, a.groupLead])).toEqual([
      ["A", L.teamLifeLead(1, 30)],
      ["C", L.teamLifeLead(2, 22)],
      ["D", undefined],
    ]);
  });
});
