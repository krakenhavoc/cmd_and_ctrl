// @vitest-environment jsdom
//
// The first component render test on this client (#689), and the one
// #624 wanted and could not have: the refusal line inside
// ChoicePromptModal.
//
// `choiceRejection.ts` already pins WHICH error belongs to the prompt,
// as a pure function, and that test stays the cheaper one. What it
// cannot say is that the decision reaches the player: that the message
// is rendered at all, that it is announced (`role="alert"` — a refusal
// that appears silently under a full-screen backdrop is a refusal the
// player does not know about), and that it appears only once they have
// answered. All three live in the markup, so they need a DOM.
//
// ADR 0111 PR 5: pay_unless without picks is answered inline in the
// action dock now, so the refusal is drawn in the dock's prompt area,
// inside the request's dialog. The harness mounts the real dock.

import { describe, it, expect, afterEach, beforeEach } from "vitest";

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import type { ActionType, GameView } from "./protocol";
import { render, click, cleanup } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  resetDock();
  resetModals();
});
afterEach(cleanup);

// A snapshot with one pay_unless prompt addressed to "me". pay_unless
// is the cheapest kind to stand up — two buttons, no card grid — and
// the rejection line is shared by every kind.
const snapWithPrompt = (): GameView =>
  ({
    id: "g",
    state: "active",
    seats: [
      { id: "me", name: "Me" },
      { id: "them", name: "Them" },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { number: 3, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    mulligans_open: false,
    pending_choices: [
      {
        id: "choice-1",
        kind: "pay_unless",
        chooser: "me",
        from_player: "me",
        pay_cost: "{2}",
        reason: "Pay {2} or Propaganda stops the attack",
        options: [],
      },
    ],
  }) as unknown as GameView;

interface Sent {
  type: ActionType;
  params?: unknown;
}

function mountPrompt(): {
  container: HTMLElement;
  sent: Sent[];
  setProps: (next: Record<string, unknown>) => void;
} {
  const sent: Sent[] = [];
  const view = render(
    ChoiceDockHarness as never,
    {
      snap: snapWithPrompt(),
      viewerID: "me",
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      lastError: null,
    } as never,
  );
  return { container: view.container, sent, setProps: view.setProps as never };
}

const alertText = (container: HTMLElement): string | null =>
  container.querySelector('[role="alert"]')?.textContent?.replace(/\s+/g, " ").trim() ?? null;

describe("a prompt from a commander in the command zone", () => {
  // Inalla's eminence asks from the command zone.
  it("names the commander, not a nameless trigger", () => {
    const snap = snapWithPrompt();
    snap.seats[0].command = {
      kind: "command",
      count: 1,
      cards: [{ instance_id: "inalla", name: "Inalla, Archmage Ritualist" }],
    } as never;
    snap.pending_choices![0].source = "inalla";
    const { container } = render(
      ChoiceDockHarness as never,
      { snap, viewerID: "me", sendAction: () => {}, lastError: null } as never,
    );
    const text = container.textContent?.replace(/\s+/g, " ") ?? "";
    expect(text).toContain("let Inalla, Archmage Ritualist do its thing");
    expect(text).not.toContain("Triggered ability");
  });
});

describe("ChoicePromptModal — the server's refusal of the open prompt", () => {
  it("renders the prompt for the choice addressed to the viewer", () => {
    const { container } = mountPrompt();

    // The dock's dialog keeps the modal's name: the reason.
    const dialog = container.querySelector(
      '[role="dialog"][aria-label="Pay {2} or Propaganda stops the attack"]',
    );
    expect(dialog).not.toBeNull();
    expect(dialog?.closest('section[aria-label="actions"]')).not.toBeNull();
    // Not a modal: no backdrop.
    expect(container.querySelector(".prompt-backdrop")).toBeNull();
    // Nothing has been refused yet, so nothing is announced.
    expect(alertText(container)).toBeNull();
  });

  it("stays silent about an error that arrived before the player answered", () => {
    const { container, setProps } = mountPrompt();

    // A refusal of some other action entirely — the board's toast owns
    // this one. The modal must not claim it.
    setProps({
      lastError: { code: "illegal_action", message: "not your priority", at: new Date() },
    });

    expect(alertText(container)).toBeNull();
  });

  it("announces the refusal in a role=alert line once the answer is refused", () => {
    const { container, sent, setProps } = mountPrompt();

    const pay = [...container.querySelectorAll("button")].find((b) =>
      /Pay \{2\}/.test(b.textContent ?? ""),
    );
    expect(pay, "the pay button should be rendered").toBeTruthy();
    click(pay!);

    // The answer went out, and it named this prompt.
    expect(sent).toHaveLength(1);
    expect(sent[0].type).toBe("resolve_choice");
    expect(sent[0].params).toMatchObject({ choice_id: "choice-1", apply: true });

    // The server refuses it. The prompt is still open, so the reason
    // has to be readable here, next to the buttons that answer it.
    setProps({
      lastError: { code: "cannot_pay", message: "not enough mana in pool", at: new Date() },
    });

    const shown = alertText(container);
    expect(shown).toContain("Not accepted");
    expect(shown).toContain("not enough mana in pool");
  });

  it("keeps the prompt open and answerable after a refusal", () => {
    const { container, sent, setProps } = mountPrompt();

    click(
      [...container.querySelectorAll("button")].find((b) => /Pay \{2\}/.test(b.textContent ?? ""))!,
    );
    setProps({
      lastError: { code: "cannot_pay", message: "not enough mana in pool", at: new Date() },
    });

    // The whole point of showing the refusal in place: the player gets
    // another go without the modal closing out from under them.
    const decline = [...container.querySelectorAll("button")].find((b) =>
      /Don't pay/.test(b.textContent ?? ""),
    );
    expect(decline, "the decline button should still be rendered").toBeTruthy();
    click(decline!);

    expect(sent).toHaveLength(2);
    expect(sent[1].params).toMatchObject({ choice_id: "choice-1", apply: false });
  });
});
