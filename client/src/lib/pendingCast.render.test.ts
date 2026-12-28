// @vitest-environment jsdom
//
// pendingCast.render.test.ts: the real Board and dock, with something half
// announced while the table goes on. #9498: the last press while the table is
// not live keeps it. #9500: a pick that is gone drops out. #9503: a card that
// is no longer there closes it. The pure half is pendingAnnouncement.test.ts.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";

vi.mock("./sounds", () => ({ play: () => {}, arm: () => {}, preload: () => {} }));

import ActionDock from "./components/board/ActionDock.svelte";
import Board from "./components/board/Board.svelte";
import { _resetForTests as resetDock, pushDockRequest } from "./dock";
import { L } from "./labels";
import type { ActionType, CardView, GameView, PlayerView } from "./protocol";
import { back, begin, cancel, confirm, pickPlayer, targeting } from "./targeting";
import { targetingRequest } from "./targetingDock";
import { barButton, barPrimary, dockTestView, nameOf, sheetPanel } from "./test/dockView";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  // jsdom has no Web Animations, and a card that comes or goes slides.
  const proto = Element.prototype as unknown as Record<string, unknown>;
  proto.animate ??= () => ({ onfinish: null, oncancel: null, cancel() {} });
});
afterEach(() => {
  cleanup();
  targeting.set(null);
  resetDock();
});

const bear = (id: string, name: string, owner = "opp"): CardView =>
  ({
    instance_id: id,
    name,
    owner,
    controller: owner,
    known_by_you: true,
    type_line: "Creature — Bear",
    power: 2,
    toughness: 2,
  }) as unknown as CardView;
const spell = (over: object = {}): CardView =>
  ({
    instance_id: "spell",
    name: "Fan the Flames",
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Sorcery",
    ...over,
  }) as unknown as CardView;

interface Table {
  hand?: CardView[];
  battlefield?: CardView[];
  graveyard?: CardView[];
  oppLeft?: boolean;
  choices?: object[];
}
function viewOf(t: Table): GameView {
  const zone = (kind: string, cards: CardView[] = []) => ({ kind, count: cards.length, cards });
  const v = dockTestView({
    battlefield: zone("battlefield", t.battlefield) as GameView["battlefield"],
  });
  const seats = v.seats.map((s): PlayerView => {
    if (s.id === "opp") return { ...s, eliminated: t.oppLeft };
    return {
      ...s,
      hand: { ...s.hand, ...zone("hand", t.hand) },
      graveyard: { ...s.graveyard, ...zone("graveyard", t.graveyard) },
    };
  });
  return { ...v, seats, pending_choices: (t.choices ?? []) as never };
}

function mount(start: Table) {
  let view = viewOf(start);
  const sent: { type: ActionType; params?: unknown }[] = [];
  const notSent = vi.fn();
  const board = render(
    Board as never,
    {
      view,
      viewerID: "me",
      isAdmin: false,
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      onNotSent: notSent,
      disabled: false,
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
  const dock = render(
    ActionDock as never,
    {
      view,
      viewerHasPriority: true,
      viewerIsActive: true,
      autopassEnabled: false,
      onPassPriority: () => {},
      onPassTurn: () => {},
      onToggleAutopass: () => {},
      onSize: () => {},
    } as never,
  );
  // Game.svelte's half: the dock's targeting request, built from each state.
  let request: { close(): void } | null = null;
  const targets = () => {
    request?.close();
    request = null;
    const t = get(targeting);
    if (t) {
      request = pushDockRequest(
        targetingRequest(t, view, {
          onDone: confirm,
          onCancel: cancel,
          onBack: back,
          onPlayer: pickPlayer,
        }),
      );
    }
    flushSync();
  };
  return {
    sent,
    notSent,
    targets,
    frame(t: Table) {
      view = viewOf(t);
      board.setProps({ view } as never);
      dock.setProps({ view } as never);
      flushSync();
    },
    live(on: boolean) {
      board.setProps({ disabled: !on } as never);
      flushSync();
    },
    closed: () => board.container.querySelector(".closed-notice")?.textContent ?? null,
    pickPermanent(name: string) {
      targets();
      const el = [...board.container.querySelectorAll<HTMLElement>("button, [role=button]")].find(
        (b) => nameOf(b).includes(name),
      );
      click(el!);
      targets();
    },
    pickPlayer(name: string) {
      targets();
      click([...document.querySelectorAll("button")].find((b) => nameOf(b) === `Target ${name}`)!);
      targets();
    },
    press(name: string) {
      click(barButton(name)!);
      flushSync();
    },
    row: (name: string) =>
      [...(sheetPanel()?.querySelectorAll<HTMLButtonElement>("button") ?? [])].find((b) =>
        nameOf(b).startsWith(name),
      ),
  };
}

const clause = (over: object = {}) => ({
  players: ["me", "opp"],
  cards: ["ox", "elk"],
  min: 1,
  max: 1,
  label: "any target",
  ...over,
});
const targeted = (...clauses: object[]) =>
  spell({ target_mode: "any", legal_targets: clauses[0], clauses });
const cast = (card: CardView) => {
  begin(card, "any");
  flushSync();
};
const ox = bear("ox", "Ox");
const elk = bear("elk", "Elk");
const cardRef = (id: string) => ({ kind: "card", id });

const SACRIFICE = spell({
  name: "Altar's Reap",
  additional_cost: {
    label: "sacrifice a creature",
    sacrifice_options: { min: 1, max: 1, players: [], cards: ["goat", "cow"] },
  },
});
const goat = bear("goat", "Goat", "me");
const cow = bear("cow", "Cow", "me");

describe("the last press while the table is not live (#9498)", () => {
  it("keeps a target pick waiting, says it was not sent, and sends nothing later", () => {
    const card = targeted(clause());
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    t.live(false);
    t.pickPlayer("Opp");
    expect(t.notSent).toHaveBeenCalledTimes(1);
    expect(get(targeting)).not.toBeNull();

    t.live(true);
    expect(t.sent).toEqual([]);
    expect(get(targeting)).not.toBeNull();
    t.pickPlayer("Opp");
    expect(t.sent).toMatchObject([
      { type: "cast_spell", params: { targets: [{ kind: "player", id: "opp" }] } },
    ]);
    expect(get(targeting)).toBeNull();
  });

  it("keeps several picks for the Done that comes after", () => {
    const card = targeted(clause({ max: 2 }));
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    t.pickPlayer("Me");
    t.live(false);
    t.pickPlayer("Opp");
    click(barPrimary()!);
    expect(t.notSent).toHaveBeenCalledTimes(1);
    expect(get(targeting)?.picked).toHaveLength(2);
    t.live(true);
    t.targets();
    click(barPrimary()!);
    expect(t.sent).toHaveLength(1);
  });

  it("keeps a cost sheet with its pick", () => {
    const t = mount({ hand: [SACRIFICE], battlefield: [goat, cow] });
    t.pickPermanent("Altar's Reap");
    click(t.row("Goat")!);
    flushSync();
    t.live(false);
    click(barPrimary()!);
    expect(t.notSent).toHaveBeenCalledTimes(1);
    expect(t.row("Goat")!.getAttribute("aria-pressed")).toBe("true");
    t.live(true);
    expect(t.sent).toEqual([]);
    click(barPrimary()!);
    expect(t.sent).toMatchObject([{ type: "cast_spell", params: { sacrifice_ids: ["goat"] } }]);
  });

  it("answers nothing for the player while it is down", () => {
    // One legal target, which a live table picks by itself on the next step.
    const card = targeted(clause({ max: 1 }), clause({ players: [], cards: ["ox"] }));
    const t = mount({ hand: [card], battlefield: [ox] });
    cast(card);
    t.live(false);
    t.pickPlayer("Opp");
    expect(get(targeting)?.step).toBe(0);
    expect(t.sent).toEqual([]);
  });
});

describe("a pick that is gone (#9500)", () => {
  it("drops the target that died, says so, and keeps the others", () => {
    const card = targeted(clause({ max: 3 }));
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    targeting.update((s) => ({ ...s!, picked: [cardRef("ox"), cardRef("elk")] as never }));
    flushSync();
    t.frame({ hand: [card], battlefield: [elk], graveyard: [ox] });
    t.targets();
    expect(get(targeting)?.picked).toEqual([cardRef("elk")]);
    expect(document.body.textContent).toContain(L.picksGone("Ox"));
    click(barPrimary()!);
    expect(t.sent).toMatchObject([{ params: { targets: [{ id: "elk" }] } }]);
  });

  it("asks a trimmed choice for no more than the server does", () => {
    const pick = (cards: CardView[], n: number) => ({
      id: "choice",
      kind: "choose_cards",
      chooser: "me",
      reason: "Choose two",
      options: cards,
      choose_min: n,
      choose_max: n,
    });
    const t = mount({ battlefield: [ox, elk], choices: [pick([ox, elk], 2)] });
    expect(get(targeting)).toMatchObject({ choiceID: "choice", min: 2 });
    targeting.update((s) => ({ ...s!, picked: [cardRef("ox"), cardRef("elk")] as never }));
    flushSync();
    t.frame({ battlefield: [elk], choices: [pick([elk], 1)] });
    expect(get(targeting)).toMatchObject({ min: 1, max: 1, picked: [cardRef("elk")] });
    expect(t.sent).toEqual([]);
    t.targets();
    expect(document.body.textContent).toContain(L.picksGone("Ox"));
    click(barPrimary()!);
    expect(t.sent).toMatchObject([
      { type: "resolve_choice", params: { choice_id: "choice", card_ids: ["elk"] } },
    ]);
  });

  it("does not pick the one target left for the player", () => {
    const card = targeted(clause({ players: [] }));
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    t.frame({ hand: [card], battlefield: [elk] });
    expect(get(targeting)?.legal?.cards).toEqual(new Set(["elk"]));
    expect(t.sent).toEqual([]);
  });

  it("takes a division back to its targets when one of them left", () => {
    const card = targeted(clause({ max: 3, divide: { total: 4 } }));
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    targeting.update((s) => ({
      ...s!,
      picked: [{ kind: "player", id: "opp" }, cardRef("elk")] as never,
    }));
    t.targets();
    click(barPrimary()!);
    expect(sheetPanel()?.textContent).toContain("Assign each target");
    t.frame({ hand: [card], battlefield: [ox, elk], oppLeft: true });
    t.targets();
    expect(document.body.textContent).not.toContain("Assign each target");
    expect(get(targeting)?.picked).toEqual([cardRef("elk")]);
    expect(document.body.textContent).toContain(L.picksGone("Opp"));
    expect(t.sent).toEqual([]);
  });

  it("unticks a sacrifice that died and says so in the sheet", () => {
    const t = mount({ hand: [SACRIFICE], battlefield: [goat, cow] });
    t.pickPermanent("Altar's Reap");
    click(t.row("Goat")!);
    t.frame({ hand: [SACRIFICE], battlefield: [cow], graveyard: [goat] });
    expect(sheetPanel()?.textContent).toContain(L.picksGone("Goat"));
    expect(barPrimary()!.disabled).toBe(true);
    click(t.row("Cow")!);
    flushSync();
    expect(sheetPanel()?.textContent).not.toContain(L.picksGone("Goat"));
    click(barPrimary()!);
    expect(t.sent).toMatchObject([{ params: { sacrifice_ids: ["cow"] } }]);
  });

  it("closes the cast when what was already sacrificed for it died", () => {
    const card = { ...SACRIFICE, ...targeted(clause()), name: SACRIFICE.name } as CardView;
    const t = mount({ hand: [card], battlefield: [goat, cow, ox] });
    t.pickPermanent("Altar's Reap");
    click(t.row("Goat")!);
    click(barPrimary()!);
    expect(get(targeting)?.choices?.sacrificeIDs).toEqual(["goat"]);
    t.frame({ hand: [card], battlefield: [cow, ox], graveyard: [goat] });
    expect(get(targeting)).toBeNull();
    expect(t.closed()).toBe(L.pendingPickGone("Goat", "Altar's Reap"));
    expect(t.sent).toEqual([]);
  });
});

describe("a card that is no longer there (#9503)", () => {
  it("closes the targets of a card cast from another tab", () => {
    const card = targeted(clause());
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    t.frame({ battlefield: [ox, elk], graveyard: [card] });
    expect(get(targeting)).toBeNull();
    expect(t.closed()).toBe(L.pendingMoved("Fan the Flames"));
    expect(t.sent).toEqual([]);
  });

  it("closes a cost sheet", () => {
    const t = mount({ hand: [SACRIFICE], battlefield: [goat, cow] });
    t.pickPermanent("Altar's Reap");
    expect(sheetPanel()).not.toBeNull();
    t.frame({ battlefield: [goat, cow], graveyard: [SACRIFICE] });
    expect(sheetPanel()).toBeNull();
    expect(t.closed()).toBe(L.pendingMoved("Altar's Reap"));
  });

  it("leaves a cast alone through frames that change something else", () => {
    const card = targeted(clause());
    const t = mount({ hand: [card], battlefield: [ox, elk] });
    cast(card);
    t.frame({ hand: [card, bear("new", "New", "me")], battlefield: [elk, ox, goat] });
    t.frame({ hand: [card], battlefield: [{ ...ox, controller: "me" }, elk] });
    expect(get(targeting)).not.toBeNull();
    expect(t.closed()).toBeNull();
    t.pickPlayer("Opp");
    expect(t.sent).toHaveLength(1);
  });
});
