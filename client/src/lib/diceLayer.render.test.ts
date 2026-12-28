// @vitest-environment jsdom
//
// ADR 0121 §7, the rendered half: the dice layer draws a card's roll at
// the roller's seat, tumbles it, settles it on the server's number,
// reads it out once, and lets the strip's text cue show only then. The
// schedule itself is pinned in dice.test.ts.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { flushSync } from "svelte";

vi.mock("./sounds", async (importOriginal) => {
  const real = await importOriginal<typeof import("./sounds")>();
  return { ...real, play: vi.fn() };
});

import DiceLayer from "./components/board/DiceLayer.svelte";
import { play as playSound } from "./sounds";
import RevealBanner from "./components/board/RevealBanner.svelte";
import { DICE_FADE_MS, DICE_HOLD_MS, DICE_TUMBLE_MS } from "./dice";
import { DiceQueue } from "./diceQueue.svelte";
import type { GameView, LogEvent } from "./protocol";
import { resetSettings, updateSettings } from "./settings";
import { dockTestView } from "./test/dockView";
import { cleanup, render } from "./test/render.svelte";

function roll(seq: number, seat: number, results: number[], sides = 20): LogEvent {
  const dice = results.length === 1 ? `a d${sides}` : `${results.length}d${sides}`;
  return {
    seq,
    kind: "roll",
    seat,
    card_id: "ogre",
    text: `${seat === 0 ? "Me" : "Opp"} rolled ${dice} for Hoarding Ogre: ${results.join(", ")}`,
    sides,
    results,
  };
}

function flip(seq: number, seat: number, faces: string[], call?: "heads" | "tails"): LogEvent {
  return { seq, kind: "flip", seat, text: `Opp called heads: ${faces.join(", ")}`, faces, call };
}

function viewWith(log: LogEvent[]): GameView {
  return dockTestView({ log } as Partial<GameView>);
}

function boardWithAvatar(rect: { left: number; top: number; width: number; height: number }) {
  const board = document.createElement("div");
  board.getBoundingClientRect = () => new DOMRect(0, 0, 1000, 600);
  const avatar = document.createElement("div");
  avatar.setAttribute("data-seat-id", "opp");
  avatar.getBoundingClientRect = () => new DOMRect(rect.left, rect.top, rect.width, rect.height);
  board.appendChild(avatar);
  document.body.appendChild(board);
  return board;
}

let queue: DiceQueue;

beforeEach(() => {
  vi.useFakeTimers({
    toFake: [
      "Date",
      "setTimeout",
      "clearTimeout",
      "setInterval",
      "clearInterval",
      "requestAnimationFrame",
      "cancelAnimationFrame",
    ],
  });
  vi.setSystemTime(1_000_000);
  resetSettings();
  updateSettings("animations", "enabled", true);
  updateSettings("animations", "dice", true);
  updateSettings("animations", "speed", 1);
  updateSettings("accessibility", "reduceMotion", false);
  queue = new DiceQueue();
  vi.mocked(playSound).mockClear();
});

afterEach(() => {
  queue.dispose();
  cleanup();
  vi.useRealTimers();
});

function advance(ms: number) {
  vi.advanceTimersByTime(ms);
  flushSync();
}

function groups(root: ParentNode = document): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>(".dice-layer .group")];
}

function announcer(root: ParentNode = document): HTMLElement {
  return root.querySelector<HTMLElement>('.dice-announcer[role="status"][aria-live="polite"]')!;
}

function bareBoard(): HTMLElement {
  const board = document.createElement("div");
  board.getBoundingClientRect = () => new DOMRect(0, 0, 1000, 600);
  document.body.appendChild(board);
  return board;
}

function mountLayer(log: LogEvent[], board: HTMLElement = bareBoard()) {
  return render(DiceLayer as never, { view: viewWith(log), boardEl: board, queue });
}

describe("the dice layer", () => {
  it("never animates what was already in the log when it mounted", () => {
    const r = mountLayer([roll(1, 1, [14])]);
    expect(groups(r.container)).toHaveLength(0);
    advance(100);
    expect(announcer(r.container).textContent).toBe("");
  });

  it("is hidden from the accessibility tree, with an always-mounted announcer beside it", () => {
    const r = mountLayer([]);
    expect(r.container.querySelector(".dice-layer")?.getAttribute("aria-hidden")).toBe("true");
    expect(announcer(r.container)).not.toBeNull();
  });

  it("tumbles a new roll, settles it on the server's number, reads it once, then fades", () => {
    const board = boardWithAvatar({ left: 700, top: 20, width: 40, height: 40 });
    const r = mountLayer([], board);
    r.setProps({ view: viewWith([roll(5, 1, [14])]) });

    let [g] = groups(r.container);
    expect(g.dataset.dicePhase).toBe("tumble");
    expect(g.classList.contains("moving")).toBe(true);
    // Mid-tumble the face is never the result, and nothing is read out.
    expect(g.querySelector(".die")?.getAttribute("data-face")).not.toBe("14");
    expect(announcer(r.container).textContent).toBe("");

    advance(DICE_TUMBLE_MS);
    [g] = groups(r.container);
    expect(g.dataset.dicePhase).toBe("hold");
    expect(g.querySelector(".die")?.getAttribute("data-face")).toBe("14");
    expect(g.querySelector(".num")?.textContent).toBe("14");
    expect(g.querySelector(".caption")?.textContent?.trim()).toBe("d20");
    expect(announcer(r.container).textContent).toContain("Opp rolled a d20 for Hoarding Ogre: 14");

    advance(DICE_HOLD_MS);
    expect(groups(r.container)[0].dataset.dicePhase).toBe("fade");
    advance(DICE_FADE_MS);
    expect(groups(r.container)).toHaveLength(0);
    // Read once, not again on the next frame.
    r.setProps({
      view: viewWith([roll(5, 1, [14]), { seq: 6, kind: "step", seat: -1, text: "x" }]),
    });
    expect(announcer(r.container).querySelectorAll("p")).toHaveLength(1);
  });

  it("reads a roll made again after an undo, at the rewound seq (#8791)", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 1, [14])]) });
    advance(DICE_TUMBLE_MS + DICE_HOLD_MS + DICE_FADE_MS);
    r.setProps({ view: viewWith([]) });
    advance(1);
    r.setProps({ view: viewWith([roll(5, 1, [14])]) });
    advance(DICE_TUMBLE_MS);
    const read = [...announcer(r.container).querySelectorAll("p")];
    expect(read).toHaveLength(2);
    expect(read[1].textContent).toContain("Opp rolled a d20 for Hoarding Ogre: 14");
  });

  it("sits beside the roller's avatar, toward the centre of the table", () => {
    const board = boardWithAvatar({ left: 700, top: 20, width: 40, height: 40 });
    const r = mountLayer([], board);
    r.setProps({ view: viewWith([roll(5, 1, [3])]) });
    const [g] = groups(r.container);
    expect(g.classList.contains("below")).toBe(true);
    expect(parseFloat(g.style.top)).toBe(20 + 40 + 10);
    expect(g.dataset.diceSeat).toBe("1");
  });

  it("falls back to the edge of the strip when the avatar is not on screen", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 1, [3])]) });
    expect(groups(r.container)[0].classList.contains("strip")).toBe(true);
  });

  it("with motion off, shows the result settled at once and reads it at once", () => {
    updateSettings("animations", "dice", false);
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 0, [4], 6)]) });
    const [g] = groups(r.container);
    expect(g.dataset.dicePhase).toBe("hold");
    expect(g.classList.contains("moving")).toBe(false);
    expect(g.querySelector(".die")?.getAttribute("data-face")).toBe("4");
    expect(g.querySelectorAll(".pip")).toHaveLength(4);
    expect(announcer(r.container).textContent).toContain("rolled a d6");
    advance(DICE_HOLD_MS + DICE_FADE_MS);
    expect(groups(r.container)).toHaveLength(0);
  });

  it("is still when only the device asks for less motion", () => {
    vi.stubGlobal("matchMedia", (q: string) => ({ matches: q.includes("reduced-motion: reduce") }));
    try {
      const r = mountLayer([]);
      r.setProps({ view: viewWith([roll(5, 1, [14])]) });
      const [g] = groups(r.container);
      expect(g.dataset.dicePhase).toBe("hold");
      expect(g.querySelector(".die")?.getAttribute("data-face")).toBe("14");
      expect(announcer(r.container).textContent).toContain("14");
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("is still with the master switch off, even with the dice toggle on", () => {
    updateSettings("animations", "enabled", false);
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 0, [9])]) });
    expect(groups(r.container)[0].dataset.dicePhase).toBe("hold");
  });

  it("draws six dice of a bigger batch and a +N chip", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 0, [1, 2, 3, 4, 5, 6, 1, 2], 6)]) });
    const [g] = groups(r.container);
    expect(g.querySelectorAll(".die")).toHaveLength(6);
    expect(g.querySelector(".more")?.textContent).toBe("+2");
    expect(g.querySelector(".caption")?.textContent?.trim()).toBe("8d6");
  });

  it("spins a called coin and says won or lost once it lands", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([flip(5, 1, ["tails"], "heads")]) });
    let [g] = groups(r.container);
    expect(g.querySelector(".call")?.textContent).toBe("called heads");
    expect(g.querySelector(".verdict")).toBeNull();
    advance(DICE_TUMBLE_MS);
    [g] = groups(r.container);
    expect(g.querySelector(".verdict")?.textContent).toBe("lost");
    expect(g.querySelector(".caption")?.textContent?.trim()).toBe("tails");
  });

  it("plays two seats' rolls at once", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 0, [3]), roll(6, 1, [17])]) });
    expect(groups(r.container).map((g) => g.dataset.diceSeat)).toEqual(["0", "1"]);
  });
});

describe("the strip cue waits for the die", () => {
  it("shows a roll's line only once its die has settled", () => {
    const board = mountLayer([]);
    const strip = render(RevealBanner as never, { snap: viewWith([]), dice: queue });
    const next = viewWith([roll(5, 1, [14])]);
    board.setProps({ view: next });
    strip.setProps({ snap: next });
    expect(strip.container.querySelector(".random-line")).toBeNull();
    advance(DICE_TUMBLE_MS - 1);
    expect(strip.container.querySelector(".random-line")).toBeNull();
    advance(1);
    const line = strip.container.querySelector(".random-line");
    expect(line?.textContent).toContain("Hoarding Ogre: 14");
    // The dice layer's announcer reads it; the line is not a second live region.
    expect(line?.getAttribute("aria-live")).toBeNull();
  });

  it("shows it at once with motion off", () => {
    updateSettings("animations", "dice", false);
    const board = mountLayer([]);
    const strip = render(RevealBanner as never, { snap: viewWith([]), dice: queue });
    const next = viewWith([roll(5, 1, [14])]);
    board.setProps({ view: next });
    strip.setProps({ snap: next });
    expect(strip.container.querySelector(".random-line")).not.toBeNull();
  });

  it("shows it at once, as a live line, with no dice queue at all", () => {
    const strip = render(RevealBanner as never, { snap: viewWith([]), dice: null });
    strip.setProps({ snap: viewWith([roll(5, 1, [14])]) });
    const line = strip.container.querySelector(".random-line");
    expect(line).not.toBeNull();
    expect(line?.getAttribute("aria-live")).toBe("polite");
  });
});

// ADR 0121 PR 5: the opening roll's dice go through the same queue, are
// drawn at the roller's seat, raise no strip cue (the `opening roll`
// banner shows them), and stay settled by their seats until the choice.
describe("the opening roll's dice", () => {
  function openingDie(seq: number, seat: number, result: number): LogEvent {
    return {
      seq,
      kind: "roll",
      seat,
      text: `${seat === 0 ? "Me" : "Opp"} rolled a d20: ${result}`,
      sides: 20,
      results: [result],
    };
  }
  const open = { rounds: [{ seats: [0, 1], rolls: [] }] };
  function rollView(log: LogEvent[], opening: unknown = open): GameView {
    return dockTestView({ log, opening_roll: opening } as Partial<GameView>);
  }

  it("tumbles at the seat, then stays settled instead of fading while the roll is open", () => {
    const board = boardWithAvatar({ left: 700, top: 20, width: 40, height: 40 });
    const r = render(DiceLayer as never, { view: rollView([]), boardEl: board, queue });
    r.setProps({ view: rollView([openingDie(3, 1, 17)]) });
    let [g] = groups(r.container);
    expect(g.dataset.dicePhase).toBe("tumble");
    expect(g.dataset.diceSeat).toBe("1");

    advance(DICE_TUMBLE_MS + DICE_HOLD_MS + DICE_FADE_MS + 5_000);
    [g] = groups(r.container);
    expect(g, "the die is still at the seat").toBeDefined();
    expect(g.dataset.dicePhase).toBe("hold");
    expect(g.classList.contains("fading")).toBe(false);
    expect(g.querySelector(".die")?.getAttribute("data-face")).toBe("17");

    // The choice closes the roll: the standings go.
    r.setProps({ view: dockTestView({ log: [openingDie(3, 1, 17)] } as Partial<GameView>) });
    expect(groups(r.container)).toHaveLength(0);
  });

  it("draws dice already rolled settled when it mounts mid-roll (a reconnect)", () => {
    const r = render(DiceLayer as never, {
      view: rollView([openingDie(3, 0, 8), openingDie(4, 1, 12)]),
      boardEl: bareBoard(),
      queue,
    });
    const gs = groups(r.container);
    expect(gs.map((g) => g.dataset.dicePhase)).toEqual(["hold", "hold"]);
    expect(gs.map((g) => g.querySelector(".die")?.getAttribute("data-face"))).toEqual(["8", "12"]);
    expect(gs.every((g) => !g.classList.contains("moving"))).toBe(true);
  });

  it("shows a seat's reroll in place of its first die", () => {
    const r = render(DiceLayer as never, {
      view: rollView([openingDie(3, 0, 15), openingDie(4, 1, 15)]),
      boardEl: bareBoard(),
      queue,
    });
    r.setProps({
      view: rollView([openingDie(3, 0, 15), openingDie(4, 1, 15), openingDie(6, 1, 2)]),
    });
    const forSeat1 = groups(r.container).filter((g) => g.dataset.diceSeat === "1");
    expect(forSeat1).toHaveLength(1);
    expect(forSeat1[0].dataset.diceKey).toBe("seq:6");
  });

  it("raises no strip cue", () => {
    const board = mountLayer([]);
    const strip = render(RevealBanner as never, { snap: rollView([]), dice: queue });
    const next = rollView([openingDie(3, 1, 17)]);
    board.setProps({ view: next });
    strip.setProps({ snap: next });
    advance(DICE_TUMBLE_MS + DICE_HOLD_MS);
    expect(strip.container.querySelector(".random-line")).toBeNull();
    // It is still read out, once, by the layer's announcer.
    expect(announcer(board.container).textContent).toContain("Opp rolled a d20: 17");
  });
});

// ADR 0121 §5: a die rolled at the table from the ⋯ menu.
function tableRoll(seq: number, rollID: number, result = 14): LogEvent {
  return {
    seq,
    kind: "table_roll",
    seat: 1,
    text: `Opp rolled a d20 at the table: ${result}`,
    sides: 20,
    results: [result],
    roll_id: rollID,
  };
}

describe("the sound (#4450)", () => {
  const sounds = () => vi.mocked(playSound).mock.calls.map((c) => c[0]);

  it("rattles once as a die starts to tumble, and rings once for a coin", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 1, [3, 9], 12), flip(6, 0, ["heads", "tails"])]) });
    expect(sounds()).toEqual(["dice_roll", "coin_flip"]);
    advance(DICE_TUMBLE_MS + DICE_HOLD_MS + DICE_FADE_MS);
    r.setProps({
      view: viewWith([
        roll(5, 1, [3, 9], 12),
        flip(6, 0, ["heads", "tails"]),
        { seq: 7, kind: "step", seat: -1, text: "x" },
      ]),
    });
    advance(1);
    expect(sounds()).toEqual(["dice_roll", "coin_flip"]);
  });

  it("sounds nothing for what was already in the log when it mounted", () => {
    mountLayer([roll(1, 1, [14]), flip(2, 0, ["tails"])]);
    advance(DICE_TUMBLE_MS);
    expect(playSound).not.toHaveBeenCalled();
  });

  it("a seat's second roll sounds when its own tumble starts, not before", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([roll(5, 1, [3]), roll(6, 1, [11])]) });
    expect(sounds()).toEqual(["dice_roll"]);
    // A burst of two: each gets max(400 ms, 2.5 s / 2) on screen, then
    // its fade, and the next starts when it is gone.
    advance(1250 + DICE_FADE_MS - 1);
    expect(sounds()).toEqual(["dice_roll"]);
    advance(1);
    expect(sounds()).toEqual(["dice_roll", "dice_roll"]);
  });

  it("with motion off it still sounds, at once", () => {
    updateSettings("animations", "dice", false);
    const r = mountLayer([]);
    r.setProps({ view: viewWith([flip(5, 1, ["heads"])]) });
    expect(sounds()).toEqual(["coin_flip"]);
  });

  it("a table roll sounds once, even when an undo moves its line", () => {
    const r = mountLayer([]);
    r.setProps({ view: viewWith([tableRoll(5, 1)]) });
    r.setProps({ view: viewWith([tableRoll(4, 1)]) });
    advance(DICE_TUMBLE_MS);
    expect(sounds()).toEqual(["dice_roll"]);
  });
});

describe("a table roll", () => {
  it("tumbles at the roller's seat and is read out once, even when an undo moves its line", () => {
    const board = boardWithAvatar({ left: 700, top: 20, width: 40, height: 40 });
    const r = mountLayer([], board);
    r.setProps({ view: viewWith([roll(4, 0, [3], 6), tableRoll(5, 1)]) });
    const keys = groups(r.container).map((g) => g.dataset.diceKey);
    expect(keys).toContain("table:1");
    const g = groups(r.container).find((x) => x.dataset.diceKey === "table:1")!;
    expect(g.dataset.diceSeat).toBe("1");
    expect(g.dataset.dicePhase).toBe("tumble");

    // Another seat undoes their roll from before it: the server writes
    // the table roll's line again, at seq 4. Same roll, not a new one.
    r.setProps({ view: viewWith([tableRoll(4, 1)]) });
    expect(groups(r.container).map((x) => x.dataset.diceKey)).toEqual(["table:1"]);
    advance(DICE_TUMBLE_MS);
    expect(announcer(r.container).textContent).toContain("Opp rolled a d20 at the table: 14");
    advance(DICE_HOLD_MS + DICE_FADE_MS);
    expect(groups(r.container)).toHaveLength(0);
    // A second undo moves it again, after it was read: nothing plays,
    // nothing is read again.
    r.setProps({
      view: viewWith([tableRoll(3, 1), { seq: 4, kind: "step", seat: -1, text: "x" }]),
    });
    advance(1);
    expect(groups(r.container)).toHaveLength(0);
    expect(
      [...announcer(r.container).querySelectorAll("p")].filter((p) =>
        p.textContent?.includes("at the table"),
      ),
    ).toHaveLength(1);
  });
});
