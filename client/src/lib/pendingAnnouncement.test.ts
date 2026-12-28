// pendingAnnouncement.test.ts: #9500 and #9503, the pure half. The board's
// half is pendingCast.render.test.ts.

import { describe, expect, it } from "vitest";

import boardSource from "./components/board/Board.svelte?raw";
import { judge, withoutLeftPlayers, type Announcement, type Places } from "./pendingAnnouncement";
import type { CardView, GameView } from "./protocol";
import {
  advance,
  openWalk,
  withDivision,
  type TargetingState,
  type TargetRef,
  type TargetStep,
} from "./targeting";

const card = (id: string, over: Partial<CardView> = {}): CardView =>
  ({ instance_id: id, name: id.toUpperCase(), owner: "me", controller: "me", ...over }) as CardView;

interface Zones {
  battlefield?: CardView[];
  phased?: CardView[];
  stack?: CardView[];
  items?: string[];
  exile?: CardView[];
  hand?: CardView[];
  graveyard?: CardView[];
  command?: CardView[];
  library?: CardView[];
  /** How many cards the library holds; the viewer sees `library` of them. */
  libraryCount?: number;
  oppGraveyard?: CardView[];
  left?: string[];
}

function table(z: Zones): GameView {
  const zone = (kind: string, cards: CardView[] = [], count = cards.length) => ({
    kind,
    count,
    cards,
  });
  const seat = (id: string, own: Zones) => ({
    id,
    name: id === "opp" ? "Bo" : id,
    hand: zone("hand", own.hand),
    graveyard: zone("graveyard", own.graveyard),
    command: zone("command", own.command),
    library: zone("library", own.library, own.libraryCount),
    eliminated: z.left?.includes(id) || undefined,
  });
  return {
    seats: [seat("me", z), seat("opp", { graveyard: z.oppGraveyard })],
    battlefield: zone("battlefield", z.battlefield),
    phased_out: z.phased && zone("phased_out", z.phased),
    stack: zone("stack", z.stack),
    stack_items: z.items?.map((id) => ({ id, kind: "triggered" })),
    exile: zone("exile", z.exile),
  } as unknown as GameView;
}

const target = (id: string, kind: TargetRef["kind"] = "card"): TargetRef => ({ kind, id });
const step = (cards: string[], over: Partial<TargetStep> = {}): TargetStep =>
  ({
    mode: "any",
    legal: { players: new Set(["me", "opp"]), cards: new Set(cards) },
    min: 1,
    max: 1,
    modeIndex: 0,
    slot: 0,
    ...over,
  }) as TargetStep;
const walk = (...steps: TargetStep[]): TargetingState =>
  openWalk(
    card("spell"),
    steps.map((s, slot) => ({ ...s, slot })),
    {},
  );

/** The verdict on the second frame, for something first seen on the first. */
function after(first: Zones, second: Zones, a: Partial<Announcement> = {}) {
  const open: Announcement = { source: "spell", answers: null, ...a };
  const seen: Places = new Map();
  expect(judge(open, seen, table(first)).kind).toBe("keep");
  return judge(open, seen, table(second));
}

describe("the card being cast or activated (#9503)", () => {
  const spell = [card("spell")];

  it.each<[string, Zones, Zones]>([
    ["a hand card cast from another tab", { hand: spell }, { stack: spell }],
    ["a hand card that is discarded", { hand: spell }, { graveyard: spell }],
    ["a hand card shuffled away unseen", { hand: spell }, { libraryCount: 40 }],
    ["a permanent that dies", { battlefield: spell }, { graveyard: spell }],
    ["a token, which is nowhere afterwards", { battlefield: spell }, {}],
    ["an ability of something that left the stack", { stack: spell }, {}],
    ["a commander", { command: spell }, { stack: spell }],
    ["a flashback card", { graveyard: spell }, { exile: spell }],
    ["a card castable from exile", { exile: spell }, { hand: spell }],
    ["a library top", { library: spell, libraryCount: 40 }, { hand: spell }],
  ])("has moved: %s", (_name, first, second) => {
    expect(after(first, second)).toMatchObject({ kind: "moved", from: { name: "SPELL" } });
  });

  it.each<[string, Zones, Zones]>([
    ["nothing changed", { hand: spell }, { hand: spell }],
    ["it phased out", { battlefield: spell }, { phased: spell }],
    [
      "it changed controller",
      { battlefield: spell },
      { battlefield: [card("spell", { controller: "opp" })] },
    ],
    [
      "it can no longer be seen in a pile that is partly hidden",
      { library: spell, libraryCount: 40 },
      { libraryCount: 40 },
    ],
    ["it was never seen", {}, {}],
    ["it is seen for the first time later", {}, { exile: spell }],
  ])("still stands: %s", (_name, first, second) => {
    expect(after(first, second)).toEqual({ kind: "keep", gone: new Set() });
  });
});

describe("what was already chosen to pay (#9500)", () => {
  const first = { hand: [card("spell")], battlefield: [card("goat"), card("cow")] };

  it("a sacrificed creature that died ends it, however deep it is held", () => {
    const answers = { sacrificeIDs: ["cow"], counter: { payments: [{ cardID: "goat" }] } };
    const second = { ...first, battlefield: [card("cow")] };
    expect(after(first, second, { answers })).toEqual({ kind: "pickGone", name: "GOAT" });
    expect(after(first, first, { answers }).kind).toBe("keep");
  });

  it("a player promised the gift who left ends it", () => {
    const answers = { giftOpponent: "opp" };
    expect(after(first, { ...first, left: ["opp"] }, { answers })).toEqual({
      kind: "pickGone",
      name: "Bo",
    });
  });

  it("words that are not ids mean nothing", () => {
    const answers = { altCost: "goatlike", chosenCreatureType: "Goat", fromZone: "hand" };
    expect(after(first, { ...first, battlefield: [] }, { answers }).kind).toBe("keep");
  });

  it("names what a prompt's own list has lost", () => {
    const second = { ...first, battlefield: [card("cow")] };
    expect(after(first, second, { offered: ["goat", "cow"] })).toEqual({
      kind: "keep",
      gone: new Set(["goat"]),
    });
  });
});

describe("targets (#9500)", () => {
  const hand = [card("spell")];
  const first = { hand, battlefield: [card("ox"), card("elk")] };
  const oxDied = { hand, battlefield: [card("elk")], graveyard: [card("ox")] };

  it("a dead target drops out and the other picks stay", () => {
    const t = { ...walk(step(["ox", "elk"], { max: 2 })), picked: [target("ox"), target("elk")] };
    const v = after(first, oxDied, { targeting: t });
    expect(v).toMatchObject({ kind: "targetsGone", names: ["OX"] });
    if (v.kind !== "targetsGone") return;
    expect(v.state.picked).toEqual([target("elk")]);
    expect(v.state.dropped).toEqual(["OX"]);
    expect(v.state.legal?.cards).toEqual(new Set(["elk"]));
  });

  it("a player who left drops out, picked or only offered", () => {
    const t = { ...walk(step([], { max: 2 })), picked: [target("opp", "player")] };
    const v = after(first, { ...first, left: ["opp"] }, { targeting: t });
    expect(v).toMatchObject({ kind: "targetsGone", names: ["Bo"], state: { picked: [] } });
    const open = after(first, { ...first, left: ["opp"] }, { targeting: walk(step([])) });
    expect(open).toMatchObject({ kind: "targetsGone", names: [] });
    if (open.kind === "targetsGone") expect(open.state.dropped).toBeUndefined();
  });

  it.each<[string, Zones, Zones]>([
    [
      "in a graveyard",
      { hand, oppGraveyard: [card("ox")] },
      { hand, oppGraveyard: [card("ox"), card("elk")] },
    ],
    ["an ability on the stack", { hand, items: ["ox"] }, { hand, items: ["ox", "elk"] }],
    ["phased out", first, { hand, battlefield: [card("elk")], phased: [card("ox")] }],
    ["stolen", first, { hand, battlefield: [card("ox", { controller: "opp" }), card("elk")] }],
  ])("a target stays: %s", (_name, a, b) => {
    const t = { ...walk(step(["ox"])), picked: [target("ox")] };
    expect(after(a, b, { targeting: t }).kind).toBe("keep");
  });

  it("an answered ability on the stack that is gone drops out", () => {
    const t = { ...walk(step(["trig"])), picked: [target("trig")] };
    expect(after({ hand, items: ["trig"] }, { hand }, { targeting: t })).toMatchObject({
      kind: "targetsGone",
      names: ["that ability"],
    });
  });

  it("a pick lost from an earlier step reopens it, and the later picks come back", () => {
    let t = walk(step(["ox", "elk"]), step(["ox", "elk"]), step(["ox", "elk"]));
    t = advance({ ...t, picked: [target("ox")] })!;
    t = advance({ ...t, picked: [target("elk")] })!;
    expect(t.step).toBe(2);
    const v = after(first, oxDied, { targeting: t });
    if (v.kind !== "targetsGone") throw new Error(v.kind);
    expect(v.state).toMatchObject({ step: 0, picked: [], done: [], dropped: ["OX"] });

    // Answering the lost step again goes straight back to the third.
    const back = advance({ ...v.state, picked: [target("opp", "player")] })!;
    expect(back.step).toBe(2);
    expect(back.picked).toEqual([]);
    expect(back.dropped).toBeUndefined();
    expect(back.done.map((p) => p.id)).toEqual(["opp", "elk"]);
  });

  it("the reopened walk never finishes by itself", () => {
    let t = walk(step(["ox", "elk"]), step(["ox", "elk"]));
    t = { ...advance({ ...t, picked: [target("ox")] })!, picked: [target("elk")] };
    const v = after(first, oxDied, { targeting: t });
    if (v.kind !== "targetsGone") throw new Error(v.kind);
    const back = advance({ ...v.state, picked: [target("me", "player")] })!;
    expect(back).toMatchObject({ step: 1, picked: [target("elk")] });
  });

  it("the share of a target that is gone goes with it", () => {
    const t = withDivision(
      { ...walk(step(["ox", "elk"], { max: 2 })), picked: [target("ox"), target("elk")] },
      { ox: 1, elk: 3 },
    );
    const v = after(first, oxDied, { targeting: t });
    if (v.kind !== "targetsGone") throw new Error(v.kind);
    expect(v.state.distribution).toEqual({ elk: 3 });
  });
});

describe("withoutLeftPlayers", () => {
  const offered = card("spell", {
    optional_costs: [{ index: 0, key: "gift", opponent_options: ["opp", "x"] }],
    assist: { max: 3, players: ["opp", "x"] },
  } as never);

  it("takes a player who left out of who a cost offers", () => {
    const got = withoutLeftPlayers(offered, table({ left: ["opp"] }).seats);
    expect(got.optional_costs![0].opponent_options).toEqual(["x"]);
    expect(got.assist!.players).toEqual(["x"]);
  });

  it("is the same card while nobody left", () => {
    expect(withoutLeftPlayers(offered, table({}).seats)).toBe(offered);
  });
});

// The board holds each prompt in a variable of its own. A new one that is not
// in both lists would go stale unwatched, and a confirm without the check
// would lose what the player chose while the table is not live (#9498).
describe("every prompt the board keeps", () => {
  const body = (name: string): string => {
    const from = boardSource.indexOf(`  function ${name}(`);
    return boardSource.slice(from, boardSource.indexOf("\n  }\n", from));
  };
  const prompts = [...boardSource.matchAll(/^ {2}let (\w+Prompt(?:Card)?) = \$state/gm)].map(
    (m) => m[1],
  );
  // Asked about the targets of `$targeting`, which is watched itself.
  const overTargets = ["dividePrompt", "keywordDividePrompt"];

  it("is watched, and closed when it is stale", () => {
    expect(prompts.length).toBeGreaterThan(50);
    const watched = body("openPrompt");
    const closed = body("closePrompts");
    const has = (src: string, p: string) => new RegExp(`\\b${p}\\b`).test(src);
    expect(prompts.filter((p) => !overTargets.includes(p) && !has(watched, p))).toEqual([]);
    expect(prompts.filter((p) => !has(closed, p))).toEqual([]);
  });

  it("asks whether the table is live before a confirm closes it", () => {
    const confirms = [...boardSource.matchAll(/^ {2}function (confirm\w+)\(/gm)].map((m) => m[1]);
    expect(confirms.length).toBeGreaterThan(50);
    expect(confirms.filter((f) => !body(f).includes("if (tableNotLive()) return;"))).toEqual([]);
  });
});
