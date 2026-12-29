// @vitest-environment jsdom
//
// actionDock.render.test.ts — ADR 0111 Delivery PR 2 (S56, #1958). The
// action dock owns the screen's bottom-right corner: PhaseDisplay is its
// header, hold / autopass / bluff its toggles row, Pass turn and `next`
// its action bar. These pin what the e2e suite and the tutorial rely on
// (names, classes, disabled-not-hidden, one copy of each), the key rules
// for `next`, and the layout contract the self panel keeps with it.

import { describe, it, expect, afterEach, beforeEach } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

import ActionDock from "./components/board/ActionDock.svelte";
import Board from "./components/board/Board.svelte";
import { _resetForTests as resetBluff } from "./bluff";
import { _resetForTests as resetDock, pushDockRequest } from "./dock";
import { attackRowRequest, blockRequest, combatSelectionRequest } from "./combatDock";
import type { AttackAllPlan } from "./attackAll";
import { idleCloseNotice } from "./idleClose";
import { L } from "./labels";
import { defaultSettings, settings } from "./settings";
import type { CardView, GameView, PlayerView, TurnView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  settings.set(defaultSettings());
  resetBluff();
  resetDock();
});
afterEach(cleanup);

const ME = "me";
const OPP = "opp";

const zone = (kind: string, owner: string | undefined, cards: CardView[] = []) => ({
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
  }) as unknown as PlayerView;

const turn = (over: Partial<TurnView> = {}): TurnView => ({
  seq: 5,
  number: 3,
  active_seat: 0,
  priority_holder: 0,
  phase: "precombat_main",
  step: "precombat_main",
  ...over,
});

const gameView = (over: Partial<GameView> = {}): GameView =>
  ({
    id: "g1",
    state: "active",
    seats: [seat(ME, "Me", 0), seat(OPP, "Opp", 1)],
    battlefield: zone("battlefield", undefined),
    stack: zone("stack", undefined),
    exile: zone("exile", undefined),
    stack_items: [],
    pending_triggers: [],
    pending_choices: [],
    turn: turn(),
    mulligans_open: false,
    ...over,
  }) as unknown as GameView;

interface Calls {
  pass: number;
  passTurn: number;
  autopass: number;
  sizes: Array<[number, number]>;
}

function mountDock(props: Record<string, unknown> = {}) {
  const calls: Calls = { pass: 0, passTurn: 0, autopass: 0, sizes: [] };
  const r = render(
    ActionDock as never,
    {
      view: gameView(),
      viewerHasPriority: true,
      viewerIsActive: true,
      autopassEnabled: false,
      onPassPriority: () => calls.pass++,
      onPassTurn: () => calls.passTurn++,
      onToggleAutopass: () => calls.autopass++,
      onSize: (w: number, h: number) => calls.sizes.push([w, h]),
      ...props,
    } as never,
  );
  const q = <T extends HTMLElement = HTMLElement>(sel: string) => r.container.querySelector<T>(sel);
  return { ...r, calls, q };
}

// The accessible name the e2e suite matches: text content without the
// aria-hidden key cap. ("Next" is matched with `exact: true`.)
function accessibleName(el: Element): string {
  const copy = el.cloneNode(true) as Element;
  copy.querySelectorAll('[aria-hidden="true"]').forEach((n) => n.remove());
  return (copy.textContent ?? "").trim();
}

function buttonsNamed(root: ParentNode, name: string): HTMLButtonElement[] {
  return [...root.querySelectorAll<HTMLButtonElement>("button")].filter(
    (b) => accessibleName(b) === name,
  );
}

// ADR 0211 §6: a warned game's frame carries idle_close_at, and the dock
// shows one line over its top edge until a move clears it.
// #9633: over the board, this line covered an opponent.
describe("the playing-as line", () => {
  it("is a row of the dock with its toggle, for a seated player", () => {
    let toggled = 0;
    const line = {
      kind: "playing",
      text: "Choosing Bob's attackers",
      source: "Master Warcraft",
      toggle: { label: "View my board" },
    };
    const d = mountDock({ playingAs: { line, onToggle: () => toggled++ } });
    const row = d.q('.action-dock [aria-label="player control"]')!;
    expect(row.textContent).toContain("Choosing Bob's attackers");
    expect(row.textContent).toContain("Master Warcraft");
    click(row.querySelector("button")!);
    expect(toggled).toBe(1);
    d.setProps({ playingAs: null } as never);
    expect(d.q('[aria-label="player control"]')).toBeNull();
  });
});

describe("the idle-close notice", () => {
  const closes = new Date(Date.now() + 12 * 3_600_000).toISOString();

  it("shows while the frame is warned, as a status, and goes with the warning", () => {
    const d = mountDock({ view: gameView({ idle_close_at: closes }) });
    const notice = d.q(".idle-close");
    expect(notice).not.toBeNull();
    expect(notice!.getAttribute("role")).toBe("status");
    expect(notice!.textContent?.trim()).toBe(idleCloseNotice(closes));
    expect(notice!.textContent).toContain(" unless someone moves");
    expect(notice!.querySelector("button")).toBeNull();

    d.setProps({ view: gameView() } as never);
    expect(d.q(".idle-close")).toBeNull();
  });

  it("sits above the handoff chip when both show", () => {
    const d = mountDock({
      view: gameView({ idle_close_at: closes }),
      handoff: { whose: "Bob's", onJump: () => {} },
    });
    expect(d.q(".handoff-chip")).not.toBeNull();
    expect(d.q(".idle-close")!.classList.contains("raised")).toBe(true);
  });

  it("is not drawn for an unwarned game", () => {
    expect(mountDock().q(".idle-close")).toBeNull();
  });
});

describe("ActionDock", () => {
  it("is one region named actions, with the header, the toggles and the action bar", () => {
    const d = mountDock();
    const dock = d.q("section.action-dock")!;
    expect(dock.getAttribute("aria-label")).toBe("actions");
    // The header: PhaseDisplay, with the e2e suite's two classes.
    expect(dock.querySelector('[aria-label="turn and phase indicator"]')).not.toBeNull();
    expect(dock.querySelectorAll(".turn-no")).toHaveLength(1);
    expect(dock.querySelectorAll(".step-label")).toHaveLength(1);

    // The toggles row: hold, autopass, No interaction (#10109), bluff and the
    // one Undo, in that order.
    const toggles = dock.querySelector('[role="group"][aria-label="priority controls"]')!;
    const names = [...toggles.querySelectorAll("button")].map(
      (b) => b.getAttribute("aria-label") ?? accessibleName(b),
    );
    expect(names).toEqual([
      "hold",
      "Skip to my turn",
      "No interaction",
      "bluff",
      "bluff options",
      "Undo (0 left)",
    ]);
    const autopass = toggles.querySelector<HTMLButtonElement>("button.action.skip-to-my-turn")!;
    expect(autopass.getAttribute("aria-pressed")).toBe("false");

    // The action bar: Pass turn on the left, next — the primary — on the right.
    const bar = dock.querySelector(".dock-bar")!;
    const bar_ = [...bar.querySelectorAll("button")];
    expect(bar_.map(accessibleName)).toEqual(["End turn", "Next"]);
    expect(bar_[1].classList.contains("primary")).toBe(true);
    // `next` and the toggles are not inside each other's group.
    expect(toggles.contains(bar_[1])).toBe(false);
  });

  it("draws exactly one next and one End turn on your turn", () => {
    const d = mountDock();
    expect(buttonsNamed(d.container, "Next")).toHaveLength(1);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(1);
  });

  // #8769: the last game is over and the next has not begun, so the
  // server refuses every turn action.
  it("offers no turn action between two games of a match, and keeps Undo", () => {
    const sideboarding = {
      deadline: "2026-11-11T00:03:00Z",
      seconds_left: 180,
      ready: [],
      deck_min: 60,
      sideboard_max: 15,
    };
    const match = { best_of: 3, game: 1, wins: [1, 0], sideboarding };
    const d = mountDock({
      view: gameView({ match } as unknown as Partial<GameView>),
      canUndo: true,
      undosLeft: 1,
    });
    expect(buttonsNamed(d.container, "Next")[0].disabled).toBe(true);
    expect(buttonsNamed(d.container, "End turn").filter((b) => !b.disabled)).toHaveLength(0);
    expect(d.q<HTMLButtonElement>("button.action.skip-to-my-turn")!.disabled).toBe(true);
    expect(d.q<HTMLButtonElement>('button[aria-label^="Undo"]')!.disabled).toBe(false);
  });

  // ADR 0143 §4.2: End turn is the active player's alone. On anyone
  // else's turn it is not drawn at all; next stays, disabled without
  // priority.
  it("shows End turn only on your turn, and keeps next rendered but disabled", () => {
    const d = mountDock({ viewerHasPriority: false, viewerIsActive: false });
    const next = buttonsNamed(d.container, "Next")[0]!;
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(0);
    expect(next.disabled).toBe(true);
    expect(next.title).toBe("you don't hold priority");
    // Not gold without priority.
    expect(next.classList.contains("viewer-priority")).toBe(false);

    d.setProps({ viewerHasPriority: true, viewerIsActive: true } as never);
    expect(next.disabled).toBe(false);
    const endTurn = buttonsNamed(d.container, "End turn")[0]!;
    expect(endTurn.disabled).toBe(false);
    expect(endTurn.title).toMatch(/every step of the rest of your turn/);
    expect(next.classList.contains("viewer-priority")).toBe(true);

    d.setProps({ viewerIsActive: false } as never);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(0);
  });

  // #9316: the player sees that End turn is running and can stop it, even
  // while the table waits for someone else's answer. Its name stays.
  it("shows a running End turn as pressed, and keeps it pressable", () => {
    const d = mountDock();
    const end = d.q<HTMLButtonElement>("button.end-turn")!;
    expect(end.getAttribute("aria-pressed")).toBe("false");

    const waiting = gameView({
      pending_choices: [
        { id: "c", kind: "confirm", chooser: OPP, from_player: OPP, count: 1, blocks_table: true },
      ] as unknown as GameView["pending_choices"],
    });
    d.setProps({ endingTurn: true, viewerHasPriority: false, view: waiting } as never);
    expect(buttonsNamed(d.container, "End turn")).toEqual([end]);
    expect(end.getAttribute("aria-pressed")).toBe("true");
    expect(end.textContent).toContain("✓");
    expect(end.title).toMatch(/click to stop it/);
    expect(end.disabled).toBe(false);
    click(end);
    expect(d.calls.passTurn).toBe(1);
  });

  // #3826: the server marks the last pass of your turn, and the last one
  // before it begins; the primary says so and is ringed, and End turn
  // stays the only button of that name.
  it("says when a pass ends your turn, and keeps End turn the only End turn", () => {
    const d = mountDock({
      view: gameView({ turn: turn({ step: "end", phase: "ending", pass_hint: "ends_turn" }) }),
    });
    const primary = buttonsNamed(d.container, "Pass · turn ends");
    expect(primary).toHaveLength(1);
    expect(primary[0]!.classList.contains("primary")).toBe(true);
    expect(primary[0]!.classList.contains("ends-turn")).toBe(true);
    expect(primary[0]!.classList.contains("your-turn-next")).toBe(false);
    expect(primary[0]!.getAttribute("aria-label")).toBe("Pass · turn ends");
    expect(primary[0]!.title).toMatch(/your turn ends/);
    expect(buttonsNamed(d.container, "Next")).toHaveLength(0);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(1);
    expect(d.q(".dock-status")!.textContent?.trim()).toBe("passing ends the turn");
  });

  it("says when a pass is the last one before your turn", () => {
    const d = mountDock({
      viewerIsActive: false,
      view: gameView({
        turn: turn({
          step: "end",
          phase: "ending",
          active_seat: 1,
          next_seat: 0,
          pass_hint: "your_turn_next",
        }),
      }),
    });
    const primary = buttonsNamed(d.container, "Pass · your turn next");
    expect(primary).toHaveLength(1);
    expect(primary[0]!.classList.contains("your-turn-next")).toBe(true);
    expect(primary[0]!.classList.contains("ends-turn")).toBe(false);
    expect(primary[0]!.classList.contains("viewer-priority")).toBe(true);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(0);
    expect(d.q(".dock-status")!.textContent?.trim()).toBe("passing starts your turn");
  });

  it("goes back to Next when the hint goes, and never rings a button without priority", () => {
    const d = mountDock({
      view: gameView({ turn: turn({ step: "end", phase: "ending", pass_hint: "ends_turn" }) }),
    });
    d.setProps({ view: gameView({ turn: turn({ step: "end", phase: "ending" }) }) } as never);
    expect(buttonsNamed(d.container, "Next")).toHaveLength(1);
    expect(d.q("button.primary")!.classList.contains("ends-turn")).toBe(false);
    // The server stamps the hint only for the seat holding priority, so a
    // seat without it has none; a stale one still must not ring.
    d.setProps({
      viewerHasPriority: false,
      view: gameView({ turn: turn({ step: "end", phase: "ending", pass_hint: "ends_turn" }) }),
    } as never);
    const btn = buttonsNamed(d.container, "Pass · turn ends")[0]!;
    expect(btn.disabled).toBe(true);
    expect(btn.classList.contains("viewer-priority")).toBe(false);
  });

  it("names the old autopass toggle Skip to my turn, and says when it ends", () => {
    const d = mountDock({ viewerIsActive: false });
    const skip = d.q("button.action.skip-to-my-turn")!;
    expect(skip.getAttribute("aria-label")).toBe("Skip to my turn");
    expect(skip.textContent?.trim()).toBe("skip to my turn");
    expect(skip.title).toMatch(/until your next main phase/);
    d.setProps({ autopassEnabled: true } as never);
    expect(skip.textContent?.trim()).toBe("skip to my turn ✓");
    expect(skip.getAttribute("aria-pressed")).toBe("true");
  });

  it("#10109: draws No interaction beside Skip to my turn, pressed while on", () => {
    let presses = 0;
    const d = mountDock({ viewerIsActive: false, onToggleNoInteraction: () => presses++ });
    const btn = d.q("button.action.no-interaction")!;
    expect(btn.getAttribute("aria-label")).toBe(L.noInteraction);
    expect(btn.getAttribute("aria-pressed")).toBe("false");
    expect(btn.textContent?.trim()).toBe("no interaction");
    expect(btn.previousElementSibling?.classList.contains("skip-to-my-turn")).toBe(true);
    expect(btn.getAttribute("aria-keyshortcuts")).toBeTruthy();
    click(btn);
    expect(presses).toBe(1);
    d.setProps({ noInteraction: true } as never);
    expect(btn.getAttribute("aria-pressed")).toBe("true");
    expect(btn.classList.contains("on")).toBe(true);
    expect(btn.textContent?.trim()).toBe("no interaction ✓");
    expect(btn.title).toMatch(/ON/);
    // A CR 732 loop suspends it, as it does Skip to my turn.
    d.setProps({ loopNotice: "loop detected" } as never);
    expect(btn.classList.contains("paused")).toBe(true);
    expect(btn.textContent?.trim()).toBe("no interaction ⏸");
  });

  it("wires next, Pass turn and autopass to their handlers", () => {
    const d = mountDock();
    click(buttonsNamed(d.container, "Next")[0]!);
    click(buttonsNamed(d.container, "End turn")[0]!);
    click(d.q("button.action.skip-to-my-turn")!);
    expect(d.calls).toMatchObject({ pass: 1, passTurn: 1, autopass: 1 });
  });

  it("Enter on the focused next presses it, once, and goes no further", () => {
    const d = mountDock();
    const next = buttonsNamed(d.container, "Next")[0]!;
    let reachedWindow = 0;
    const onWindow = (e: KeyboardEvent) => {
      if (e.key === "Enter") reachedWindow++;
    };
    window.addEventListener("keydown", onWindow);
    try {
      next.focus();
      expect(document.activeElement).toBe(next);
      const ev = new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true });
      next.dispatchEvent(ev);
      expect(d.calls.pass).toBe(1);
      // preventDefault stops the browser's own Enter-click, so a real
      // keypress passes exactly once; stopPropagation keeps the
      // targeting walk's window-level Enter from also firing.
      expect(ev.defaultPrevented).toBe(true);
      expect(reachedWindow).toBe(0);
    } finally {
      window.removeEventListener("keydown", onWindow);
    }
  });

  it("Escape never passes, and focus does not move to next on a priority frame", () => {
    const d = mountDock({ viewerHasPriority: false });
    const next = buttonsNamed(d.container, "Next")[0]!;
    d.setProps({ viewerHasPriority: true } as never);
    expect(document.activeElement).not.toBe(next);
    next.focus();
    next.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(d.calls.pass).toBe(0);
  });

  it("prints the bound keys: a Space cap on next, and aria-keyshortcuts on every button", () => {
    const d = mountDock();
    const next = buttonsNamed(d.container, "Next")[0]!;
    expect(next.querySelector("kbd.cap")?.textContent).toBe("Space");
    expect(next.querySelector("kbd.cap")?.getAttribute("aria-hidden")).toBe("true");
    expect(next.getAttribute("aria-keyshortcuts")).toBe("Space");
    expect(next.title).toContain("(Space)");
    expect(buttonsNamed(d.container, "End turn")[0]!.getAttribute("aria-keyshortcuts")).toBe("T");
    expect(d.q("button.action.hold")!.getAttribute("aria-keyshortcuts")).toBe("H");
    expect(d.q("button.action.skip-to-my-turn")!.getAttribute("aria-keyshortcuts")).toBe("Shift+P");
    expect(d.q("button.bluff-main")!.getAttribute("aria-keyshortcuts")).toBe("B");

    // Shortcuts off: no cap, no advertised keys.
    settings.update((s) => ({ ...s, shortcuts: { ...s.shortcuts, enabled: false } }));
    flushSync();
    expect(next.querySelector("kbd.cap")).toBeNull();
    expect(next.hasAttribute("aria-keyshortcuts")).toBe(false);
    expect(accessibleName(next)).toBe("Next");
  });

  it("says what next will do, from public state, only while you hold priority", () => {
    const d = mountDock();
    expect(d.q(".dock-status")!.textContent?.trim()).toBe("passing moves to Begin Combat");
    d.setProps({ viewerHasPriority: false } as never);
    expect(d.q(".dock-status")!.textContent?.trim()).toBe("");
    // The status row is there either way, so the dock keeps its height.
    expect(d.q(".dock-status")).not.toBeNull();
  });

  it("puts the CR 732 loop notice in the status line and marks autopass paused", () => {
    const d = mountDock({ autopassEnabled: true, loopNotice: "Mirror Engine — loop." });
    const notice = d.q(".dock-status .loop-notice")!;
    expect(notice.getAttribute("role")).toBe("status");
    expect(notice.textContent).toContain("Mirror Engine — loop. Autopass paused.");
    const autopass = d.q("button.action.skip-to-my-turn")!;
    expect(autopass.classList.contains("paused")).toBe(true);
    expect(autopass.textContent?.trim()).toBe("skip to my turn ⏸");
  });

  it("reports its size for --dock-w / --dock-h", () => {
    const d = mountDock();
    expect(d.calls.sizes.length).toBeGreaterThan(0);
  });

  it("folds the phase track behind ▴ (shown by CSS on a phone only)", () => {
    const d = mountDock();
    const toggle = d.q<HTMLButtonElement>("button.track-toggle")!;
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(toggle.getAttribute("aria-controls")).toBe("dock-phase-track");
    expect(d.q("#dock-phase-track")).not.toBeNull();
    // #2214: the track is five phase groups, every step a button.
    const groups = d.container.querySelectorAll('#dock-phase-track [role="group"]');
    expect([...groups].map((g) => g.getAttribute("aria-label"))).toEqual([
      "beginning phase",
      "precombat main phase",
      "combat phase",
      "postcombat main phase",
      "ending phase",
    ]);
    // 14 since S8-17's last-strike step.
    expect(d.container.querySelectorAll("#dock-phase-track button.step-icon")).toHaveLength(14);
    click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(d.q(".phase-display")!.classList.contains("track-open")).toBe(true);
  });
});

// ADR 0111 PR 3: the one Undo, out of the ⋯ menu and the attack row.
// #8786: a prompt another seat owes holds the table. The server refuses
// every pass, so neither button that sends one is lit.
describe("while the table waits for a prompt", () => {
  const held = (over: Record<string, unknown> = {}) =>
    gameView({
      pending_choices: [
        { id: "c", kind: "confirm", chooser: OPP, from_player: OPP, count: 1, ...over },
      ] as unknown as GameView["pending_choices"],
    });

  it("greys the primary and End turn, and says who it is waiting for", () => {
    const d = mountDock({ view: held({ blocks_table: true }) });
    const next = d.q<HTMLButtonElement>(".dock-btn.next")!;
    expect(next.disabled).toBe(true);
    expect(next.title).toBe("waiting for Opp to choose");
    expect(d.q<HTMLButtonElement>(".end-turn")!.disabled).toBe(true);
    expect(d.q(".pass-hint")!.textContent).toBe("waiting for Opp to choose");

    d.setProps({ view: gameView() } as never);
    expect(next.disabled).toBe(false);
  });

  it("leaves both alone for a prompt play goes on around", () => {
    const d = mountDock({ view: held({ kind: "pay_unless" }) });
    expect(d.q<HTMLButtonElement>(".dock-btn.next")!.disabled).toBe(false);
    expect(d.q<HTMLButtonElement>(".end-turn")!.disabled).toBe(false);
  });
});

describe("once you are out of the game", () => {
  it("disables hold, skip to my turn and bluff (#8853)", () => {
    const disabled = (eliminated: boolean) => {
      const seats = [{ ...seat(ME, "Me", 0), eliminated }, seat(OPP, "Opp", 1)];
      const { q } = mountDock({ view: gameView({ seats }), viewerID: ME });
      const got = [".action.hold", ".skip-to-my-turn", ".bluff-main"].map(
        (sel) => q<HTMLButtonElement>(sel)?.disabled,
      );
      cleanup();
      return got;
    };
    expect(disabled(false)).toEqual([false, false, false]);
    expect(disabled(true)).toEqual([true, true, true]);
  });

  it("does not show skip to my turn as on, though it was", () => {
    const pressed = (eliminated: boolean) => {
      const seats = [{ ...seat(ME, "Me", 0), eliminated }, seat(OPP, "Opp", 1)];
      const { q } = mountDock({ view: gameView({ seats }), viewerID: ME, autopassEnabled: true });
      const got = q(".skip-to-my-turn")?.getAttribute("aria-pressed");
      cleanup();
      return got;
    };
    expect(pressed(false)).toBe("true");
    expect(pressed(true)).toBe("false");
  });
});

describe("the dock's one Undo", () => {
  it("sits last in the toggles row with the count left, and undoes", () => {
    let undone = 0;
    const d = mountDock({ undosLeft: 1, canUndo: true, onUndo: () => undone++ });
    const toggles = d.q('[role="group"][aria-label="priority controls"]')!;
    const undo = toggles.querySelector<HTMLButtonElement>("button.action.undo")!;
    // Undo and ⋯ share the row's tail, so a wrapped row keeps them together.
    expect(toggles.lastElementChild).toBe(undo.parentElement);
    expect(toggles.lastElementChild?.classList.contains("dock-tail")).toBe(true);
    expect(toggles.lastElementChild?.firstElementChild).toBe(undo);
    expect(undo.getAttribute("aria-label")).toBe("Undo (1 left)");
    expect(undo.querySelector(".undo-count")?.textContent).toBe("1");
    expect(undo.disabled).toBe(false);
    expect(undo.title).toBe("undo your most recent action — 1 left this turn (U)");
    expect(undo.getAttribute("aria-keyshortcuts")).toBe("U");
    click(undo);
    expect(undone).toBe(1);
  });

  it("is disabled, not hidden, when the budget is spent", () => {
    const d = mountDock({ undosLeft: 0, canUndo: false });
    const undo = d.q<HTMLButtonElement>("button.action.undo")!;
    expect(undo.disabled).toBe(true);
    expect(undo.getAttribute("aria-label")).toBe("Undo (0 left)");
    expect(undo.title).toContain("no undos remaining this turn");
  });

  it("is disabled with the reason and no count when the server would refuse (#2963)", () => {
    const d = mountDock({
      undosLeft: 1,
      canUndo: false,
      undoBlockedReason: "the last action was not yours",
    });
    const undo = d.q<HTMLButtonElement>("button.action.undo")!;
    expect(undo.disabled).toBe(true);
    expect(undo.querySelector(".undo-count")).toBeNull();
    expect(undo.getAttribute("aria-label")).toContain("unavailable");
    expect(undo.title).toContain("can't undo: the last action was not yours");
  });

  it("reads ∞ on a table with no undo limit", () => {
    const d = mountDock({ undosLeft: -1, canUndo: true });
    const undo = d.q<HTMLButtonElement>("button.action.undo")!;
    expect(undo.getAttribute("aria-label")).toBe("Undo (no limit)");
    expect(undo.querySelector(".undo-count")?.textContent).toBe("∞");
    expect(undo.title).toContain("this table has no undo limit");
  });

  it("is the only Undo in the dock, whatever request is open", () => {
    pushDockRequest(attackRowRequest(attackInput()));
    const d = mountDock({ undosLeft: 1, canUndo: true });
    const undos = [...d.container.querySelectorAll("button")].filter((b) =>
      /undo/i.test(b.getAttribute("aria-label") ?? accessibleName(b)),
    );
    expect(undos).toHaveLength(1);
  });
});

// The attack row's inputs, for a duel: two bears ready, one opponent.
const bear = (id: string): CardView =>
  ({
    instance_id: id,
    name: "Grizzly Bears",
    controller: ME,
    type_line: "Creature — Bear",
  }) as CardView;
function attackPlan(over: Partial<AttackAllPlan> = {}): AttackAllPlan {
  return {
    eligible: [bear("b1"), bear("b2")],
    declared: [],
    blocked: [],
    defenders: [seat(OPP, "Opp", 1)],
    targets: {},
    exertable: [],
    enlistable: {},
    ...over,
  };
}
const attacks: string[] = [];
const chosen: string[] = [];
function attackInput(over: Partial<Parameters<typeof attackRowRequest>[0]> = {}) {
  return {
    view: gameView({ turn: turn({ step: "declare_attackers", phase: "combat" }) }),
    plan: attackPlan(),
    ready: true,
    blockedHint: "",
    attackAllChord: "a",
    seatColor: () => "#f00",
    onAttackAll: (id: string) => attacks.push(id),
    onChooseAttackers: (id: string) => chosen.push(id),
    ...over,
  };
}

// ADR 0111 PR 3: combat's requests, drawn by the dock.
describe("the dock's requests", () => {
  beforeEach(() => {
    attacks.length = 0;
    chosen.length = 0;
  });

  const dialog = (c: ParentNode, name: string) =>
    c.querySelector<HTMLElement>(`[role="dialog"][aria-label="${name}"]`);

  it("says once that the creatures left out can't attack", () => {
    const detail = (ready: boolean, blockedHint: string) =>
      attackRowRequest(
        attackInput({ plan: attackPlan({ declared: [bear("b0")] }), ready, blockedHint }),
      ).detail;
    expect(detail(false, "3 can't attack right now")).toBe("3 can't attack right now");
    expect(detail(false, "1 tapped")).toBe("can't: 1 tapped");
    expect(detail(true, "3 can't attack right now")).toBe(
      "1 already declared · 3 can't attack right now",
    );
  });

  it("draws the attack row in a non-modal dialog, and keeps next and Pass turn", () => {
    pushDockRequest(
      attackRowRequest(
        attackInput({
          plan: attackPlan({ declared: [bear("b0")] }),
          blockedHint: "1 tapped",
        }),
      ),
    );
    const d = mountDock();
    const dlg = dialog(d.container, "declare attackers")!;
    expect(dlg).not.toBeNull();
    expect(dlg.hasAttribute("aria-modal")).toBe(false);
    // ADR 0111 §10: the attack row is `group "declare attackers"`, with
    // the honest count and the reason the rest are out.
    const group = dlg.querySelector<HTMLElement>('[role="group"][aria-label="declare attackers"]')!;
    expect(group.textContent).toContain("2 ready to attack");
    expect(group.textContent).toContain("1 already declared");
    expect(group.textContent).toContain("can't: 1 tapped");
    // The name the e2e suite matches, unchanged.
    const all = buttonsNamed(group, "Attack Opp with all 2 creatures")[0]!;
    expect(all.getAttribute("aria-keyshortcuts")).toBe("A");
    expect(all.title).toContain("(A)");
    click(all);
    expect(attacks).toEqual([OPP]);
    // A step row does not take the bar: next and Pass turn are still
    // there, once each, and not inside the request.
    expect(buttonsNamed(d.container, "Next")).toHaveLength(1);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(1);
    expect(dlg.contains(buttonsNamed(d.container, "Next")[0]!)).toBe(false);
  });

  it("offers Choose attackers… beside Attack all with two creatures and no tax (#2441)", () => {
    pushDockRequest(attackRowRequest(attackInput()));
    const d = mountDock();
    const group = d.q('[role="group"][aria-label="declare attackers"]')!;
    const choose = buttonsNamed(group, "Choose attackers…");
    expect(choose).toHaveLength(1);
    expect(buttonsNamed(group, "Attack Opp with all 2 creatures")).toHaveLength(1);
    click(choose[0]!);
    expect(chosen).toEqual([OPP]);
  });

  it("does not offer Choose attackers… for a lone attacker (#2441)", () => {
    pushDockRequest(
      attackRowRequest(attackInput({ plan: attackPlan({ eligible: [bear("b1")] }) })),
    );
    const d = mountDock();
    const group = d.q('[role="group"][aria-label="declare attackers"]')!;
    expect(buttonsNamed(group, "Choose attackers…")).toHaveLength(0);
  });

  it("puts one Attack all button per opponent at a wider table, with the picker where it applies", () => {
    const view = gameView({
      seats: [seat(ME, "Me", 0), seat(OPP, "Opp", 1), seat("o2", "Two", 2)],
      turn: turn({
        step: "declare_attackers",
        attack_targets: [{ kind: "player", id: "o2", tax: "{2}" }],
      } as Partial<TurnView>),
    });
    pushDockRequest(
      attackRowRequest(
        attackInput({
          view,
          plan: attackPlan({ defenders: [seat(OPP, "Opp", 1), seat("o2", "Two", 2)] }),
        }),
      ),
    );
    const d = mountDock();
    const group = d.q('[role="group"][aria-label="declare attackers"]')!;
    expect(group.textContent).toContain("Attack all →");
    expect(buttonsNamed(group, "Opp")).toHaveLength(1);
    const choose = group.querySelector<HTMLButtonElement>(
      'button[aria-label="Choose attackers against Two"]',
    )!;
    click(choose);
    expect(chosen).toEqual(["o2"]);
  });

  it("groups a Two-Headed Giant team's players under the team and its shared life (#9950)", () => {
    const teamed = (id: string, name: string, n: number, team: number): PlayerView => ({
      ...seat(id, name, n),
      team,
      life: team === 2 ? 24 : 30,
    });
    const view = gameView({
      seats: [
        teamed(ME, "Me", 0, 1),
        teamed("mate", "Mate", 1, 1),
        teamed(OPP, "Opp", 2, 2),
        teamed("o2", "Two", 3, 2),
      ],
      teams: [
        { team: 1, players: [ME, "mate"], life: 30 },
        { team: 2, players: [OPP, "o2"], life: 24 },
      ],
      turn: turn({ step: "declare_attackers" } as Partial<TurnView>),
    });
    pushDockRequest(
      attackRowRequest(
        attackInput({
          view,
          plan: attackPlan({ defenders: [teamed("o2", "Two", 3, 2), teamed(OPP, "Opp", 2, 2)] }),
        }),
      ),
    );
    const d = mountDock();
    const group = d.q('[role="group"][aria-label="declare attackers"]')!;
    const leads = [...group.querySelectorAll("[data-group-lead]")].map((e) => e.textContent);
    expect(leads).toEqual(["Team 2 · 24 life"]);
    // Either player stays a separate choice (CR 805.10b), in seat order.
    const names = [...group.querySelectorAll("button")].map((b) => b.textContent?.trim());
    expect(names.indexOf("Opp")).toBeGreaterThanOrEqual(0);
    expect(names.indexOf("Opp")).toBeLessThan(names.indexOf("Two"));
  });

  it("answers an attack-tax refusal in the row, with Choose attackers… and dismiss", () => {
    let picked = 0;
    let dismissed = 0;
    pushDockRequest(
      attackRowRequest(
        attackInput({
          refusal: {
            kind: "tax",
            message: "attack tax unpaid",
            reason: "{4}",
            missing: ["{2}"],
            limitRoom: null,
            onChoose: () => picked++,
            onDismiss: () => dismissed++,
          },
        }),
      ),
    );
    const d = mountDock();
    const alert = d.q('[role="dialog"] [role="alert"]')!;
    expect(alert.textContent).toContain(
      "Attacking with all of them costs {4} and you can't pay it",
    );
    expect(alert.textContent).toContain("missing {2}");
    click(buttonsNamed(alert, "Choose attackers…")[0]!);
    click(alert.querySelector('button[aria-label="dismiss"]')!);
    expect([picked, dismissed]).toEqual([1, 1]);
  });

  it("offers Choose up to N… for an attack-limit refusal, and nothing when the limit is used up", () => {
    const refusal = (limitRoom: number | null) => ({
      kind: "limit" as const,
      message: "No more than one creature can attack each combat.",
      limitRoom,
      onChoose: () => {},
      onDismiss: () => {},
    });
    const h = pushDockRequest(attackRowRequest(attackInput({ refusal: refusal(1) })));
    const d = mountDock();
    const alert = () => d.q('[role="dialog"] [role="alert"]')!;
    expect(alert().textContent).toContain("No more than one creature can attack each combat.");
    expect(buttonsNamed(alert(), "Choose up to 1…")).toHaveLength(1);
    h.update(attackRowRequest(attackInput({ refusal: refusal(0) })));
    flushSync();
    expect(alert().textContent).toContain("no more creatures can attack this combat");
    expect(alert().querySelectorAll("button")).toHaveLength(1); // dismiss only
  });

  it("makes No blocks the primary, in place of next and Pass turn, and Done blocking once staged", () => {
    let finished = 0;
    const h = pushDockRequest(blockRequest(0, () => finished++));
    const d = mountDock({ viewerHasPriority: true });
    const dlg = dialog(d.container, "declare blockers")!;
    expect(
      dlg.querySelector('[role="group"][aria-label="declare blockers"]')?.textContent,
    ).toContain("Choose blockers, or declare none");
    const primary = buttonsNamed(dlg, "No blocks")[0]!;
    expect(primary.classList.contains("primary")).toBe(true);
    expect(dlg.querySelector(".dock-bar")?.lastElementChild).toBe(primary);
    // A stronger request takes the bar: next and Pass turn give way.
    expect(buttonsNamed(d.container, "Next")).toHaveLength(0);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(0);
    click(primary);
    expect(finished).toBe(1);

    h.update(blockRequest(2, () => finished++));
    flushSync();
    expect(dlg.textContent).toContain("2 blockers declared");
    expect(buttonsNamed(dlg, "Done blocking")).toHaveLength(1);

    // It closes; next and Pass turn come back.
    h.close();
    flushSync();
    expect(dialog(d.container, "declare blockers")).toBeNull();
    expect(buttonsNamed(d.container, "Next")).toHaveLength(1);
    expect(buttonsNamed(d.container, "End turn")).toHaveLength(1);
  });

  it("takes focus on the block dialog, never on No blocks, when focus is on the body (#8912)", () => {
    (document.activeElement as HTMLElement | null)?.blur?.();
    let finished = 0;
    const d = mountDock();
    const h = pushDockRequest(blockRequest(0, () => finished++));
    flushSync();
    const dlg = dialog(d.container, "declare blockers")!;
    expect(document.activeElement).toBe(dlg);
    // The key that passed into the step, pressed again.
    const enter = () =>
      dlg.dispatchEvent(
        new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
      );
    enter();
    expect(finished).toBe(0);
    // With a blocker staged, Enter there is Done blocking.
    h.update(blockRequest(1, () => finished++));
    flushSync();
    expect(document.activeElement).toBe(dlg);
    enter();
    expect(finished).toBe(1);
  });

  it("does not take focus from a control the player is on", () => {
    const outside = document.createElement("button");
    document.body.appendChild(outside);
    outside.focus();
    const d = mountDock();
    pushDockRequest(blockRequest(0, () => {}));
    flushSync();
    expect(buttonsNamed(d.container, "No blocks")).toHaveLength(1);
    expect(document.activeElement).toBe(outside);
    outside.remove();
  });

  it("draws a combat selection as its hint and Cancel, with no primary", () => {
    let cancelled = 0;
    pushDockRequest(combatSelectionRequest("attacker", "Grizzly Bears", () => cancelled++));
    const d = mountDock();
    const dlg = dialog(d.container, "attacking with Grizzly Bears")!;
    const q = dlg.querySelector(".dock-question")!;
    expect(q.getAttribute("role")).toBe("status");
    expect(q.getAttribute("aria-live")).toBe("polite");
    expect(q.textContent).toContain("Attacking with Grizzly Bears — click an opponent's seat");
    const bar = dlg.querySelector(".dock-bar")!;
    const cancel = buttonsNamed(bar, "Cancel")[0]!;
    expect(cancel.classList.contains("secondary")).toBe(true);
    expect(cancel.getAttribute("aria-keyshortcuts")).toBe("Escape");
    expect(cancel.querySelector("kbd.cap")?.textContent).toBe("Esc");
    expect(bar.querySelector(".primary")).toBeNull();
    expect(buttonsNamed(d.container, "Next")).toHaveLength(0);
    click(cancel);
    expect(cancelled).toBe(1);
  });

  it("draws only the strongest request: a selection hides the attack row", () => {
    pushDockRequest(attackRowRequest(attackInput()));
    const sel = pushDockRequest(combatSelectionRequest("attacker", "Grizzly Bears", () => {}));
    const d = mountDock();
    expect(d.container.querySelectorAll('[role="dialog"]')).toHaveLength(1);
    expect(dialog(d.container, "declare attackers")).toBeNull();
    sel.close();
    flushSync();
    expect(dialog(d.container, "declare attackers")).not.toBeNull();
  });
});

// The corner is the dock's: the self panel keeps it clear (owner
// decision 1). jsdom applies no component CSS, so the layout half reads
// the rules themselves, as stackLane.render.test.ts does.
describe("the layout around the dock", () => {
  const src = (p: string) => readFileSync(join(process.cwd(), p), "utf8");
  const rule = (css: string, sel: string) => css.slice(css.indexOf(`${sel} {`)).split("}")[0];

  function mountBoard(docked: boolean) {
    return render(
      Board as never,
      {
        view: gameView(),
        viewerID: ME,
        isAdmin: false,
        sendAction: () => {},
        combatMode: "idle",
        selectedCombatCardID: null,
        onSelectCombatCard: () => {},
        onDeclareAttack: () => {},
        onDeclareBlock: () => {},
        docked,
      } as never,
    ).container;
  }

  it("gives the viewer's own panel, and only it, the dock's empty cell", () => {
    const c = mountBoard(true);
    const self = c.querySelector('.slot[data-pos="self"] .panel')!;
    expect(self.classList.contains("docked")).toBe(true);
    expect(self.querySelector(".grid-bottom > .dock-spacer")).not.toBeNull();
    expect(c.querySelectorAll(".panel.docked")).toHaveLength(1);
    expect(c.querySelectorAll(".dock-spacer")).toHaveLength(1);
  });

  it("leaves the panel as it was with no dock (spectating, replaying)", () => {
    const c = mountBoard(false);
    expect(c.querySelector(".panel.docked")).toBeNull();
    expect(c.querySelector(".dock-spacer")).toBeNull();
  });

  it("stops the rail above the dock and sizes the cell from --dock-w / --dock-h", () => {
    const css = src("src/lib/components/board/PlayerPanel.svelte");
    const docked = rule(css, "  .panel.docked");
    expect(docked).toMatch(/"creatures rail"\s*"middle\s+rail"\s*"bottom\s+bottom"/);
    const spacer = rule(css, "  .dock-spacer");
    expect(spacer).toContain("var(--dock-w, 0px)");
    expect(spacer).toContain("var(--dock-h, 0px)");
  });

  it("scrolls a short creature row inside its area rather than over the lands", () => {
    const css = src("src/lib/components/board/PlayerPanel.svelte");
    const area = rule(css, "  .grid-creatures");
    expect(area).toContain("min-height: 0");
    expect(area).toContain("display: flex");
    expect(area).toContain("flex-direction: column");
    // The row may shrink below its cards; BattlefieldRow's .row is
    // overflow: auto, so it scrolls.
    expect(rule(css, "  .grid-creatures > :global(.row)")).toContain("flex: 0 1 auto");
    expect(rule(src("src/lib/components/board/BattlefieldRow.svelte"), "  .row")).toContain(
      "overflow: auto",
    );
  });

  it("keeps the hover zoom and the log drawer clear of it", () => {
    const zoom = rule(src("src/lib/components/board/HoverZoomOverlay.svelte"), "  .overlay");
    expect(zoom).toContain("max-height: calc(100% - 20px - var(--dock-zoom-clear, 0px))");
    const log = rule(src("src/lib/components/board/GameLogPanel.svelte"), "  .log-panel");
    expect(log).toContain("bottom: var(--dock-log-clear, 0px)");
    const game = src("src/routes/Game.svelte");
    const vars = rule(game, "  section.has-dock");
    expect(vars).toContain("--dock-inset: 15px");
    expect(vars).toContain("--dock-zoom-clear: calc(var(--dock-h, 0px) + var(--dock-inset))");
    expect(vars).toContain("--dock-log-clear:");
  });

  // #2403: the log drawer opened over the opening hand's stage starts
  // below the stage's View table, so the stage can still be folded
  // away with the log open. Both are fixed: the stage starts under the
  // bar (45px), the button 16px into it and 34px tall.
  it("starts the log drawer below View table while it is over the stage", () => {
    const px = (decl: string, block: string): number => {
      const m = new RegExp(`\\n\\s*${decl}: ([^;]+);`).exec(block);
      if (!m) throw new Error(`no ${decl} in ${block}`);
      return [...m[1].matchAll(/(\d+)px/g)].reduce((sum, x) => sum + Number(x[1]), 0);
    };
    const dock = src("src/lib/components/board/ActionDock.svelte");
    const stageTop = px("inset", rule(dock, "  .dock-sheet.stage"));
    const button = rule(dock, "  .dock-sheet.stage .sheet-min.view-table");
    const buttonBottom = stageTop + px("top", button) + px("height", button);
    const log = rule(
      src("src/lib/components/board/GameLogPanel.svelte"),
      "  .log-panel.over-stage",
    );
    expect(log).toContain("z-index: 56");
    expect(px("top", log)).toBeGreaterThan(buttonBottom);
    // Still clear of the dock (Keep hand) at the bottom: the base rule's
    // bottom is not overridden over the stage.
    expect(log).not.toContain("bottom:");
  });

  // #2409: the open drawer covered the right end of the stage's fan, so
  // the stage's right padding grows by the drawer's width.
  it("narrows the stage's fan to the room the open log drawer leaves", () => {
    const stage = rule(src("src/lib/components/board/ActionDock.svelte"), "  .dock-sheet.stage");
    expect(stage).toContain("calc(24px + var(--stage-log-w, 0px))");
    const log = rule(src("src/lib/components/board/GameLogPanel.svelte"), "  .log-panel");
    expect(log).toContain("width: min(380px, 92vw)");
    expect(src("src/routes/Game.svelte")).toContain(
      'style:--stage-log-w={showGameLog ? "min(380px, 92vw)" : undefined}',
    );
  });

  it("sits in the corner at z 55, and becomes a full-width bar on a phone", () => {
    const css = src("src/lib/components/board/ActionDock.svelte");
    const dock = rule(css, "  .action-dock");
    expect(dock).toContain("position: absolute");
    expect(dock).toContain("right: var(--dock-inset, 15px)");
    expect(dock).toContain("bottom: var(--dock-inset, 15px)");
    expect(dock).toContain("z-index: 55");
    expect(dock).toContain("width: clamp(300px, 26vw, 380px)");
    const phone = css.slice(css.indexOf("@media (max-width: 599px)"));
    expect(rule(phone, "    .action-dock")).toContain("width: auto");
    expect(rule(phone, "    .dock-btn")).toContain("min-height: 44px");
    const game = src("src/routes/Game.svelte");
    const gamePhone = game.slice(game.indexOf("section.has-dock .play-area"));
    expect(gamePhone.split("}")[0]).toContain("padding-bottom: calc(var(--dock-h, 0px) + 6px)");
  });
});
