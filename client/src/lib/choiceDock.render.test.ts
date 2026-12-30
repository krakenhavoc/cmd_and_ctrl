// @vitest-environment jsdom
//
// choiceDock.render.test.ts — ADR 0111 Delivery PR 5 (S56, #1958),
// through the real Game route. The small pending choices left
// ChoicePromptModal for the action dock: the yes/no family, pay_unless
// without picks, coin_call, loop_shortcut, mana_pick, choose_color and
// a short option_pick / entry_controller. So did the open vote (out of
// VotingPanel) and the game-over Back to lobby (out of the strip).
//
// For each: it is drawn in the dock, inside one non-modal dialog named
// as the modal was; its buttons keep their names; it sends the right
// answer; nothing of it is drawn in a modal; and Enter / Escape do not
// answer it (ADR 0111 §1: a yes/no does not take Enter), while the keys
// it had (Y / N, H / T / S, 1-9) still do. The board is a stub that
// renders the strip Game.svelte hands it.

import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";

import {
  PROTOCOL_VERSION,
  type GameView,
  type PendingChoiceView,
  type PlayerView,
} from "./protocol";
import { get } from "svelte/store";
import { session, type Session } from "./session";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { targeting, setConfirmHandler } from "./targeting";
import { defaultSettings, settings } from "./settings";
import { GAME_OVER_GRACE_MS } from "./choiceDock";
import { L } from "./labels";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

vi.mock("./components/board/Board.svelte", async () => ({
  default: (await import("./test/BoardAttentionStub.svelte")).default,
}));

const Game = await import("../routes/Game.svelte").then((m) => m.default);

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

interface SentFrame {
  kind: string;
  id: string;
  payload?: { type?: string; params?: Record<string, unknown> };
}

class FakeSocket {
  static readonly OPEN = 1;
  static last: FakeSocket | null = null;
  readyState = FakeSocket.OPEN;
  sent: SentFrame[] = [];
  private listeners: Record<string, ((ev: unknown) => void)[]> = {};
  constructor(readonly url: string) {
    FakeSocket.last = this;
  }
  addEventListener(type: string, fn: (ev: unknown) => void): void {
    (this.listeners[type] ??= []).push(fn);
  }
  removeEventListener(): void {}
  send(data: string): void {
    this.sent.push(JSON.parse(data));
  }
  close(): void {}
  emit(type: string, ev: unknown): void {
    for (const fn of this.listeners[type] ?? []) fn(ev);
  }
  actionFrames(): SentFrame[] {
    return this.sent.filter((f) => f.kind === "action");
  }
}

const ME = "p-1";
const OPP = "p-2";

const zone = (kind: string, owner?: string, cards: unknown[] = []) => ({
  kind,
  owner,
  count: cards.length,
  cards,
});
const seat = (id: string, name: string, n: number): PlayerView =>
  ({
    id,
    name,
    seat: n,
    life: 40,
    library: zone("library", id),
    hand: zone("hand", id),
    graveyard: zone("graveyard", id),
    command: zone("command", id),
    commander_damage: {},
    life_history: [],
    mana_pool: [],
    hand_kept: true,
    undos_remaining: 1,
  }) as unknown as PlayerView;

// The viewer holds priority on their own main phase, so `next` is live
// until a request takes the bar.
function table(over: Partial<GameView> = {}): GameView {
  return {
    id: "g",
    state: "active",
    seats: [seat(ME, "Me", 0), seat(OPP, "Opp", 1)],
    battlefield: zone("battlefield", undefined, [
      {
        instance_id: "sage",
        name: "Reclamation Sage",
        controller: ME,
        owner: ME,
        type_line: "Creature — Elf Shaman",
      },
    ]),
    stack: zone("stack"),
    exile: zone("exile", undefined, [
      { instance_id: "bolt", name: "Lightning Bolt", owner: ME, controller: ME },
    ]),
    stack_items: [],
    pending_triggers: [],
    pending_choices: [],
    turn: {
      seq: 2,
      number: 2,
      active_seat: 0,
      priority_holder: 0,
      phase: "main1",
      step: "precombat_main",
    },
    mulligans_open: false,
    ...over,
  } as unknown as GameView;
}

function choice(over: Partial<PendingChoiceView>): PendingChoiceView {
  return {
    id: "choice-1",
    kind: "trigger_prompt",
    chooser: ME,
    from_player: ME,
    count: 0,
    options: [],
    ...over,
  } as PendingChoiceView;
}

const withChoice = (c: Partial<PendingChoiceView>, over: Partial<GameView> = {}): GameView =>
  table({ pending_choices: [choice(c)], ...over });

function playerSession(): Session {
  const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
  return {
    token: "tok",
    expiresAt,
    principal: {
      role: "player",
      game_id: "game-1",
      player_id: ME,
      issued_at: new Date().toISOString(),
      expires_at: expiresAt,
    },
    playerID: ME,
    gameID: "game-1",
  } as Session;
}

let realWebSocket: unknown;
let realFetch: unknown;
let seq = 1;

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  realWebSocket = g.WebSocket;
  realFetch = g.fetch;
  g.WebSocket = FakeSocket;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  g.fetch = () => Promise.resolve(new Response("{}", { status: 404 }));
  FakeSocket.last = null;
  settings.set(defaultSettings());
  resetDock();
  resetModals();
  targeting.set(null);
  setConfirmHandler(null);
  vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue(undefined);
  vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => {});
  session.set(playerSession());
});

afterEach(() => {
  cleanup();
  resetModals();
  const g = globalThis as Record<string, unknown>;
  g.WebSocket = realWebSocket;
  g.fetch = realFetch;
  session.set(null);
  vi.restoreAllMocks();
});

function snapshot(game: GameView): void {
  FakeSocket.last!.emit("message", {
    data: JSON.stringify({
      v: PROTOCOL_VERSION,
      kind: "snapshot",
      id: `frame-${seq}`,
      payload: { seq: seq++, game },
    }),
  });
  flushSync();
}

async function mountGame(game: GameView): Promise<HTMLElement> {
  const handle = render(Game as never, { gameID: "game-1" } as never);
  FakeSocket.last!.emit("open", {});
  snapshot(game);
  await new Promise((r) => setTimeout(r, 0));
  flushSync();
  return handle.container;
}

const dockOf = (c: ParentNode) =>
  c.querySelector<HTMLElement>('.play-area > section[aria-label="actions"]')!;
const stripOf = (c: ParentNode) =>
  c.querySelector<HTMLElement>('[role="region"][aria-label="attention"]')!;
function accessibleName(el: Element): string {
  const label = el.getAttribute("aria-label");
  if (label) return label;
  const copy = el.cloneNode(true) as Element;
  copy.querySelectorAll('[aria-hidden="true"]').forEach((n) => n.remove());
  return (copy.textContent ?? "").replace(/\s+/g, " ").trim();
}
const buttons = (root: ParentNode, name: string | RegExp): HTMLButtonElement[] =>
  [...root.querySelectorAll<HTMLButtonElement>("button")].filter((b) =>
    typeof name === "string" ? accessibleName(b) === name : name.test(accessibleName(b)),
  );
const dialogNamed = (root: ParentNode, name: string): HTMLElement | null =>
  [...root.querySelectorAll<HTMLElement>('[role="dialog"]')].find(
    (d) => d.getAttribute("aria-label") === name,
  ) ?? null;
function keydown(key: string, target: EventTarget = window): void {
  target.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
  flushSync();
}
const answers = () =>
  FakeSocket.last!.actionFrames()
    .filter((f) => f.payload?.type === "resolve_choice")
    .map((f) => f.payload?.params);

// The prompt is in the dock, in one dialog of that name, and nowhere
// else: no backdrop, no modal heading, not in the strip.
function expectInDock(c: HTMLElement, name: string): HTMLElement {
  const dock = dockOf(c);
  const dlg = dialogNamed(dock, name);
  expect(dlg, `dialog "${name}" in the dock`).not.toBeNull();
  expect(dlg!.getAttribute("aria-modal")).toBeNull();
  expect(dlg!.dataset.rank).toBe("choice");
  expect(
    [...c.querySelectorAll("[aria-label]")].filter((e) => e.getAttribute("aria-label") === name),
  ).toHaveLength(1);
  expect(c.querySelector(".prompt-backdrop")).toBeNull();
  expect(c.querySelector("#choice-title")).toBeNull();
  expect(stripOf(c).querySelector('[role="dialog"]')).toBeNull();
  return dlg!;
}

describe("the yes/no family, inline in the dock", () => {
  const cases: {
    kind: string;
    over: Partial<PendingChoiceView>;
    name: string;
    yes: string;
    no: string;
  }[] = [
    {
      kind: "trigger_prompt",
      over: {
        reason: "Reclamation Sage — destroy target artifact or enchantment?",
        source: "sage",
      },
      name: "Reclamation Sage — destroy target artifact or enchantment?",
      yes: "Yes",
      no: "No",
    },
    {
      kind: "optional_replacement",
      over: { reason: "Put your commander into the command zone?" },
      name: "Put your commander into the command zone?",
      yes: "Yes",
      no: "No",
    },
    {
      kind: "confirm",
      over: {
        reason: "Sylvan Library — pay 4 life for this card?",
        accept_label: "Pay 4 life",
        decline_label: "Put it back",
      },
      name: "Sylvan Library — pay 4 life for this card?",
      yes: "Pay 4 life",
      no: "Put it back",
    },
    {
      kind: "may_cast",
      over: {
        // #4250: the keyword casts ask a resolution_cast now; the land
        // play is a may_cast that is still asked.
        reason: "Ziatora's Envoy — play Forest?",
        may_cast_keyword: "play_or_hand",
        may_cast_card: "forest",
      },
      name: "Ziatora's Envoy — play Forest?",
      yes: "Play it",
      no: "Put it into your hand",
    },
    {
      kind: "may_cast",
      over: {
        // #6091: Djinn of Wishes' land play, declined to exile.
        reason: "Djinn of Wishes — play Forest?",
        may_cast_keyword: "play_or_exile",
        may_cast_card: "forest",
        accept_label: "Play it",
        decline_label: "Exile it",
      },
      name: "Djinn of Wishes — play Forest?",
      yes: "Play it",
      no: "Exile it",
    },
    {
      kind: "entry_pay_life",
      over: { reason: "Hallowed Fountain — pay 2 life?", pay_cost: "2 life" },
      name: "Hallowed Fountain — pay 2 life?",
      yes: "Pay 2 life",
      no: "Enter tapped",
    },
    {
      kind: "pay_unless",
      over: { reason: "Smothering Tithe — pay {2}?", pay_cost: "{2}" },
      name: "Smothering Tithe — pay {2}?",
      yes: "Pay {2}",
      no: "Don't pay",
    },
  ];

  for (const tc of cases) {
    it(`${tc.kind}: drawn in the dock as "${tc.name}", and answers apply true / false`, async () => {
      const c = await mountGame(withChoice({ kind: tc.kind, ...tc.over }));
      const dlg = expectInDock(c, tc.name);
      expect(dlg.textContent).toContain(tc.name);

      // It takes the bar: the answer in the corner, next and Pass turn
      // gone until it closes. One of each button on the page.
      const yes = buttons(dlg, tc.yes);
      const no = buttons(dlg, tc.no);
      expect(yes).toHaveLength(1);
      expect(no).toHaveLength(1);
      expect(buttons(c, tc.yes)).toHaveLength(1);
      expect(yes[0].classList.contains("primary")).toBe(true);
      expect(yes[0].getAttribute("aria-keyshortcuts")).toBe("Y");
      expect(no[0].getAttribute("aria-keyshortcuts")).toBe("N");
      expect(buttons(c, "Next")).toHaveLength(0);
      expect(buttons(c, "End turn")).toHaveLength(0);

      click(no[0]);
      click(yes[0]);
      expect(answers()).toEqual([
        { choice_id: "choice-1", apply: false },
        { choice_id: "choice-1", apply: true },
      ]);

      // The server drains it: the dialog goes, next comes back.
      snapshot(table());
      expect(dialogNamed(dockOf(c), tc.name)).toBeNull();
      expect(buttons(c, "Next")).toHaveLength(1);
    });
  }

  it("a doubled trigger keeps its note in the dialog's name, as the heading had it", async () => {
    const c = await mountGame(
      withChoice({
        reason: "Reclamation Sage — destroy target artifact or enchantment?",
        doubled_by: "card-x",
        doubled_by_name: "Panharmonicon",
      }),
    );
    const dlg = dockOf(c).querySelector<HTMLElement>('[role="dialog"]')!;
    expect(dlg.getAttribute("aria-label")).toMatch(
      /^Reclamation Sage — destroy target artifact or enchantment\? additional \(Panharmonicon\)$/,
    );
  });

  it("warns when a may trigger has no legal target", async () => {
    const c = await mountGame(
      withChoice({ reason: "Reclamation Sage — destroy?", no_legal_target: true }),
    );
    const hint = expectInDock(c, "Reclamation Sage — destroy?").querySelector(".dock-hint")!;
    expect(hint.classList.contains("warn")).toBe(true);
    expect(hint.textContent).toContain("No legal target");
  });

  it("warns when a may ability's yes would not help (#2731)", async () => {
    const c = await mountGame(
      withChoice({ reason: "Arni Brokenbrow — set its base power?", no_gain: true }),
    );
    const hint = expectInDock(c, "Arni Brokenbrow — set its base power?").querySelector(
      ".dock-hint",
    )!;
    expect(hint.classList.contains("warn")).toBe(true);
    expect(hint.textContent).toContain("wouldn’t help");
  });

  it("is not drawn for a seat that is not the chooser", async () => {
    const c = await mountGame(withChoice({ reason: "Reclamation Sage — destroy?", chooser: OPP }));
    expect(dockOf(c).querySelector('[role="dialog"]')).toBeNull();
    expect(buttons(c, "Yes")).toHaveLength(0);
    expect(buttons(c, "Next")).toHaveLength(1);
  });

  it("pay_unless with card picks is a sheet in the dock, not inline (PR 6)", async () => {
    const c = await mountGame(
      withChoice({
        kind: "pay_unless",
        reason: "Echo — discard a card?",
        pay_cost: "Discard a card",
        pay_cards: { action: "discard", count: 1, options: [] },
      }),
    );
    const dlg = dialogNamed(dockOf(c), "Echo — discard a card?");
    expect(dlg).not.toBeNull();
    expect(dlg!.querySelector(".dock-sheet")).not.toBeNull();
    expect(c.querySelector(".prompt-backdrop")).toBeNull();
  });
});

describe("a trigger_prompt about one card, #4877", () => {
  const hoof = {
    instance_id: "hoof",
    name: "Craterhoof Behemoth",
    owner: "opp",
    controller: "opp",
    type_line: "Creature — Beast",
    zone: "graveyard",
  };
  const reason = "Lazav, Dimir Mastermind — become a copy of that card?";

  it("shows the card the prompt is about", async () => {
    const c = await mountGame(
      withChoice({ kind: "trigger_prompt", reason, subject: hoof as never }),
    );
    const dlg = expectInDock(c, reason);
    const shown = dlg.querySelector(".dock-subject");
    expect(shown, "the subject card in the prompt").not.toBeNull();
    expect(shown!.querySelector("figcaption")?.textContent).toContain("Craterhoof Behemoth");
    expect(shown!.querySelector("img, .card, [aria-label]"), "the card preview").not.toBeNull();
  });

  it("draws the plain yes/no when the prompt names no card", async () => {
    const c = await mountGame(withChoice({ kind: "trigger_prompt", reason }));
    const dlg = expectInDock(c, reason);
    expect(dlg.querySelector(".dock-subject")).toBeNull();
  });
});

describe("commander_return and a commander's replacement, ADR 0115 PR 5", () => {
  const commander = (zoneName: "graveyard" | "battlefield", owner = ME) => ({
    instance_id: "cmdr",
    name: "Kenrith, the Returned King",
    owner,
    controller: owner,
    is_commander: true,
    type_line: "Legendary Creature — Human Noble",
    zone: zoneName,
  });
  const withCommanderInGraveyard = (c: Partial<PendingChoiceView>): GameView => {
    const t = table({ pending_choices: [choice({ kind: "commander_return", ...c })] });
    t.seats[0].graveyard = zone("graveyard", ME, [commander("graveyard")]) as never;
    return t;
  };

  it("shows the commander card in the owner's prompt", async () => {
    const c = await mountGame(
      withCommanderInGraveyard({
        source: "cmdr",
        reason: "Kenrith, the Returned King — put it into the command zone?",
      }),
    );
    const dlg = expectInDock(c, "Kenrith, the Returned King — put it into the command zone?");
    const shown = dlg.querySelector(".dock-commander");
    expect(shown, "the commander card in the prompt").not.toBeNull();
    expect(shown!.textContent).toContain("Kenrith, the Returned King");
  });

  it("shows no card when the prompt names none the viewer can see", async () => {
    const c = await mountGame(
      withCommanderInGraveyard({
        source: "gone",
        reason: "Your commander — put it into the command zone?",
      }),
    );
    const dlg = expectInDock(c, "Your commander — put it into the command zone?");
    expect(dlg.querySelector(".dock-commander")).toBeNull();
  });

  it("shows the commander in a CR 903.9b replacement for a battlefield exit", async () => {
    const t = withChoice({
      kind: "optional_replacement",
      reason: "Send commander to command zone instead?",
      source: "cmdr",
    });
    t.battlefield.cards.push(commander("battlefield") as never);
    const c = await mountGame(t);
    const dlg = expectInDock(c, "Send commander to command zone instead?");
    expect(dlg.querySelector(".dock-commander")?.textContent).toContain(
      "Kenrith, the Returned King",
    );
  });

  it("does not show a card for an optional replacement about a non-commander", async () => {
    const c = await mountGame(
      withChoice({ kind: "optional_replacement", reason: "Unleash?", source: "sage" }),
    );
    expect(dockOf(c).querySelector(".dock-commander")).toBeNull();
  });

  it("tells the other seats who is deciding while the question is open", async () => {
    const t = withChoice({ kind: "commander_return", chooser: OPP, source: "cmdr" });
    const owners = t.seats.find((s) => s.id === OPP)!;
    owners.graveyard = zone("graveyard", OPP, [commander("graveyard", OPP)]) as never;
    const c = await mountGame(t);
    expect(dockOf(c).querySelector('[role="dialog"]')).toBeNull();
    // #10243: it names the card, so it reads right for an Oathbreaker or a
    // signature spell too.
    expect(dockOf(c).querySelector(".pass-hint")?.textContent).toBe(
      "Opp is deciding about Kenrith, the Returned King",
    );
    // It closes with the question.
    snapshot(table());
    expect(dockOf(c).textContent).not.toContain("is deciding");
  });

  it("says nothing of it to the deciding seat beyond the prompt", async () => {
    const c = await mountGame(
      withCommanderInGraveyard({ source: "cmdr", reason: "Kenrith — keep it?" }),
    );
    expect(dockOf(c).querySelector(".pass-hint")).toBeNull();
  });
});

describe("keys for the yes/no family (ADR 0111 §1)", () => {
  const REASON = "Reclamation Sage — destroy target artifact or enchantment?";

  it("Enter and Escape do not answer it; Y and N do", async () => {
    const c = await mountGame(withChoice({ reason: REASON }));
    expectInDock(c, REASON);

    keydown("Enter");
    keydown("Escape");
    expect(answers()).toEqual([]);

    keydown("n");
    expect(answers()).toEqual([{ choice_id: "choice-1", apply: false }]);
    keydown("Y");
    expect(answers()).toEqual([
      { choice_id: "choice-1", apply: false },
      { choice_id: "choice-1", apply: true },
    ]);
  });

  it("moves focus to the question, not to Yes, so a stray Enter accepts nothing", async () => {
    const c = await mountGame(table());
    (document.activeElement as HTMLElement | null)?.blur?.();
    snapshot(withChoice({ reason: REASON }));
    const dlg = expectInDock(c, REASON);
    expect(document.activeElement).toBe(dlg);
    // Enter with focus on the question presses nothing.
    keydown("Enter", dlg);
    expect(answers()).toEqual([]);
  });

  it("the global shortcuts stand down while it is open (it owns Y / N)", async () => {
    const c = await mountGame(withChoice({ reason: REASON }));
    expectInDock(c, REASON);
    // Space is pass priority; it must not pass under an open question.
    keydown(" ");
    expect(FakeSocket.last!.actionFrames().map((f) => f.payload?.type)).not.toContain(
      "pass_priority",
    );
  });
});

// ADR 0188 Decision 12 (#3562): the which-skip question through the
// real route. Its recommended first button takes focus, so Enter takes
// it; Remember this answer sets Always for answer 0.
describe("turn_skip_order, inline in the dock", () => {
  const REASON = 'Your extra turn is skipped either way. Use it to pay off your own "skip"?';
  // The tag is a muted span after the label, part of the name.
  const USE = /^Use my skip \(Magosi, the Waterveil\)\s*Recommended$/;
  const skipChoice = (): Partial<PendingChoiceView> => ({
    kind: "turn_skip_order",
    reason: REASON,
    accept_label: "Use my skip (Magosi, the Waterveil)",
    decline_label: "Let Trouble in Pairs skip it",
    auto_answer_key: "engine|turn_skip_order",
    auto_answer_card: "Magosi, the Waterveil",
    auto_answer_prompt: "Use your own skip on an extra turn another effect would skip?",
  });

  it("focuses Use my skip, and Enter on it answers apply true", async () => {
    const c = await mountGame(table());
    (document.activeElement as HTMLElement | null)?.blur?.();
    snapshot(withChoice(skipChoice()));
    const dlg = expectInDock(c, REASON);
    const use = buttons(dlg, USE);
    expect(use).toHaveLength(1);
    expect(use[0].classList.contains("primary")).toBe(true);
    expect(document.activeElement).toBe(use[0]);
    // Enter elsewhere answers nothing.
    keydown("Enter", dlg);
    expect(answers()).toEqual([]);
    keydown("Enter", use[0]);
    expect(answers()).toEqual([{ choice_id: "choice-1", apply: true }]);
  });

  it("Let X skip it answers apply false, by click and by L", async () => {
    const c = await mountGame(withChoice(skipChoice()));
    const dlg = expectInDock(c, REASON);
    const other = buttons(dlg, "Let Trouble in Pairs skip it");
    expect(other).toHaveLength(1);
    expect(other[0].getAttribute("aria-keyshortcuts")).toBe("L");
    click(other[0]);
    keydown("l");
    keydown("u");
    expect(answers()).toEqual([
      { choice_id: "choice-1", apply: false },
      { choice_id: "choice-1", apply: false },
      { choice_id: "choice-1", apply: true },
    ]);
  });

  it("Remember this answer then Use my skip stores Always for the fixed key", async () => {
    const c = await mountGame(withChoice(skipChoice()));
    const dlg = expectInDock(c, REASON);
    click(buttons(dlg, "Remember this answer")[0]);
    click(buttons(dlg, USE)[0]);
    expect(answers()).toEqual([{ choice_id: "choice-1", apply: true }]);
    const rules = get(settings).gameplay.autoAnswers;
    expect(rules.map((r) => [r.key, r.answer])).toEqual([["engine|turn_skip_order", "always"]]);
  });
});

describe("coin_call, inline", () => {
  it("Heads, Tails and Stop answer it, by click and by H / T / S; Enter does not", async () => {
    const c = await mountGame(
      withChoice({
        kind: "coin_call",
        reason: "Fiery Gambit — call the flip",
        coins: 1,
        wins: 2,
        allow_stop: true,
      }),
    );
    const dlg = expectInDock(c, "Fiery Gambit — call the flip");
    expect(dlg.textContent).toContain("You have won 2 flips so far");
    expect(buttons(dlg, "Tails")[0].classList.contains("primary")).toBe(true);
    click(buttons(dlg, "Heads")[0]);
    click(buttons(dlg, "Stop")[0]);
    keydown("Enter");
    keydown("Escape");
    keydown("t");
    expect(answers()).toEqual([
      { choice_id: "choice-1", call: "heads" },
      { choice_id: "choice-1", call: "stop" },
      { choice_id: "choice-1", call: "tails" },
    ]);
  });

  it("has no Stop unless the effect allows one", async () => {
    const c = await mountGame(withChoice({ kind: "coin_call", reason: "Call it" }));
    const dlg = expectInDock(c, "Call it");
    expect(buttons(dlg, "Stop")).toHaveLength(0);
    keydown("s");
    expect(answers()).toEqual([]);
  });
});

describe("loop_shortcut, inline (CR 732)", () => {
  it("Stop here sends 0; Resolve N more sends the number in the field", async () => {
    const c = await mountGame(
      withChoice({ kind: "loop_shortcut", reason: "Loop detected", loop_count: 4 }),
    );
    const dlg = expectInDock(c, "Loop detected");
    const field = dlg.querySelector<HTMLInputElement>('input[type="number"]')!;
    expect(field).not.toBeNull();
    expect(buttons(dlg, "Resolve 10 more")).toHaveLength(1);

    click(buttons(dlg, "Stop here")[0]);
    field.value = "25";
    field.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    click(buttons(dlg, "Resolve 25 more")[0]);
    expect(answers()).toEqual([
      { choice_id: "choice-1", iterations: 0 },
      { choice_id: "choice-1", iterations: 25 },
    ]);
  });

  it("Enter in the field sends the typed number; Enter and Escape elsewhere do not", async () => {
    const c = await mountGame(withChoice({ kind: "loop_shortcut", reason: "Loop detected" }));
    const dlg = expectInDock(c, "Loop detected");
    keydown("Enter");
    keydown("Escape");
    expect(answers()).toEqual([]);
    const field = dlg.querySelector<HTMLInputElement>('input[type="number"]')!;
    field.value = "3";
    field.dispatchEvent(new Event("input", { bubbles: true }));
    flushSync();
    keydown("Enter", field);
    expect(answers()).toEqual([{ choice_id: "choice-1", iterations: 3 }]);
  });
});

// ADR 0129 §3: energy paid while a spell or ability resolves.
describe("energy payments, inline", () => {
  const withEnergy = (n: number): Partial<GameView> => ({
    seats: [
      { ...(seat(ME, "Me", 0) as unknown as Record<string, unknown>), energy: n },
      seat(OPP, "Opp", 1),
    ] as unknown as PlayerView[],
  });

  it("pay_amount: the stepper opens on the threshold, steps, and Pay sends the amount", async () => {
    const c = await mountGame(
      withChoice(
        {
          kind: "pay_amount",
          reason: "Harnessed Lightning — pay any amount of {E}",
          pay_amount: { min: 0, max: 5, goal: 3, unit: "damage" },
        },
        withEnergy(5),
      ),
    );
    const dlg = expectInDock(c, "Harnessed Lightning — pay any amount of {E}");
    const group = dlg.querySelector('[role="group"][aria-label="energy to pay"]');
    expect(group).not.toBeNull();
    const field = dlg.querySelector<HTMLInputElement>('input[type="number"]')!;
    expect(field.value).toBe("3");
    click(buttons(dlg, "One more energy")[0]);
    click(buttons(dlg, "Pay 4 {E}")[0]);
    click(buttons(dlg, "Pay nothing")[0]);
    // Enter and Escape outside the field answer nothing.
    keydown("Enter");
    keydown("Escape");
    expect(answers()).toEqual([
      { choice_id: "choice-1", amount: 4 },
      { choice_id: "choice-1", amount: 0 },
    ]);
  });

  it("an energy pay_unless greys Pay when the seat is short, and Y does not pay", async () => {
    const c = await mountGame(
      withChoice(
        {
          kind: "pay_unless",
          reason: "Lathnu Hellion — pay {E}{E}?",
          pay_cost: "{E}{E}",
          pay_energy: 2,
        },
        withEnergy(1),
      ),
    );
    const dlg = expectInDock(c, "Lathnu Hellion — pay {E}{E}?");
    const pay = buttons(dlg, "Pay {E}{E}")[0];
    expect(pay.disabled).toBe(true);
    keydown("y");
    keydown("n");
    expect(answers()).toEqual([{ choice_id: "choice-1", apply: false }]);
  });
});

describe("mana_pick and choose_color, inline", () => {
  it("mana_pick: the symbols in the dock, answered by click or 1-9, no bar", async () => {
    const c = await mountGame(
      withChoice({
        kind: "mana_pick",
        reason: "Birds of Paradise — pick a color",
        color_options: ["G", "U", "W"],
      }),
    );
    const dlg = expectInDock(c, "Birds of Paradise — pick a color");
    const symbols = dlg.querySelectorAll<HTMLButtonElement>(".mana-option");
    expect(symbols).toHaveLength(3);
    // No action bar: a symbol is the answer. And not next either.
    expect(dlg.querySelector(".dock-bar")).toBeNull();
    expect(buttons(c, "Next")).toHaveLength(0);
    click(symbols[2]);
    keydown("2");
    keydown("Escape");
    expect(answers()).toEqual([
      { choice_id: "choice-1", color: "W" },
      { choice_id: "choice-1", color: "U" },
    ]);
  });

  it("choose_color: says what the colour is for, and answers with it", async () => {
    const c = await mountGame(
      withChoice({
        kind: "choose_color",
        reason: "Coldsteel Heart — choose a color",
        color_options: ["W", "U", "B", "R", "G"],
        color_purpose: "mana",
      }),
    );
    const dlg = expectInDock(c, "Coldsteel Heart — choose a color");
    expect(dlg.querySelector(".dock-hint")?.textContent?.length).toBeGreaterThan(0);
    click(dlg.querySelectorAll<HTMLButtonElement>(".mana-option")[3]);
    expect(answers()).toEqual([{ choice_id: "choice-1", color: "R" }]);
  });

  it("choose_color with color_multi: toggles, refuses an empty set, sends the set (#6146)", async () => {
    const c = await mountGame(
      withChoice({
        kind: "choose_color",
        reason: "Scuttlemutt — choose one or more colors",
        color_options: ["W", "U", "B", "R", "G"],
        color_purpose: "benefit",
        color_multi: true,
      }),
    );
    const dlg = expectInDock(c, "Scuttlemutt — choose one or more colors");
    const symbols = () => dlg.querySelectorAll<HTMLButtonElement>(".mana-option");
    const choose = () => buttons(dlg, L.chooseColors)[0];
    expect(choose().disabled).toBe(true);
    click(choose());
    expect(answers()).toEqual([]);
    click(symbols()[1]);
    expect(symbols()[1].getAttribute("aria-pressed")).toBe("true");
    expect(answers()).toEqual([]);
    click(symbols()[0]);
    click(symbols()[3]);
    click(symbols()[3]);
    expect(choose().disabled).toBe(false);
    click(choose());
    expect(answers()).toEqual([{ choice_id: "choice-1", color: "UW" }]);
  });
});

describe("option_pick and entry_controller, inline when short", () => {
  it("option_pick: one button per option, answered with its index", async () => {
    const c = await mountGame(
      withChoice({
        kind: "option_pick",
        reason: "Torment of Hailfire — choose one",
        pick_options: [{ label: "Lose 3 life" }, { label: "Discard a card" }],
      }),
    );
    const dlg = expectInDock(c, "Torment of Hailfire — choose one");
    // The caster gets this prompt too (Fact or Fiction asks its own
    // controller for an opponent), so the hint names nobody's spell.
    expect(dlg.textContent).toContain("Every option is one you can take.");
    expect(dlg.textContent).not.toContain("Someone else");
    expect(dlg.querySelector(".dock-row.stack")).not.toBeNull();
    keydown("Enter");
    keydown("Escape");
    click(buttons(dlg, "Discard a card")[0]);
    expect(answers()).toEqual([{ choice_id: "choice-1", option_index: 1 }]);
  });

  it("entry_controller: one button per opponent", async () => {
    const c = await mountGame(
      withChoice({
        kind: "entry_controller",
        reason: "Captive Audience — choose an opponent",
        pick_options: [{ label: "Opp", player: OPP }],
      }),
    );
    const dlg = expectInDock(c, "Captive Audience — choose an opponent");
    click(buttons(dlg, "Opp")[0]);
    expect(answers()).toEqual([{ choice_id: "choice-1", option_index: 0 }]);
  });
});

describe("a refusal of the answer (#624)", () => {
  it("is announced in the dock's prompt area as Not accepted", async () => {
    const c = await mountGame(
      withChoice({ kind: "pay_unless", reason: "Rhystic Study — pay {1}?", pay_cost: "{1}" }),
    );
    const dlg = expectInDock(c, "Rhystic Study — pay {1}?");
    click(buttons(dlg, "Pay {1}")[0]);
    const frame = FakeSocket.last!.actionFrames().at(-1)!;
    FakeSocket.last!.emit("message", {
      data: JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "error",
        id: frame.id,
        payload: { code: "cannot_pay", message: "not enough mana in pool" },
      }),
    });
    flushSync();
    const alert = dlg.querySelector('[role="alert"]');
    expect(alert?.textContent).toContain("Not accepted");
    expect(alert?.textContent).toContain("not enough mana in pool");
    // Still answerable.
    expect(buttons(dlg, "Don't pay")).toHaveLength(1);
    // Announced once: the strip's rejection toast stands down for the
    // error the dock is showing.
    expect(stripOf(c).querySelector('[role="alert"]')).toBeNull();
    expect(c.querySelectorAll('[role="alert"]')).toHaveLength(1);
  });

  it("leaves any other error to the strip", async () => {
    const c = await mountGame(
      withChoice({ kind: "pay_unless", reason: "Rhystic Study — pay {1}?", pay_cost: "{1}" }),
    );
    FakeSocket.last!.emit("message", {
      data: JSON.stringify({
        v: PROTOCOL_VERSION,
        kind: "error",
        id: "some-other-frame",
        payload: { code: "illegal_action", message: "not your priority" },
      }),
    });
    flushSync();
    expect(stripOf(c).querySelector('[role="alert"]')?.textContent).toContain("not your priority");
    expect(dockOf(c).querySelector('[role="alert"]')).toBeNull();
  });

  it("says it was not sent while the table is not live, and stops saying so once it is (#9504)", async () => {
    const c = await mountGame(
      withChoice({ kind: "pay_unless", reason: "Rhystic Study — pay {1}?", pay_cost: "{1}" }),
    );
    const dlg = expectInDock(c, "Rhystic Study — pay {1}?");
    const dead = FakeSocket.last!;
    dead.readyState = 3;
    vi.useFakeTimers();
    try {
      dead.emit("close", { code: 1006, reason: "" });
      flushSync();
      click(buttons(dlg, "Pay {1}")[0]);
      flushSync();
      expect(dlg.querySelector('[role="alert"]')?.textContent).toContain("was not sent");
      vi.advanceTimersByTime(30_000);
      flushSync();
      expect(FakeSocket.last).not.toBe(dead);
      // Still true, so still said.
      expect(dlg.querySelector('[role="alert"]')).not.toBeNull();
      FakeSocket.last!.emit("open", {});
      flushSync();
      expect(dlg.querySelector('[role="alert"]')).toBeNull();
    } finally {
      vi.useRealTimers();
    }
    // Nothing was sent by itself; the question is still there to answer.
    expect(answers()).toEqual([]);
    click(buttons(dlg, "Pay {1}")[0]);
    expect(answers()).toHaveLength(1);
  });
});

describe("the vote, in the dock", () => {
  const vote = {
    id: "v1",
    topic: "Monarchy?",
    options: ["yes", "no"],
    initiator: OPP,
    ballots: { [OPP]: 0 } as Record<string, number>,
  };

  it("draws the options with their tally, keeps next, and casts a ballot", async () => {
    const c = await mountGame(table({ vote }));
    const dlg = dialogNamed(dockOf(c), "open vote")!;
    expect(dlg).not.toBeNull();
    expect(dlg.textContent).toContain("Monarchy?");
    expect(dlg.textContent).toContain("called by Opp");
    // A vote never stops the game: next and Pass turn stay.
    expect(buttons(c, "Next")).toHaveLength(1);
    expect(buttons(c, "End turn")).toHaveLength(1);
    // No floating panel as well.
    expect(c.querySelector(".vote-modal")).toBeNull();

    const yes = buttons(dlg, "yes 1")[0];
    expect(yes).toBeTruthy();
    click(buttons(dlg, "no 0")[0]);
    // The viewer did not call this vote, so there is no "end vote" (#4131).
    expect(buttons(dlg, "end vote")).toHaveLength(0);
    const sent = FakeSocket.last!.actionFrames().map((f) => [f.payload?.type, f.payload?.params]);
    expect(sent).toEqual([["cast_vote", { option: 1 }]]);
  });

  it("gives the vote's initiator an end vote button that ends it (#4131)", async () => {
    const c = await mountGame(table({ vote: { ...vote, initiator: ME, ballots: { [ME]: 0 } } }));
    const dlg = dialogNamed(dockOf(c), "open vote")!;
    click(buttons(dlg, "end vote")[0]);
    const sent = FakeSocket.last!.actionFrames().map((f) => [f.payload?.type, f.payload?.params]);
    expect(sent).toEqual([["end_vote", undefined]]);
  });

  it("marks the viewer's own ballot pressed", async () => {
    const c = await mountGame(table({ vote: { ...vote, ballots: { [ME]: 1 } } }));
    const dlg = dialogNamed(dockOf(c), "open vote")!;
    expect(buttons(dlg, "no 1")[0].getAttribute("aria-pressed")).toBe("true");
    expect(buttons(dlg, "yes 0")[0].getAttribute("aria-pressed")).toBe("false");
  });

  it("gives way to a pending choice, and comes back when it is answered", async () => {
    const c = await mountGame(table({ vote }));
    snapshot(withChoice({ reason: "Reclamation Sage — destroy?" }, { vote }));
    expect(dialogNamed(dockOf(c), "open vote")).toBeNull();
    expectInDock(c, "Reclamation Sage — destroy?");
    snapshot(table({ vote }));
    expect(dialogNamed(dockOf(c), "open vote")).not.toBeNull();
  });
});

describe("game over, in the dock", () => {
  it("Back to lobby is the dock's primary; the banner stays in the strip without it", async () => {
    const c = await mountGame(
      table({
        state: "ended",
        seats: [seat(ME, "Me", 0), { ...seat(OPP, "Opp", 1), eliminated: true } as PlayerView],
      } as Partial<GameView>),
    );
    const dlg = dialogNamed(dockOf(c), "game over")!;
    expect(dlg).not.toBeNull();
    expect(dlg.dataset.rank).toBe("gameOver");
    const back = buttons(dlg, "Back to lobby");
    expect(back).toHaveLength(1);
    expect(back[0].classList.contains("primary")).toBe(true);
    // It takes the bar: no next, no Pass turn.
    expect(buttons(c, "Next")).toHaveLength(0);
    // The banner is still in the strip, without its button.
    const strip = stripOf(c);
    expect(strip.querySelector(".game-end")).not.toBeNull();
    expect(buttons(strip, "Back to lobby")).toHaveLength(0);
    // Enter does not leave the table.
    keydown("Enter");
    expect(location.hash).not.toBe("#/lobby");
    await armGameOver();
    click(buttons(dlg, "Back to lobby")[0]);
    expect(location.hash).toBe("#/lobby");
  });

  // #2919: Back to lobby takes the corner `next` sat in the moment the
  // game ends. A click meant for `next` (the pass that resolved the
  // lethal blow, a double click, a click already on its way) used to land
  // on it and take the player off the table without their choosing.
  it("a click meant for next, as the game ends, does not leave the table", async () => {
    location.hash = "#/games/game-1";
    const c = await mountGame(table());
    const corner = () => dockOf(c).querySelector<HTMLButtonElement>(".dock-btn.primary")!;
    expect(accessibleName(corner())).toMatch(/^Next/);
    expect(corner().disabled).toBe(false);

    snapshot(
      table({
        state: "ended",
        seats: [seat(ME, "Me", 0), { ...seat(OPP, "Opp", 1), eliminated: true } as PlayerView],
      } as Partial<GameView>),
    );
    // The same corner now holds Back to lobby...
    expect(accessibleName(corner())).toBe("Back to lobby");
    expect(corner().disabled).toBe(true);
    // ...and the click that was meant for next does nothing.
    click(corner());
    expect(location.hash).toBe("#/games/game-1");

    // A moment later it is the player's own choice, and it works.
    await armGameOver();
    expect(corner().disabled).toBe(false);
    click(corner());
    expect(location.hash).toBe("#/lobby");
  });
});

// A rematch hands this tab the new table's session while the old board is
// still mounted, one task before the route changes. The old table's client
// must not follow it: it redialled the old table with the new table's token
// and cleared the snapshot under the board, which threw while it was being
// taken down and left it behind.
describe("a rematch, from the finished table", () => {
  const NEXT_SEAT = "9-next";
  const ended = (): GameView =>
    table({
      state: "ended",
      seats: [
        { ...seat(ME, "Me", 0), is_host: true } as unknown as PlayerView,
        { ...seat(OPP, "Opp", 1), eliminated: true } as PlayerView,
      ],
    } as Partial<GameView>);
  const answer = (status: number): Response => {
    const next = playerSession();
    return new Response(
      JSON.stringify({
        token: "tok-next",
        expires_at: next.expiresAt,
        principal: { ...next.principal, game_id: "game-2", player_id: NEXT_SEAT },
        player_id: NEXT_SEAT,
        game: { id: "game-2" },
      }),
      { status },
    );
  };

  it("keeps the old board's connection and snapshot until the page changes", async () => {
    location.hash = "#/games/game-1";
    const c = await mountGame(ended());
    const socket = FakeSocket.last;
    await armGameOver();
    (globalThis as Record<string, unknown>).fetch = () => Promise.resolve(answer(200));
    click(buttons(dialogNamed(dockOf(c), "game over")!, "Rematch")[0]);
    await vi.waitFor(() => expect(location.hash).toBe("#/lobby"));
    flushSync();
    // The tab holds the new seat...
    expect(get(session)?.token).toBe("tok-next");
    // ...and the old table was neither redialled nor blanked.
    expect(FakeSocket.last).toBe(socket);
    expect(c.querySelector('[data-testid="board-stub"]')).not.toBeNull();
  });

  it("follows the session again when the rematch could not be made", async () => {
    location.hash = "#/games/game-1";
    const c = await mountGame(ended());
    const socket = FakeSocket.last;
    await armGameOver();
    (globalThis as Record<string, unknown>).fetch = () => Promise.resolve(answer(409));
    click(buttons(dialogNamed(dockOf(c), "game over")!, "Rematch")[0]);
    await new Promise((r) => setTimeout(r, 20));
    flushSync();
    expect(location.hash).toBe("#/games/game-1");
    session.set({ ...playerSession(), token: "tok-renewed" });
    flushSync();
    expect(FakeSocket.last).not.toBe(socket);
    expect(FakeSocket.last!.url).toContain("tok-renewed");
  });
});

// armGameOver waits out the game-over grace (#2919), after which Back
// to lobby is pressable.
async function armGameOver(): Promise<void> {
  await new Promise((r) => setTimeout(r, GAME_OVER_GRACE_MS + 20));
  flushSync();
}
