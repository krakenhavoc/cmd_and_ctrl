import { describe, expect, it } from "vitest";

import type { CardView, PendingChoiceView, PlayerView, StackItemView, ZoneView } from "./protocol";
import { seatColor } from "./colors";
import {
  DEFAULT_STACK_STYLE,
  STACK_STYLES,
  buildStackLane,
  isStackStyle,
  joinPhrases,
  labelEffect,
  oracleEffect,
  stackLaneLive,
  type StackLaneInput,
} from "./stackLane";

// A table of three: the viewer (LUke, seat 0) and two bots.
const ME = "me";
const BOT1 = "bot1";
const BOT2 = "bot2";

const zone = (kind: string, cards: CardView[] = []): ZoneView =>
  ({ kind, count: cards.length, cards }) as ZoneView;

const seat = (id: string, name: string, n: number, graveyard: CardView[] = []): PlayerView =>
  ({ id, name, seat: n, life: 40, graveyard: zone("graveyard", graveyard) }) as PlayerView;

const card = (id: string, name: string, controller: string, extra: Partial<CardView> = {}) =>
  ({
    instance_id: id,
    name,
    owner: controller,
    controller,
    known_by_you: true,
    ...extra,
  }) as CardView;

const spell = (id: string, controller: string, extra: Partial<StackItemView> = {}) =>
  ({
    id,
    kind: "spell",
    controller,
    owner: controller,
    source_card_id: id,
    ...extra,
  }) as StackItemView;

const trigger = (id: string, controller: string, source: string, label: string) =>
  ({
    id,
    kind: "triggered",
    controller,
    owner: controller,
    source_card_id: source,
    label,
  }) as StackItemView;

const bolt = card("bolt", "Lightning Bolt", ME);
const counterspell = card("cs", "Counterspell", BOT2);
const birds = card("birds", "Birds of Paradise", BOT2);
const vivi = card("vivi", "Vivi Ornitier", ME);

const ORACLE: Record<string, string> = {
  "Lightning Bolt": "Lightning Bolt deals 3 damage to any target.",
  Counterspell: "Counter target spell.",
};

function input(extra: Partial<StackLaneInput> = {}): StackLaneInput {
  return {
    stack: zone("stack", [bolt, counterspell]),
    // Wire order is bottom..top: Bolt was cast first, Counterspell on top of it.
    stackItems: [
      spell("bolt", ME, { targets: [{ kind: "card", id: "birds" }] }),
      spell("cs", BOT2, { targets: [{ kind: "card", id: "bolt" }] }),
    ],
    pendingTriggers: [],
    seats: [seat(ME, "LUke", 0), seat(BOT1, "Bot 1", 1), seat(BOT2, "Bot 2", 2)],
    battlefield: zone("battlefield", [birds, vivi]),
    exile: zone("exile"),
    viewerID: ME,
    priorityHolder: ME,
    splitSecondActive: false,
    oracleTextFor: (c) => ORACLE[c.name],
    ...extra,
  };
}

describe("stack lane ordering", () => {
  it("lists the stack top-first, numbered, with only the top marked", () => {
    const m = buildStackLane(input());
    expect(m.stackItems.map((i) => i.name)).toEqual(["Counterspell", "Lightning Bolt"]);
    expect(m.stackItems.map((i) => i.position)).toEqual([1, 2]);
    expect(m.stackItems.map((i) => i.isTop)).toEqual([true, false]);
    expect(m.top?.id).toBe("cs");
    expect(m.live).toBe(true);
  });

  it("puts pending triggers after the stack, never on top, unnumbered", () => {
    const m = buildStackLane(
      input({ pendingTriggers: [trigger("t1", ME, "vivi", "Vivi Ornitier — +1/+1 counter")] }),
    );
    expect(m.items.map((i) => i.kind)).toEqual(["spell", "spell", "pending"]);
    expect(m.pendingTriggers[0]).toMatchObject({
      isTop: false,
      position: null,
      name: "Vivi Ornitier — +1/+1 counter",
    });
    expect(m.top?.id).toBe("cs");
  });

  it("is live on pending triggers alone, and not live when empty", () => {
    const pendingOnly = input({
      stack: zone("stack"),
      stackItems: [],
      pendingTriggers: [trigger("t1", ME, "vivi", "Vivi Ornitier — +1/+1 counter")],
    });
    expect(buildStackLane(pendingOnly).live).toBe(true);
    expect(buildStackLane(pendingOnly).top).toBeNull();
    expect(buildStackLane(input({ stack: zone("stack"), stackItems: [] })).live).toBe(false);
    expect(stackLaneLive([], [])).toBe(false);
    expect(stackLaneLive(undefined, [trigger("t", ME, "vivi", "x")])).toBe(true);
  });
});

describe("stack lane: a team step's trigger names the player it is for (#9448)", () => {
  it("on the stack and while it waits, and not on another trigger", () => {
    const orrery = trigger("t1", ME, "vivi", "Ghirapur Orrery — that player draws three cards");
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [
          { ...orrery, about_player: ME },
          { ...orrery, id: "t2" },
        ],
        pendingTriggers: [{ ...orrery, id: "t3", about_player: ME }],
      }),
    );
    const names = Object.fromEntries(
      [...m.stackItems, ...m.pendingTriggers].map((i) => [i.id, i.name]),
    );
    const mine = input().seats.find((s) => s.id === ME)!.name;
    expect(names.t1).toBe(`${orrery.label} (for ${mine})`);
    expect(names.t3).toBe(`${orrery.label} (for ${mine})`);
    expect(names.t2).toBe(orrery.label);
  });
});

describe("stack lane printed text (#3830)", () => {
  const purphoros =
    "Whenever another creature you control enters, Purphoros deals 2 damage to each opponent.";

  it("draws an ability's printed text, keeps its label as the name and the summary short", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [
          {
            ...trigger("t1", ME, "vivi", "Purphoros, God of the Forge — 2 damage to each opponent"),
            ability_text: purphoros,
          },
        ],
      }),
    );
    const it0 = m.stackItems[0];
    expect(it0.text).toBe(purphoros);
    expect(it0.name).toBe("Purphoros, God of the Forge — 2 damage to each opponent");
    expect(m.summary).toBe("Vivi Ornitier's trigger resolves next — 2 damage to each opponent");
  });

  it("falls back to the label when the server sends no text", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [trigger("t1", ME, "vivi", "Impact Tremors — 1 damage to each opponent")],
        pendingTriggers: [trigger("t2", ME, "vivi", "Vivi Ornitier — +1/+1 counter")],
      }),
    );
    expect(m.stackItems[0].text).toBe("Impact Tremors — 1 damage to each opponent");
    expect(m.pendingTriggers[0].text).toBe("Vivi Ornitier — +1/+1 counter");
  });

  it("never draws text in place of a spell's name", () => {
    const m = buildStackLane(
      input({
        stackItems: [spell("bolt", ME, { ability_text: "not a spell's" }), spell("cs", BOT2)],
      }),
    );
    expect(m.stackItems.map((i) => i.text)).toEqual(["Counterspell", "Lightning Bolt"]);
  });
});

describe("stack lane items", () => {
  it("names an ability by its label verbatim and previews its source permanent", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [trigger("t1", ME, "vivi", "Mulldrifter — draw two cards")],
      }),
    );
    const it0 = m.stackItems[0];
    expect(it0.name).toBe("Mulldrifter — draw two cards");
    expect(it0.kind).toBe("triggered");
    expect(it0.previewCard?.instance_id).toBe("vivi");
    expect(it0.effect).toEqual({ kind: "text", text: "draw two cards" });
    expect(it0.chips.map((c) => c.label)).toEqual(["triggered"]);
  });

  it("carries the caster's seat, name and colour", () => {
    const cs = buildStackLane(input()).top!;
    expect(cs).toMatchObject({ casterSeat: BOT2, casterName: "Bot 2", casterIsViewer: false });
    expect(cs.casterColor).toBe(seatColor(2));
  });

  it("will not preview a card the viewer may not read", () => {
    const hidden = card("bolt", "", ME, { known_by_you: false });
    const m = buildStackLane(input({ stack: zone("stack", [hidden, counterspell]) }));
    expect(m.stackItems[1].previewCard).toBeNull();
    // ADR 0119 §1: nor read out its text.
    expect(m.stackItems[1].cardText).toBeNull();
  });

  it("carries the previewed card's oracle text for the pile's alt (ADR 0119 §1)", () => {
    const m = buildStackLane(input());
    expect(m.stackItems.map((i) => i.cardText)).toEqual([
      "Counter target spell.",
      "Lightning Bolt deals 3 damage to any target.",
    ]);
    expect(buildStackLane(input({ oracleTextFor: undefined })).top?.cardText).toBeNull();
  });

  it("keeps the doubled-trigger label", () => {
    const t = {
      ...trigger("t1", ME, "vivi", "Vivi Ornitier — draw a card"),
      doubled_by: "p",
      doubled_by_name: "Panharmonicon",
    };
    const m = buildStackLane(input({ stackItems: [t] }));
    expect(m.top?.doubledLabel).toBe("additional (Panharmonicon)");
    expect(m.top?.chips.map((c) => c.label)).toContain("additional (Panharmonicon)");
  });

  // #1553: the engine's one counter gate, on the wire as
  // cant_be_countered, shows as a chip the responder can read.
  it("shows a can't-be-countered chip, and only when the wire says so", () => {
    const yes = buildStackLane(
      input({ stackItems: [spell("cav", ME, { cant_be_countered: true })] }),
    );
    const chip = yes.top?.chips.find((c) => c.label === "can't be countered");
    expect(chip?.tone).toBe("flag");
    expect(chip?.title).toMatch(/can't be countered/);

    const no = buildStackLane(input({ stackItems: [spell("bolt", ME, {})] }));
    expect(no.top?.chips.map((c) => c.label)).not.toContain("can't be countered");
  });

  // #2014: "Spells and abilities can't be countered" (Spider-Punk) puts
  // the same chip on an ability, worded for an ability.
  it("shows the can't-be-countered chip on an ability", () => {
    const t = { ...trigger("t1", ME, "rock", "Their Rock — do a thing"), cant_be_countered: true };
    const m = buildStackLane(input({ stackItems: [t] }));
    const chip = m.top?.chips.find((c) => c.label === "can't be countered");
    expect(chip?.tone).toBe("flag");
    expect(chip?.title).toMatch(/this ability can't be countered/);
  });

  // ADR 0107 §5: the spell's own "the damage can't be prevented".
  it("shows a damage-can't-be-prevented chip, and only when the wire says so", () => {
    const yes = buildStackLane(
      input({ stackItems: [spell("combust", ME, { damage_cant_be_prevented: true })] }),
    );
    const chip = yes.top?.chips.find((c) => c.label === "damage can't be prevented");
    expect(chip?.tone).toBe("flag");

    const no = buildStackLane(input({ stackItems: [spell("bolt", ME, {})] }));
    expect(no.top?.chips.map((c) => c.label)).not.toContain("damage can't be prevented");
  });

  // ADR 0104: a spell another player took on the stack says who it was
  // taken from, and the lane's caster is its new controller.
  it("shows a taken-from chip on a stolen spell, and only then", () => {
    const stolen = buildStackLane(
      input({ stackItems: [spell("bolt", BOT1, { default_controller: ME })] }),
    );
    const chip = stolen.top?.chips.find((c) => c.label.startsWith("taken from"));
    expect(chip?.label).toBe("taken from LUke");
    expect(chip?.tone).toBe("flag");
    expect(stolen.top?.casterSeat).toBe(BOT1);

    const plain = buildStackLane(input({ stackItems: [spell("bolt", ME, {})] }));
    expect(plain.top?.chips.some((c) => c.label.startsWith("taken from"))).toBe(false);
  });

  it("names the alternative cost paid in the card's words, not its wire key (tap99)", () => {
    const rift = spell("rift", ME, { alt_cost: "overload", alt_cost_label: "Overload {6}{U}" });
    const granted = spell("rift", ME, {
      alt_cost: "granted-cost",
      alt_cost_label: "Cast without paying its mana cost",
    });
    const chipOf = (it: typeof rift) =>
      buildStackLane(
        input({ stack: zone("stack", [card("rift", "Cyclonic Rift", ME)]), stackItems: [it] }),
      ).top?.chips.find((c) => c.tone === "flag");
    expect(chipOf(rift)?.label).toBe("Overload {6}{U}");
    expect(chipOf(rift)?.title).toBe("cast for an alternative cost: Overload {6}{U}");
    expect(chipOf(granted)?.label).toBe("Cast without paying its mana cost");
    // An item restored from before the label existed still says which.
    expect(chipOf(spell("rift", ME, { alt_cost: "evoke" }))?.label).toBe("evoke");
  });

  it("builds the chips in the order the docked card always drew them", () => {
    const x = spell("bolt", ME, {
      x_value: 3,
      alt_cost: "overload",
      gift_to: BOT1,
      mode_labels: ["Destroy target artifact."],
      split_second: true,
      hold_priority: true,
    });
    const m = buildStackLane(
      input({
        stack: zone("stack", [
          card("bolt", "Lightning Bolt", ME, { auto: true, unimplemented: true }),
        ]),
        stackItems: [x],
      }),
    );
    expect(m.top?.chips.map((c) => [c.label, c.tone])).toEqual([
      ["auto", "flag"],
      ["manual", "manual"],
      ["X = 3", "plain"],
      ["overload", "flag"],
      ["Gift → Bot 1", "flag"],
      ["Destroy target artifact.", "plain"],
      ["split-second", "flag"],
      ["held priority", "flag"],
    ]);
  });
});

// Eminence, Derevi and commander ninjutsu: the source is a commander,
// face up in its command zone, so every player may see it.
describe("an ability from the command zone", () => {
  const derevi = card("derevi", "Derevi, Empyrial Tactician", BOT1);
  const seats = [
    seat(ME, "LUke", 0),
    { ...seat(BOT1, "Bot 1", 1), command: zone("command", [derevi]) } as PlayerView,
  ];
  const label = "{1}{G}{W}{U}: Put Derevi onto the battlefield from the command zone.";
  const ability = { ...trigger("a", BOT1, "derevi", label), kind: "activated" } as StackItemView;

  it("names and draws the commander it came from", () => {
    const [it] = buildStackLane(input({ stackItems: [ability], seats })).stackItems;
    expect(it.sourceName).toBe("Derevi, Empyrial Tactician");
    expect(it.previewCard?.instance_id).toBe("derevi");
  });

  it("says whose ability resolves next", () => {
    const lane = buildStackLane(input({ stackItems: [ability], seats }));
    expect(lane.summary).toContain("Derevi, Empyrial Tactician's ability");
  });
});

describe("stack lane targets", () => {
  it("resolves a permanent, a player, a stack item and a graveyard card", () => {
    const gy = card("gyc", "Sol Ring", BOT1);
    const item = spell("bolt", ME, {
      targets: [
        { kind: "card", id: "birds" },
        { kind: "player", id: BOT1 },
        { kind: "card", id: "cs" },
        { kind: "card", id: "gyc" },
        { kind: "self" },
        { kind: "none" },
      ],
    });
    const m = buildStackLane(
      input({
        stackItems: [item, spell("cs", BOT2)],
        seats: [seat(ME, "LUke", 0), seat(BOT1, "Bot 1", 1, [gy]), seat(BOT2, "Bot 2", 2)],
      }),
    );
    const bolt = m.stackItems.find((i) => i.id === "bolt")!;
    expect(bolt.targets.map((t) => [t.kind, t.id, t.name, t.ownerSeat])).toEqual([
      ["permanent", "birds", "Birds of Paradise", BOT2],
      ["player", BOT1, "Bot 1", BOT1],
      ["stack", "cs", "Counterspell", BOT2],
      ["card", "gyc", "Sol Ring", BOT1],
    ]);
    expect(bolt.targets.find((t) => t.kind === "stack")?.stackPosition).toBe(1);
    // The overlay's old line keeps self / none placeholders verbatim.
    expect(bolt.targetText).toBe(
      "→ Birds of Paradise / Bot 1 / Counterspell / Sol Ring / self / —",
    );
  });

  it("phrases targets from the viewer's side", () => {
    const m = buildStackLane(
      input({
        stackItems: [
          spell("bolt", ME, {
            targets: [
              { kind: "player", id: ME },
              { kind: "card", id: "vivi" },
              { kind: "card", id: "birds" },
            ],
          }),
        ],
      }),
    );
    expect(m.top?.targets.map((t) => t.phrase)).toEqual([
      "you",
      "your Vivi Ornitier",
      "Bot 2's Birds of Paradise",
    ]);
    expect(m.top?.targets.map((t) => t.isViewers)).toEqual([true, true, false]);
  });

  it("says no 'your' to a spectator", () => {
    const m = buildStackLane(input({ viewerID: null }));
    expect(m.top?.targets[0].phrase).toBe("LUke's Lightning Bolt");
    expect(m.priority.viewerHolds).toBe(false);
  });

  it("records which items target an item", () => {
    const m = buildStackLane(input());
    expect(m.stackItems.find((i) => i.id === "bolt")?.targetedBy).toEqual(["cs"]);
    expect(m.top?.targetedBy).toEqual([]);
  });
});

describe("stack lane summary", () => {
  it("says what a counterspell counters, from the viewer's side", () => {
    expect(buildStackLane(input()).summary).toBe(
      "Counterspell resolves next and counters your Lightning Bolt",
    );
  });

  it("says how much damage goes where", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack", [bolt]),
        stackItems: [spell("bolt", ME, { targets: [{ kind: "card", id: "birds" }] })],
      }),
    );
    expect(m.summary).toBe("Lightning Bolt resolves next — 3 damage to Bot 2's Birds of Paradise");
  });

  it("reads X off the item for an X damage spell", () => {
    const fb = card("fb", "Blaze", ME);
    const m = buildStackLane(
      input({
        stack: zone("stack", [fb]),
        stackItems: [spell("fb", ME, { x_value: 5, targets: [{ kind: "player", id: BOT1 }] })],
        oracleTextFor: () => "Blaze deals X damage to any target.",
      }),
    );
    expect(m.summary).toBe("Blaze resolves next — 5 damage to Bot 1");
  });

  it("names an ability by its source and states its label's effect", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [trigger("t1", ME, "vivi", "Vivi Ornitier — 1 damage to each opponent")],
      }),
    );
    expect(m.summary).toBe("Vivi Ornitier's trigger resolves next — 1 damage to each opponent");
  });

  // #9269: the announcer's line names the player, the drawn one does not.
  it("says aloud whose item it is, unless it is the viewer's", () => {
    const lane = (item: StackItemView, viewerID: string | null = ME) =>
      buildStackLane(input({ stack: zone("stack", [bolt]), stackItems: [item], viewerID }));
    const theirs = lane(spell("bolt", BOT1));
    expect(theirs.spoken).toBe("Bot 1's Lightning Bolt resolves next — 3 damage");
    expect(theirs.summary).toBe("Lightning Bolt resolves next — 3 damage");
    const ability = lane(trigger("t1", BOT1, "vivi", "Vivi Ornitier — draw a card"));
    expect(ability.spoken).toBe("Bot 1's Vivi Ornitier trigger resolves next — draw a card");
    const yours = lane(spell("bolt", ME));
    expect(yours.spoken).toBe(yours.summary);
    // A spectator has no item of their own.
    expect(lane(spell("bolt", ME), null).spoken).toMatch(/^\S.*'s? Lightning Bolt resolves next/);
  });

  it("keeps the spoken line's key when only the effect text arrives", () => {
    const at = (id: string, text?: string) =>
      buildStackLane(
        input({
          stack: zone("stack", [bolt]),
          stackItems: [spell("bolt", BOT1, { targets: [{ kind: "card", id }] })],
          oracleTextFor: () => text,
        }),
      );
    const bare = at("birds");
    const full = at("birds", "Lightning Bolt deals 3 damage to any target.");
    expect(full.spoken).not.toBe(bare.spoken);
    expect(full.spokenKey).toBe(bare.spokenKey);
    expect(at("vivi").spokenKey).not.toBe(bare.spokenKey);
  });

  it("falls back to '<name> resolves next' when nothing can be said honestly", () => {
    const m = buildStackLane(input({ oracleTextFor: undefined, stackItems: [spell("bolt", ME)] }));
    expect(m.summary).toBe("Lightning Bolt resolves next");
  });

  it("still names the target when the effect is unknown", () => {
    const m = buildStackLane(input({ oracleTextFor: undefined }));
    expect(m.summary).toBe("Counterspell resolves next, targeting your Lightning Bolt");
  });

  it("describes pending triggers when the stack is empty", () => {
    const one = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [],
        pendingTriggers: [trigger("t1", ME, "vivi", "Vivi Ornitier — draw a card")],
      }),
    );
    expect(one.summary).toBe("Vivi Ornitier — draw a card is waiting to go on the stack");
    const none = buildStackLane(input({ stack: zone("stack"), stackItems: [] }));
    expect(none.summary).toBe("");
  });
});

// #3817: a batch of the same trigger, on the stack or waiting to go on it.
describe("stack lane: a batch of the same trigger (#3817)", () => {
  const artist = (id: string) => card(id, "Blood Artist", ME);
  const drain = (id: string, src: string) => trigger(id, ME, src, "Blood Artist — drain 1");
  const prompt = (id: string, source: string) =>
    ({
      id,
      kind: "pick_target",
      chooser: ME,
      from_player: ME,
      count: 0,
      source,
      reason: "target player",
    }) as PendingChoiceView;

  it("says how many of the same trigger are in a row from the top", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        battlefield: zone("battlefield", [artist("a1"), artist("a2")]),
        // bottom..top: a Bolt, then three drains on top of it.
        stackItems: [spell("bolt", ME), drain("t1", "a1"), drain("t2", "a2"), drain("t3", "a1")],
      }),
    );
    expect(m.summary).toBe("Blood Artist's trigger resolves next (1 of 3) — drain 1");
  });

  it("counts the triggers still asking for a target, and opens the panel for them", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [],
        battlefield: zone("battlefield", [artist("a1"), artist("a2")]),
        pendingTriggers: [drain("t1", "a1")],
        pendingChoices: [prompt("p1", "a1"), prompt("p2", "a2"), prompt("p3", "a2")],
      }),
    );
    expect(m.live).toBe(true);
    expect(m.waitingLine).toBe("Blood Artist ×4 waiting to go on the stack · 3 need your target");
    // With nothing on the stack, the waiting line is the summary.
    expect(m.summary).toBe(m.waitingLine);
  });

  it("keeps the summary for what resolves next and adds the waiting line beside it", () => {
    const m = buildStackLane(
      input({
        battlefield: zone("battlefield", [birds, vivi, artist("a1"), artist("a2")]),
        pendingChoices: [prompt("p1", "a1"), prompt("p2", "a2")],
      }),
    );
    expect(m.summary).toBe("Counterspell resolves next and counters your Lightning Bolt");
    expect(m.waitingLine).toBe("Blood Artist ×2 waiting to go on the stack · 2 need your target");
  });

  it("opens no panel and adds no line for a lone trigger asking for its target", () => {
    const m = buildStackLane(
      input({
        stack: zone("stack"),
        stackItems: [],
        battlefield: zone("battlefield", [artist("a1")]),
        pendingChoices: [prompt("p1", "a1")],
      }),
    );
    expect(m.live).toBe(false);
    expect(m.waitingLine).toBe("");
  });
});

describe("oracleEffect reads only what the card says", () => {
  it("reads a bare counter and a bare damage sentence", () => {
    expect(oracleEffect("Counter target spell.", "Counterspell")).toEqual({
      kind: "counter",
      text: "counter target spell",
    });
    expect(oracleEffect("Shock deals 2 damage to any target.", "Shock")).toMatchObject({
      kind: "damage",
      amount: "2",
      recipients: "any target",
    });
    expect(
      oracleEffect(
        "This spell can't be countered.\nCounter target noncreature spell.",
        "Dovin's Veto",
      ),
    ).toMatchObject({ kind: "counter" });
  });

  it("refuses a sentence with a rider it would have to drop", () => {
    expect(
      oracleEffect("Counter target spell unless its controller pays {3}.", "Mana Leak"),
    ).toBeNull();
    expect(
      oracleEffect(
        "Counter target noncreature spell. Its controller loses 2 life.",
        "Countersquall",
      ),
    ).toBeNull();
    expect(
      oracleEffect(
        "Lightning Helix deals 3 damage to any target and you gain 3 life.",
        "Lightning Helix",
      ),
    ).toBeNull();
    expect(oracleEffect("Draw two cards.", "Divination")).toBeNull();
    expect(oracleEffect(undefined, "Anything")).toBeNull();
  });

  it("keeps a single recipient list that says 'and each'", () => {
    expect(
      oracleEffect("Earthquake deals X damage to each creature and each player.", "Earthquake", 2),
    ).toMatchObject({ amount: "2", recipients: "each creature and each player" });
  });
});

describe("helpers", () => {
  it("labelEffect takes the half after the dash", () => {
    expect(labelEffect("Mulldrifter — draw two cards")).toBe("draw two cards");
    expect(labelEffect("{T}: Add {G}.")).toBeNull();
    expect(labelEffect(undefined)).toBeNull();
  });

  it("joinPhrases reads as English", () => {
    expect(joinPhrases([])).toBe("");
    expect(joinPhrases(["a"])).toBe("a");
    expect(joinPhrases(["a", "b"])).toBe("a and b");
    expect(joinPhrases(["a", "b", "c"])).toBe("a, b and c");
  });

  it("isStackStyle accepts exactly the five styles, the pile first and default", () => {
    for (const s of ["pile", "compact", "fan", "spotlight", "ribbon"]) {
      expect(isStackStyle(s)).toBe(true);
    }
    expect(STACK_STYLES[0]).toBe("pile");
    expect(DEFAULT_STACK_STYLE).toBe("pile");
    expect(isStackStyle("carousel")).toBe(false);
    expect(isStackStyle(undefined)).toBe(false);
  });

  it("reports who holds priority", () => {
    expect(buildStackLane(input({ priorityHolder: BOT1, considering: true })).priority).toEqual({
      viewerHolds: false,
      holderSeat: BOT1,
      holderName: "Bot 1",
      considering: true,
    });
    expect(buildStackLane(input()).priority.viewerHolds).toBe(true);
  });
});

// #4114: a divided or distributed effect says what each target gets.
describe("stack lane shares of a divided effect (#4114)", () => {
  const dragon = card("dragon", "Armament Dragon", BOT1);
  const elves = card("elves", "Llanowar Elves", BOT1);
  const DIVIDES =
    "When this creature enters, distribute three +1/+1 counters among one, two, or three target creatures you control.";

  function divided(extra: Partial<StackItemView> = {}) {
    const trig = {
      id: "t1",
      kind: "triggered",
      controller: BOT1,
      owner: BOT1,
      source_card_id: "dragon",
      label: "Armament Dragon — distribute three +1/+1 counters",
      ability_text: DIVIDES,
      targets: [
        { kind: "card", id: "elves" },
        { kind: "card", id: "dragon" },
      ],
      distribution: { elves: 2, dragon: 1 },
      ...extra,
    } as StackItemView;
    return buildStackLane(
      input({
        stack: zone("stack", []),
        stackItems: [trig],
        battlefield: zone("battlefield", [dragon, elves]),
      }),
    ).stackItems[0];
  }

  it("puts each target's share in its phrase, counters said as counters", () => {
    const item = divided();
    expect(item.targets.map((t) => [t.name, t.share, t.shareText, t.shareBadge])).toEqual([
      ["Llanowar Elves", 2, "2 counters", "+2"],
      ["Armament Dragon", 1, "1 counter", "+1"],
    ]);
    expect(item.targets.map((t) => t.phrase)).toEqual([
      "Bot 1's Llanowar Elves (2 counters)",
      "Bot 1's Armament Dragon (1 counter)",
    ]);
    // The compact overlay's line says it too.
    expect(item.targetText).toBe("→ Llanowar Elves (2 counters) / Armament Dragon (1 counter)");
  });

  it("says damage for a divided damage spell, to a player or a permanent", () => {
    const fireball = card("fb", "Fireball", ME);
    const m = buildStackLane(
      input({
        stack: zone("stack", [fireball]),
        stackItems: [
          spell("fb", ME, {
            targets: [
              { kind: "card", id: "birds" },
              { kind: "player", id: BOT1 },
            ],
            distribution: { birds: 1, [BOT1]: 4 },
          }),
        ],
        oracleTextFor: () =>
          "Fireball deals X damage divided as you choose among any number of targets.",
      }),
    );
    const t = m.stackItems[0].targets;
    expect(t.map((x) => [x.kind, x.shareText, x.shareBadge])).toEqual([
      ["permanent", "1 damage", "1 dmg"],
      ["player", "4 damage", "4 dmg"],
    ]);
  });

  it("leaves a plain item's targets exactly as they were", () => {
    const m = buildStackLane(input());
    for (const it of m.stackItems) {
      for (const t of it.targets) {
        expect([t.share, t.shareText, t.shareBadge]).toEqual([null, null, null]);
        expect(t.phrase).not.toMatch(/\(/);
      }
    }
  });

  it("shows a bare number when the text names no unit", () => {
    const item = divided({ ability_text: "Divide it as you choose among target creatures." });
    expect(item.targets.map((t) => t.shareText)).toEqual(["2", "1"]);
  });
});

// #8818: a face-up plane is in no zone of the view.
describe("a plane's ability", () => {
  it("draws and previews the plane", () => {
    const plane = card("p1", "Two Streams Facility", "a", { layout: "planar" });
    const item = trigger("t1", "a", "p1", "When you planeswalk to this plane");
    const row = buildStackLane(input({ stackItems: [item], planes: [plane] })).stackItems[0];
    expect(row.artCard).toBe(plane);
    expect(row.previewCard).toBe(plane);
    expect(row.sourceName).toBe("Two Streams Facility");
  });
});

// #8970: a vanguard, a Rank card and a commander work from the command zone.
describe("an ability from the command zone", () => {
  it("draws and previews its card", () => {
    // The server stamps no known_by_you on these two: they are public.
    const vanguard = card("v1", "Morinfen Avatar", "a", { known_by_you: undefined });
    const rank = card("r1", "Navigator (Rank)", "a", {
      layout: "planar",
      known_by_you: undefined,
    });
    const commander = card("c1", "Edgar Markov", "a");
    const alice = {
      ...seat("a", "Alice", 0),
      vanguard: { card: vanguard, hand_modifier: 1, life_modifier: 13 },
      rank,
      command: { kind: "command", count: 1, cards: [commander] },
    } as PlayerView;
    const rows = buildStackLane(
      input({
        seats: [alice],
        stackItems: [
          trigger("t1", "a", "v1", "Morinfen Avatar — lose 1 life"),
          trigger("t2", "a", "r1", "Navigator — draw"),
          trigger("t3", "a", "c1", "Edgar Markov — a Vampire"),
        ],
      }),
    ).stackItems;
    expect(rows.map((r) => r.previewCard?.name)).toEqual([
      "Edgar Markov",
      "Navigator (Rank)",
      "Morinfen Avatar",
    ]);
  });
});

// #8976: the planeswalking ability has no source (CR 901.8).
describe("an ability the game makes", () => {
  const NIL = "00000000-0000-0000-0000-000000000000";
  // The server stamps no known_by_you on a face-up plane.
  const plane = card("p1", "Two Streams Facility", "a", {
    layout: "planar",
    known_by_you: undefined,
  });

  it("shows the plane being left for the planeswalking ability", () => {
    const item = trigger("t1", "a", NIL, "planeswalking ability — Alice planeswalks");
    const row = buildStackLane(input({ stackItems: [item], planes: [plane] })).stackItems[0];
    expect(row.artCard?.instance_id).toBe("p1");
    expect(row.previewCard?.instance_id).toBe("p1");
    expect(row.sourceName).toBe("planeswalking ability");
  });

  it("claims no card for any other", () => {
    const item = trigger("t1", "a", NIL, "the monarch — draw a card");
    const row = buildStackLane(input({ stackItems: [item], planes: [plane] })).stackItems[0];
    expect(row.artCard).toBeNull();
    // Nor for a plane's own ability labelled alike.
    const own = trigger("t2", "a", "gone", "planeswalking ability — a plane's");
    expect(
      buildStackLane(input({ stackItems: [own], planes: [plane] })).stackItems[0].artCard,
    ).toBeNull();
  });
});
