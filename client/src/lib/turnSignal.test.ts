// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from "vitest";
import type { GameView } from "./protocol";
import { SIGNAL_PREFIX, shouldSignal, showTurnSignal, waitingOnViewer } from "./turnSignal";

const ME = "p-me";
const OTHER = "p-other";

function view(over: Record<string, unknown> = {}): GameView {
  return {
    state: "active",
    mulligans_open: false,
    seats: [{ id: ME }, { id: OTHER }],
    turn: { priority_holder: 1, active_seat: 1 },
    ...over,
  } as unknown as GameView;
}

describe("waitingOnViewer", () => {
  it("is true when the viewer holds priority", () => {
    expect(waitingOnViewer(view({ turn: { priority_holder: 0 } }), ME)).toBe(true);
  });
  it("is false for priority the client is about to pass by itself", () => {
    const mine = { turn: { priority_holder: 0 } };
    expect(waitingOnViewer(view(mine), ME, true)).toBe(false);
    // What only the viewer can answer still counts.
    expect(waitingOnViewer(view({ ...mine, discard_pending: { [ME]: 1 } }), ME, true)).toBe(true);
    expect(shouldSignal(view(mine), ME, true, true)).toBe(false);
  });
  it("is false for priority while the table waits for someone else's answer", () => {
    const held = (chooser: string, blocks_table: boolean) =>
      view({ turn: { priority_holder: 0 }, pending_choices: [{ chooser, blocks_table }] });
    expect(waitingOnViewer(held(OTHER, true), ME)).toBe(false);
    expect(waitingOnViewer(held(ME, true), ME)).toBe(true);
    expect(waitingOnViewer(held(OTHER, false), ME)).toBe(true);
  });
  it("is false when someone else holds priority", () => {
    expect(waitingOnViewer(view(), ME)).toBe(false);
  });
  it("is true for an owed prompt without priority", () => {
    expect(waitingOnViewer(view({ pending_choices: [{ chooser: ME }] }), ME)).toBe(true);
    expect(waitingOnViewer(view({ pending_choices: [{ chooser: OTHER }] }), ME)).toBe(false);
    expect(waitingOnViewer(view({ discard_pending: { [ME]: 1 } }), ME)).toBe(true);
  });
  it("is true for an owed block declaration", () => {
    expect(
      waitingOnViewer(view({ turn: { priority_holder: -1, block_decision_seats: [0] } }), ME),
    ).toBe(true);
  });
  it("follows the mulligan turn while the window is open", () => {
    const seats = (t: boolean) => [{ id: ME, mulligan_turn: t }, { id: OTHER }];
    const open = { mulligans_open: true, turn: { priority_holder: 0 } };
    expect(waitingOnViewer(view({ ...open, seats: seats(true) }), ME)).toBe(true);
    expect(waitingOnViewer(view({ ...open, seats: seats(false) }), ME)).toBe(false);
  });
  it("is true for an owed opening roll, and for the choice of who goes first", () => {
    // Nobody has a mulligan turn, and nobody holds priority, until the roll is done.
    const roll = (rolls: unknown[], over: Record<string, unknown> = {}) =>
      view({
        mulligans_open: true,
        seats: [
          { id: ME, seat: 0 },
          { id: OTHER, seat: 1 },
        ],
        turn: { priority_holder: -1 },
        opening_roll: { rounds: [{ seats: [0, 1], rolls }], ...over },
      });
    const mine = { seat: 0, result: 15 };
    const theirs = { seat: 1, result: 9 };
    expect(waitingOnViewer(roll([theirs]), ME)).toBe(true);
    expect(waitingOnViewer(roll([mine]), ME)).toBe(false);
    expect(waitingOnViewer(roll([mine, theirs], { chooser: 0 }), ME)).toBe(true);
    expect(waitingOnViewer(roll([mine, theirs], { chooser: 1 }), ME)).toBe(false);
  });
  it("follows the player who plays the turn, not the seat whose turn it is", () => {
    const control = (controller: string, controlled: string) => ({
      player_controls: [{ controller, controlled, until: "turn" }],
    });
    const theirs = { turn: { priority_holder: 1 } };
    expect(waitingOnViewer(view({ ...theirs, ...control(ME, OTHER) }), ME)).toBe(true);
    expect(waitingOnViewer(view({ ...theirs, ...control(ME, OTHER) }), ME, true)).toBe(false);
    const mine = { turn: { priority_holder: 0 }, discard_pending: { [ME]: 1 } };
    expect(waitingOnViewer(view({ ...mine, ...control(OTHER, ME) }), ME)).toBe(false);
    const discard = { discard_pending: { [OTHER]: 1 }, ...control(ME, OTHER) };
    expect(waitingOnViewer(view(discard), ME)).toBe(true);
  });
  it("waits for each player to be ready between two games of a match", () => {
    // The board is still the finished game's: the winner holds its priority,
    // and the loser is out of it.
    const between = (seat: number, ready: number[], over: Record<string, unknown> = {}) =>
      view({
        seats: [
          { id: ME, seat, ...over },
          { id: OTHER, seat: 1 - seat },
        ],
        turn: { priority_holder: 0 },
        match: { best_of: 3, sideboarding: { ready } },
      });
    expect(waitingOnViewer(between(0, []), ME)).toBe(true);
    expect(waitingOnViewer(between(0, [0]), ME)).toBe(false);
    expect(waitingOnViewer(between(1, [0], { eliminated: true }), ME)).toBe(true);
    expect(waitingOnViewer(between(1, [0, 1], { eliminated: true }), ME)).toBe(false);
  });
  it("is false while a bot plays the viewer's seat", () => {
    const seats = [{ id: ME, stand_in: { tier: "heuristic", since: "" } }, { id: OTHER }];
    const mine = { turn: { priority_holder: 0 }, pending_choices: [{ chooser: ME }] };
    expect(waitingOnViewer(view({ ...mine, seats }), ME)).toBe(false);
  });
  it("never signals a spectator, a finished game or an eliminated seat", () => {
    const mine = { turn: { priority_holder: 0 } };
    expect(waitingOnViewer(view(mine), null)).toBe(false);
    expect(waitingOnViewer(view({ ...mine, state: "ended" }), ME)).toBe(false);
    expect(waitingOnViewer(view({ ...mine, seats: [{ id: ME, eliminated: true }] }), ME)).toBe(
      false,
    );
    expect(waitingOnViewer(null, ME)).toBe(false);
  });
});

describe("shouldSignal", () => {
  const mine = view({ turn: { priority_holder: 0 } });
  it("needs a hidden tab", () => {
    expect(shouldSignal(mine, ME, true)).toBe(true);
    expect(shouldSignal(mine, ME, false)).toBe(false);
  });
});

describe("showTurnSignal", () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/icons/favicon.svg">';
    document.title = "CMD & CTRL";
    document.documentElement.style.setProperty("--bg", "#0b0a09");
    document.documentElement.style.setProperty("--accent", "#d9b45c");
    document.documentElement.style.setProperty("--fg", "#f1ece2");
  });
  it("dots the title and icon, then restores both exactly", () => {
    const clear = showTurnSignal(document);
    expect(document.title).toBe(SIGNAL_PREFIX + "CMD & CTRL");
    const href = document.querySelector('link[rel="icon"]')?.getAttribute("href") ?? "";
    expect(decodeURIComponent(href)).toContain("<circle");
    clear();
    expect(document.title).toBe("CMD & CTRL");
    expect(document.querySelector('link[rel="icon"]')?.getAttribute("href")).toBe(
      "/icons/favicon.svg",
    );
  });

  it("keeps the title of a page opened while it was on", () => {
    const clear = showTurnSignal(document);
    document.title = "Stats · CMD & CTRL";
    clear();
    expect(document.title).toBe("Stats · CMD & CTRL");
  });
});
