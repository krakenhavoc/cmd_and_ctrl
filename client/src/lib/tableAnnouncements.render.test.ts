// @vitest-environment jsdom
//
// tableAnnouncements.render.test.ts: what the action dock tells a screen
// reader on its own. A turn is read out when it begins, once, and a question
// that opens while the focus is elsewhere on the table is read out too.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import ActionDock from "./components/board/ActionDock.svelte";
import PhaseDisplay from "./components/board/PhaseDisplay.svelte";
import { _resetForTests as resetDock, pushDockRequest, type DockRequest } from "./dock";
import type { GameView, PlayerView, TurnView } from "./protocol";
import { defaultSettings, settings } from "./settings";
import { cleanup, flushSync, render } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  (globalThis as Record<string, unknown>).ResizeObserver ??= FakeObserver;
  settings.set(defaultSettings());
  resetDock();
});
afterEach(() => {
  cleanup();
  document.body.replaceChildren();
});

const seats = [
  { id: "a", name: "Alice", seat: 0 },
  { id: "b", name: "Bob", seat: 1 },
] as unknown as PlayerView[];
const turn = (over: Partial<TurnView> = {}): TurnView => ({
  seq: 5,
  number: 3,
  active_seat: 0,
  priority_holder: 0,
  phase: "beginning",
  step: "upkeep",
  ...over,
});

describe("the turn announcer", () => {
  const mount = (props: Record<string, unknown> = {}) => {
    const r = render(
      PhaseDisplay as never,
      { turn: turn(), seats, mulligansOpen: false, viewerId: "a", ...props } as never,
    );
    const said = () => r.container.querySelector("[data-turn-announcer]")?.textContent?.trim();
    const set = (p: Record<string, unknown>) => r.setProps(p as never);
    return { r, said, set };
  };

  it("reads a turn out when it begins, and says no more on its later steps", () => {
    const { r, said, set } = mount();
    expect(said()).toBe("");
    set({ turn: turn({ seq: 6, active_seat: 1 }) });
    expect(said()).toBe("Bob's turn, round 3");
    const line = r.container.querySelector("[data-turn-announcer] span");
    set({ turn: turn({ seq: 6, active_seat: 1, step: "draw" }) });
    expect(r.container.querySelector("[data-turn-announcer] span")).toBe(line);
    set({ turn: turn({ seq: 7, number: 4 }) });
    expect(said()).toBe("Your turn, round 4");
  });

  it("reads out the first turn once the opening hands are kept", () => {
    const { said, set } = mount({ mulligansOpen: true });
    expect(said()).toBe("");
    set({ mulligansOpen: false });
    expect(said()).toBe("Your turn, round 3");
  });
});

describe("the question announcer", () => {
  const ask = () =>
    pushDockRequest({
      rank: "choice",
      label: "Rhystic Study — pay {1}?",
      question: "Rhystic Study — pay {1}?",
      primary: { id: "pay", label: "Pay {1}", onPress: () => {} },
    });
  const mount = () => {
    const view = {
      id: "g1",
      state: "active",
      seats: seats.map((s) => ({ ...s, life: 40, mana_pool: [], hand: { cards: [], count: 0 } })),
      battlefield: { cards: [], count: 0 },
      stack_items: [],
      turn: turn(),
      mulligans_open: false,
    } as unknown as GameView;
    const { container } = render(
      ActionDock as never,
      {
        view,
        viewerID: "a",
        onPassPriority: () => {},
        onPassTurn: () => {},
        onToggleAutopass: () => {},
      } as never,
    );
    return () => container.querySelector("[data-ask-announcer]")?.textContent;
  };

  it("reads a question out when the focus stays on the board", () => {
    const card = document.createElement("button");
    document.body.append(card);
    const said = mount();
    card.focus();
    const handle = ask();
    flushSync();
    expect(document.activeElement).toBe(card);
    expect(said()).toBe("Waiting for you: Rhystic Study — pay {1}?");
    handle.close();
    flushSync();
    expect(said()).toBe("");
  });

  it("stays quiet when the question takes the focus itself", () => {
    const said = mount();
    ask();
    flushSync();
    expect(document.activeElement?.textContent).toContain("Pay {1}");
    expect(said()).toBe("");
  });

  // #9285: Enter on Done answered the first question, and the same button,
  // with the focus still on it, was the second question's "Shuffle".
  const yesNo = (key: string, label: string, answer: string, hint?: string): DockRequest => ({
    rank: "choice",
    key,
    label,
    question: label,
    hint,
    focus: "dialog",
    primary: { id: "yes", label: answer, onPress: () => {} },
  });
  const dialog = () => document.querySelector('[role="dialog"]');
  const primary = () => document.querySelector<HTMLButtonElement>(".request-primary")!;

  it("moves the focus off the button when the next question takes it over, and reads it out", () => {
    const said = mount();
    const h = pushDockRequest(yesNo("c1", "Order the cards", "Done"));
    flushSync();
    primary().focus();
    h.update(yesNo("c2", "Shuffle your library?", "Shuffle"));
    flushSync();
    expect(primary().textContent).toContain("Shuffle");
    expect(document.activeElement).toBe(dialog());
    expect(said()).toBe("Waiting for you: Shuffle your library?");
  });

  it("does so for one question closing as another opens", () => {
    const said = mount();
    const h = pushDockRequest({ ...yesNo("c1", "Order", "Done"), focus: "primary" });
    flushSync();
    expect(document.activeElement).toBe(primary());
    h.close();
    pushDockRequest({ ...yesNo("c2", "Pay {1}?", "Pay {1}"), focus: "primary" });
    flushSync();
    expect(document.activeElement).toBe(dialog());
    expect(said()).toBe("Waiting for you: Pay {1}?");
  });

  it("tells two questions with the same words apart, and reads both", () => {
    mount();
    const line = () => document.querySelector("[data-ask-announcer] span");
    const h = pushDockRequest(yesNo("c1", "Pay {1}?", "Pay"));
    flushSync();
    primary().focus();
    h.update(yesNo("c2", "Pay {1}?", "Pay"));
    flushSync();
    expect(document.activeElement).toBe(dialog());
    const second = line();
    expect(second?.textContent).toBe("Waiting for you: Pay {1}?");
    // Answered with Y this time: the dialog has the focus already.
    h.update(yesNo("c3", "Pay {1}?", "Pay"));
    flushSync();
    expect(line()?.textContent).toBe("Waiting for you: Pay {1}?");
    expect(line()).not.toBe(second);
  });

  it("leaves the focus and the line alone when the same question is redrawn", () => {
    mount();
    const h = pushDockRequest(yesNo("c1", "Pay {1}?", "Pay"));
    flushSync();
    primary().focus();
    const line = document.querySelector("[data-ask-announcer] span");
    h.update(yesNo("c1", "Pay {1}?", "Pay", "a new hint"));
    flushSync();
    expect(document.activeElement).toBe(primary());
    expect(document.querySelector("[data-ask-announcer] span")).toBe(line);
  });
});
