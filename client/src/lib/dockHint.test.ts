// dockHint.test.ts — ADR 0111 §1: the action dock's "what does next
// do" line. Public state only: the top of the stack and the step.

import { describe, it, expect } from "vitest";

import { passHint, poolLossNote, primaryKind, primaryTitle } from "./dockHint";
import type { CardView, GameView, StackItemView } from "./protocol";

const zone = (kind: string, cards: CardView[] = []) => ({ kind, count: cards.length, cards });

function view(step: string, over: Partial<GameView> = {}): GameView {
  return {
    id: "g",
    state: "active",
    seats: [{ id: "a", name: "Alice", seat: 0 }],
    battlefield: zone("battlefield"),
    stack: zone("stack"),
    exile: zone("exile"),
    stack_items: [],
    pending_triggers: [],
    turn: { number: 2, active_seat: 0, priority_holder: 0, phase: step, step },
    mulligans_open: false,
    ...over,
  } as unknown as GameView;
}

const bolt: CardView = {
  instance_id: "bolt",
  name: "Lightning Bolt",
  owner: "a",
  controller: "a",
  known_by_you: true,
} as CardView;

const boltItem: StackItemView = {
  id: "bolt",
  kind: "spell",
  controller: "a",
  owner: "a",
  source_card_id: "bolt",
};

describe("primaryKind (#3267)", () => {
  const bear = { instance_id: "bear", name: "Bear", attacking_target: "b" } as CardView;

  it("is Pass while the stack holds something, whatever the step", () => {
    const v = view("declare_attackers", {
      stack: zone("stack", [bolt]) as GameView["stack"],
      stack_items: [boltItem],
    });
    expect(primaryKind(v, 3)).toBe("pass");
    expect(primaryKind(view("end", { stack_items: [boltItem] }), 0)).toBe("pass");
  });

  it("is No attacks in declare attackers when creatures could attack and none has", () => {
    expect(primaryKind(view("declare_attackers"), 2)).toBe("noAttacks");
  });

  it("is Next once something attacks, with nothing ready, or outside declare attackers", () => {
    const attacking = view("declare_attackers", {
      battlefield: zone("battlefield", [bear]) as GameView["battlefield"],
    });
    expect(primaryKind(attacking, 2)).toBe("next");
    expect(primaryKind(view("declare_attackers"), 0)).toBe("next");
    expect(primaryKind(view("precombat_main"), 2)).toBe("next");
    expect(primaryKind(null, 2)).toBe("next");
  });

  // #3826: the server's pass_hint, on a "next" only.
  it("is endsTurn or yourTurnNext when the server marks the pass", () => {
    const hinted = (hint: "ends_turn" | "your_turn_next") =>
      view("end", {
        turn: {
          number: 2,
          active_seat: 0,
          priority_holder: 0,
          phase: "end",
          step: "end",
          pass_hint: hint,
        },
      } as Partial<GameView>);
    expect(primaryKind(hinted("ends_turn"), 0)).toBe("endsTurn");
    expect(primaryKind(hinted("your_turn_next"), 0)).toBe("yourTurnNext");
    // Something on the stack is a Pass whatever the hint says.
    const stacked = { ...hinted("ends_turn"), stack_items: [boltItem] } as GameView;
    expect(primaryKind(stacked, 0)).toBe("pass");
    expect(primaryKind(view("end"), 0)).toBe("next");
  });
});

describe("passHint", () => {
  it("says nothing without priority, during mulligans, or with no view", () => {
    expect(passHint(view("upkeep"), false)).toBe("");
    expect(passHint(view("upkeep", { mulligans_open: true }), true)).toBe("");
    expect(passHint(null, true)).toBe("");
  });

  it("names the top of the stack", () => {
    const v = view("precombat_main", {
      stack: zone("stack", [bolt]) as GameView["stack"],
      stack_items: [boltItem],
    });
    expect(passHint(v, true)).toBe("passing lets Lightning Bolt resolve");
  });

  // An activated ability's label is its cost and effect ("Equip {1}"),
  // so the line names it by its source, as the stack lane's summary
  // does; a trigger likewise. Without a nameable source the label is
  // all there is.
  describe("names an ability by its source", () => {
    const clamp = {
      instance_id: "clamp",
      name: "Skullclamp",
      owner: "a",
      controller: "a",
    } as CardView;
    const study = { ...clamp, instance_id: "study", name: "Rhystic Study" } as CardView;
    const onBoard = (item: StackItemView) =>
      view("precombat_main", {
        battlefield: zone("battlefield", [clamp, study]) as GameView["battlefield"],
        stack_items: [item],
      });

    it("an activated ability", () => {
      const equip: StackItemView = {
        id: "s1",
        kind: "activated",
        controller: "a",
        owner: "a",
        source_card_id: "clamp",
        label: "Equip {1}",
      };
      expect(passHint(onBoard(equip), true)).toBe("passing lets Skullclamp's ability resolve");
    });

    it("a triggered ability", () => {
      const draw: StackItemView = {
        id: "s2",
        kind: "triggered",
        controller: "a",
        owner: "a",
        source_card_id: "study",
        label: "Rhystic Study — draw unless caster pays {1}",
      };
      expect(passHint(onBoard(draw), true)).toBe("passing lets Rhystic Study's trigger resolve");
    });

    it("an ability whose source the view cannot name keeps its label", () => {
      // A ninjutsu activated from a hand the viewer cannot see.
      const ninjutsu: StackItemView = {
        id: "s3",
        kind: "activated",
        controller: "a",
        owner: "a",
        source_card_id: "hidden",
        label: "Ninjutsu {1}{U}",
      };
      expect(passHint(onBoard(ninjutsu), true)).toBe("passing lets Ninjutsu {1}{U} resolve");
    });
  });

  it.each([
    ["upkeep", "passing moves to Draw"],
    ["draw", "passing moves to Main 1"],
    ["precombat_main", "passing moves to Begin Combat"],
    ["begin_combat", "passing moves to Declare Attackers"],
    ["declare_blockers", "passing moves to Combat Damage"],
    ["first_strike_damage", "passing moves to Combat Damage"],
    ["combat_damage", "passing moves to End Combat"],
    ["end_combat", "passing moves to Main 2"],
    ["postcombat_main", "passing moves to End"],
    ["end", "passing ends the turn"],
  ])("on an empty stack at %s: %s", (step, want) => {
    expect(passHint(view(step), true)).toBe(want);
  });

  // #3826: in the end step before your own turn, a pass starts it.
  it("says passing starts your turn when the server marks the pass", () => {
    const v = view("end", {
      turn: {
        number: 2,
        active_seat: 1,
        priority_holder: 0,
        phase: "end",
        step: "end",
        pass_hint: "your_turn_next",
      },
    } as Partial<GameView>);
    expect(passHint(v, true)).toBe("passing starts your turn");
  });

  it("skips to end of combat when nothing attacked (CR 508.8)", () => {
    expect(passHint(view("declare_attackers"), true)).toBe("passing moves to End Combat");
    const bear = { instance_id: "bear", name: "Bear", attacking_target: "b" } as CardView;
    const attacking = view("declare_attackers", {
      battlefield: zone("battlefield", [bear]) as GameView["battlefield"],
    });
    expect(passHint(attacking, true)).toBe("passing moves to Declare Blockers");
  });

  // #1501: nobody holds priority while defenders declare blockers, so
  // the line names who the table is waiting on — for every viewer
  // without priority, which in that window is every viewer.
  it("names the defenders still declaring while priority is parked", () => {
    const seats = [
      { id: "a", name: "Alice", seat: 0 },
      { id: "b", name: "Bob", seat: 1 },
      { id: "c", name: "Cara", seat: 2 },
      { id: "d", name: "Dev", seat: 3 },
    ] as unknown as GameView["seats"];
    const parked = (pending: number[]) =>
      view("declare_blockers", {
        seats,
        turn: {
          number: 2,
          active_seat: 0,
          priority_holder: -1,
          phase: "combat",
          step: "declare_blockers",
          block_pending_seats: pending,
        },
      } as unknown as Partial<GameView>);
    expect(passHint(parked([1]), false)).toBe("waiting for Bob to declare blockers");
    expect(passHint(parked([1, 3]), false)).toBe("waiting for Bob and Dev to declare blockers");
    expect(passHint(parked([1, 2, 3]), false)).toBe(
      "waiting for Bob, Cara and Dev to declare blockers",
    );
    // Once the last declaration is in, the active player holds
    // priority again and the line goes back to what `next` does.
    const done = view("declare_blockers", { seats });
    expect(passHint(done, false)).toBe("");
    expect(passHint(done, true)).toBe("passing moves to Combat Damage");
    expect(passHint(parked([]), false)).toBe("");
  });

  it("says nothing on a step with no priority or one it does not know", () => {
    expect(passHint(view("untap"), true)).toBe("");
    expect(passHint(view("cleanup"), true)).toBe("");
    expect(passHint(view("some_future_step"), true)).toBe("");
  });
});

describe("passHint while a commander is being decided (ADR 0115 PR 5)", () => {
  const prompt = (chooser: string, source?: string) =>
    ({
      id: `c-${chooser}`,
      kind: "commander_return",
      chooser,
      source,
      count: 1,
      options: [],
    }) as never;
  const zone = (kind: string, cards: { instance_id: string; name: string }[] = []) => ({
    kind,
    count: cards.length,
    cards,
  });
  const two = [
    { id: "a", name: "Alice", seat: 0, graveyard: zone("graveyard") },
    {
      id: "b",
      name: "bob42",
      display_name: "Bob",
      seat: 1,
      graveyard: zone("graveyard", [{ instance_id: "will", name: "Will Kenrith" }]),
    },
  ] as never;
  const exile = zone("exile", [{ instance_id: "bolt", name: "Lightning Bolt" }]) as never;

  it("names the seat deciding and the card, with or without priority", () => {
    const v = view("precombat_main", { seats: two, pending_choices: [prompt("b", "will")] });
    expect(passHint(v, false)).toBe("Bob is deciding about Will Kenrith");
    expect(passHint(v, true)).toBe("Bob is deciding about Will Kenrith");
  });

  // #10243: an Oathbreaker's signature spell is not "their commander".
  it("names a signature spell in exile the same way", () => {
    const v = view("precombat_main", {
      seats: two,
      exile,
      pending_choices: [prompt("b", "will"), prompt("b", "bolt")],
    });
    expect(passHint(v, false)).toBe("Bob is deciding about Will Kenrith and Lightning Bolt");
  });

  it("says a card going to the command zone when it can't see the card", () => {
    const v = view("precombat_main", { seats: two, pending_choices: [prompt("b")] });
    expect(passHint(v, false)).toBe("Bob is deciding about a card going to the command zone");
  });

  it("names every owner when several are deciding", () => {
    const v = view("precombat_main", { seats: two, pending_choices: [prompt("a"), prompt("b")] });
    expect(passHint(v, false)).toBe(
      "Alice and Bob are deciding about cards going to the command zone",
    );
    const seen = view("precombat_main", {
      seats: two,
      exile,
      pending_choices: [prompt("a", "bolt"), prompt("b", "will")],
    });
    expect(passHint(seen, false)).toBe(
      "Alice and Bob are deciding about Lightning Bolt and Will Kenrith",
    );
  });

  it("goes away with the question", () => {
    const v = view("precombat_main", { seats: two, pending_choices: [] });
    expect(passHint(v, true)).toBe("passing moves to Begin Combat");
  });
});

describe("passHint while an any-player offer is open (ADR 0150 §5)", () => {
  const seats = [
    { id: "a", name: "Alice", seat: 0 },
    { id: "b", name: "Bob", seat: 1 },
  ] as never;
  const link = {
    id: "c1",
    kind: "pay_unless",
    chooser: "a",
    count: 1,
    source: "src",
    pay_cost: "{1}",
    any_player_offer: { controller: "b", order: ["a", "b"] },
  } as never;
  const battlefield = { cards: [{ instance_id: "src", name: "Rhystic Circle" }] } as never;

  it("names who is deciding and whose effect it is", () => {
    const v = view("precombat_main", { seats, battlefield, pending_choices: [link] });
    expect(passHint(v, false)).toBe("Alice is deciding whether to pay {1} (Bob's Rhystic Circle)");
  });
});

describe("passHint while a per-land any-player offer is open (ADR 0187 §8)", () => {
  const seats = [
    { id: "a", name: "Alice", seat: 0 },
    { id: "b", name: "Bob", seat: 1 },
    { id: "c", name: "Carol", seat: 2 },
  ] as never;
  const leg = {
    id: "c1",
    kind: "choose_cards",
    chooser: "c",
    count: 0,
    source: "src",
    any_player_offer: { controller: "b", order: ["a", "b", "c"], declined: ["b"], each_life: 1 },
    earlier_choices: [
      { player_id: "a", card_ids: ["l1", "l2", "l3"] },
      { player_id: "b", card_ids: [] },
    ],
  } as never;
  const battlefield = {
    cards: [
      { instance_id: "src", name: "Cleansing", type_line: "Sorcery" },
      { instance_id: "l1", name: "Forest", type_line: "Basic Land — Forest" },
      { instance_id: "l2", name: "Forest", type_line: "Basic Land — Forest" },
      { instance_id: "l3", name: "Forest", type_line: "Basic Land — Forest" },
    ],
  } as never;

  it("names who is choosing, whose effect it is and the choices so far", () => {
    const v = view("precombat_main", { seats, battlefield, pending_choices: [leg] });
    expect(passHint(v, false)).toBe(
      "Carol is choosing lands to pay 1 life for (Bob's Cleansing). So far: Alice 3, Bob none.",
    );
  });
});

describe("passHint while an assisted cast waits (ADR 0150 §5)", () => {
  const seats = [
    { id: "a", name: "Alice", seat: 0 },
    { id: "b", name: "Bob", seat: 1 },
  ] as never;
  const ask = {
    id: "c1",
    kind: "pay_amount",
    chooser: "b",
    count: 1,
    source: "fan",
    pay_amount: { min: 0, max: 3, unit: "assist", resource: "mana" },
    assist: { caster: "a", spell: "fan", spell_name: "Fan Favorite", generic: 3 },
  } as never;

  it("names the helper, the caster and the spell", () => {
    const v = view("precombat_main", { seats, pending_choices: [ask] });
    expect(passHint(v, true)).toBe("Bob is deciding how much to help pay for Alice's Fan Favorite");
  });
});

describe("passHint while players choose for their triggers in turn order (#7468)", () => {
  it("names whose triggers are being chosen for and whose come after", () => {
    const v = view("precombat_main", {
      seats: [
        { id: "a", name: "Alice", seat: 0 },
        { id: "b", name: "Bob", seat: 1 },
        { id: "c", name: "Carol", seat: 2 },
      ] as GameView["seats"],
      trigger_turns: { choosing: "a", waiting: ["b", "c"] },
    });
    const line = "choosing for Alice's triggers, then Bob's, then Carol's";
    expect(passHint(v, false)).toBe(line);
    expect(passHint(v, true)).toBe(line);
  });
});

describe("passHint with attackers staged (#8790)", () => {
  it("names the step the attack moves to, not end of combat", () => {
    const v = view("declare_attackers");
    expect(passHint(v, true)).toBe("passing moves to End Combat");
    expect(passHint(v, true, 3)).toBe("attacking moves to Declare Blockers");
  });
});

// Master Warcraft: no pass moves the step while its parts are open (#9633).
describe("passHint while another player chooses the attack", () => {
  const at = (over: Record<string, unknown>, turn: Record<string, unknown> = {}) =>
    ({
      state: "active",
      mulligans_open: false,
      seats: [
        { id: "ann", seat: 0, name: "Ann" },
        { id: "bob", seat: 1, name: "Bob" },
      ],
      battlefield: {
        cards: [{ instance_id: "bear", controller: "ann", attacking_target: "bob" }],
      },
      turn: { step: "declare_attackers", active_seat: 0, priority_holder: 0, ...turn },
      ...over,
    }) as unknown as GameView;
  const choosing = {
    player_controls: [{ controller: "bob", controlled: "ann", until: "declarations" }],
  };

  it("finishes the choice of one player's attackers", () => {
    expect(passHint(at(choosing), true)).toBe("passing finishes choosing Ann's attackers");
    expect(passHint(at(choosing), true, 2)).toBe("attacking finishes choosing Ann's attackers");
    for (const kind of ["noAttacks", "next"] as const)
      expect(primaryTitle(kind, at(choosing))).toBe(
        "pass priority — this finishes choosing Ann's attackers",
      );
  });

  it("confirms the attacks, or declines what they cost", () => {
    const targets = { attack_handoff: { stage: "targets", declarer: "bob" } };
    expect(passHint(at(targets), true)).toBe("passing confirms these attacks");
    const taxed = { attack_targets: [{ id: "bob", tax: "{2}" }] };
    expect(passHint(at(targets, taxed), true)).toBe("passing declines the costs");
  });

  it("moves to blocks once the attack is confirmed", () => {
    const chosen = { attack_handoff: { stage: "chosen", declarer: "bob" } };
    expect(passHint(at(chosen), true)).toBe("passing moves to Declare Blockers");
  });

  it("changes nothing for a player choosing their own attack at a table without teams", () => {
    const own = { declaration_controls: [{ declarer: "ann", attackers: true }] };
    expect(passHint(at(own), true)).toBe("passing moves to Declare Blockers");
  });

  it("names a team's declarer's own attackers as theirs", () => {
    const own = { declaration_controls: [{ declarer: "ann", attackers: true }] };
    expect(passHint(at(own, { active_team: 0 }), true)).toBe(
      "passing finishes choosing your attackers",
    );
  });
});

describe("poolLossNote (#9866)", () => {
  const floating = (pool: object[]) =>
    view("precombat_main", {
      seats: [{ id: "a", name: "Alice", seat: 0, mana_pool: pool }],
    } as unknown as Partial<GameView>);

  it("counts the mana an ending step takes away", () => {
    const v = floating([
      { color: "B", count: 3 },
      { color: "R", count: 2, keeps: true },
    ]);
    expect(poolLossNote("next", v, "a")).toBe(" · 3 floating mana empty when the step ends");
    expect(poolLossNote("endsTurn", floating([{ color: "G", count: 1 }]), "a")).toBe(
      " · 1 floating mana empties when the step ends",
    );
  });

  it("is quiet when the press can't end the step, or nothing is lost", () => {
    const v = floating([{ color: "B", count: 3 }]);
    expect(poolLossNote("pass", v, "a")).toBe("");
    expect(poolLossNote("attack", v, "a")).toBe("");
    expect(poolLossNote("next", v, "b")).toBe("");
    expect(poolLossNote("next", v, null)).toBe("");
    expect(poolLossNote("next", floating([{ color: "R", count: 2, keeps: true }]), "a")).toBe("");
    expect(poolLossNote("next", view("precombat_main"), "a")).toBe("");
  });
});
