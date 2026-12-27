// @vitest-environment jsdom
//
// #8912: the same key pressed twice. A tapped land moves to another pile
// and a scried card to the other list; the element with the keyboard focus
// is destroyed, and with the focus on the page the next Space was Pass and
// the next Enter was Done. The focus stays on the card, or goes to the
// next control in the list. A focus the mouse left behind is let go.
//
// jsdom counts every focus as `:focus-visible`; `byMouse` says otherwise.

import { tick } from "svelte";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import BattlefieldRow from "./components/board/BattlefieldRow.svelte";
import ManaSourcePicker from "./components/board/ManaSourcePicker.svelte";
import SideboardingSheet from "./components/board/SideboardingSheet.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import type { ActionType, CardView, GameView, MatchPoolView, PendingChoiceView } from "./protocol";
import { defaultSettings, settings } from "./settings";
import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import { dockTestView } from "./test/dockView";
import { cleanup, click, render } from "./test/render.svelte";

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
  resetDock();
  resetModals();
});
afterEach(cleanup);

/** The focus came from a click: the element matches no :focus-visible. */
function byMouse(el: HTMLElement): void {
  const matches = el.matches.bind(el);
  el.matches = (s: string) => (s === ":focus-visible" ? false : matches(s));
}

async function settle(): Promise<void> {
  await tick();
  await tick();
}

const focused = () => document.activeElement as HTMLElement;
const focusedName = () => focused().getAttribute("aria-label") ?? focused().tagName;

describe("a card that changes piles keeps the focus", () => {
  const land = (id: string, tapped = false): CardView => ({
    instance_id: id,
    name: "Island",
    owner: "me",
    controller: "me",
    type_line: "Basic Land — Island",
    battle_x: Number(id.slice(1)),
    tapped,
  });

  function strip(cards: CardView[], token = false) {
    return render(
      BattlefieldRow as never,
      {
        label: token ? "creatures" : "lands",
        cards,
        viewerID: "me",
        strip: !token,
        onCardClick: () => {},
        onGroupClick: () => {},
      } as never,
    );
  }
  const tile = (c: HTMLElement, id: string) =>
    c.querySelector<HTMLElement>(`.card[data-instance-id="${id}"]`)!;

  it("a tapped land, in its new pile", async () => {
    const r = strip([land("i1"), land("i2")]);
    const before = tile(r.container, "i2");
    before.focus();
    r.setProps({ cards: [land("i1"), land("i2", true)] } as never);
    await settle();
    expect(before.isConnected).toBe(false);
    expect(focused()).toBe(tile(r.container, "i2"));
  });

  it("not one that was only clicked", async () => {
    const r = strip([land("i1"), land("i2")]);
    tile(r.container, "i2").focus();
    byMouse(tile(r.container, "i2"));
    r.setProps({ cards: [land("i1"), land("i2", true)] } as never);
    await settle();
    expect(focused()).toBe(document.body);
  });

  it("nor from a control that took the focus meanwhile", async () => {
    const other = document.createElement("button");
    document.body.appendChild(other);
    const r = strip([land("i1"), land("i2")]);
    tile(r.container, "i2").focus();
    r.setProps({ cards: [land("i1"), land("i2", true)] } as never);
    other.focus();
    await settle();
    expect(focused()).toBe(other);
  });

  it("a token that joins a group, on the group's card", async () => {
    const goblin = (id: string, tapped: boolean): CardView => ({
      ...land(id, tapped),
      name: "Goblin",
      type_line: "Token Creature — Goblin",
      is_token: true,
    });
    const r = strip([goblin("g1", false), goblin("g2", false), goblin("g3", true)], true);
    tile(r.container, "g3").focus();
    r.setProps({
      cards: [goblin("g1", false), goblin("g2", false), goblin("g3", false)],
    } as never);
    await settle();
    expect(r.container.querySelectorAll(".card")).toHaveLength(1);
    expect(focused()).toBe(r.container.querySelector(".card"));
  });

  it("the mana picker gives it back to the land", async () => {
    const dual: CardView = {
      ...land("i1"),
      name: "Volcanic Island",
      mana_abilities: [
        { index: 0, label: "Add {U}", produced: "{U}", tap_cost: true },
        { index: 1, label: "Add {R}", produced: "{R}", tap_cost: true },
      ],
    };
    const row = strip([dual]);
    const view = dockTestView();
    view.battlefield.cards = [dual];
    const picked: number[] = [];
    const picker = render(
      ManaSourcePicker as never,
      {
        view,
        open: { cardID: "i1", anchor: { left: 0, top: 0, right: 10, bottom: 10 } },
        onPick: (_c: CardView, i: number) => picked.push(i),
        onClose: () => queueMicrotask(() => picker.destroy()),
      } as never,
    );
    await settle();
    const red = [...picker.container.querySelectorAll<HTMLElement>("button")].at(-1)!;
    red.focus();
    click(red);
    await settle();
    expect(picked).toEqual([1]);
    expect(focused()).toBe(tile(row.container, "i1"));
  });
});

describe("a card moved between two lists by a button", () => {
  const card = (id: string, name: string): CardView =>
    ({ instance_id: id, name, owner: "me", controller: "me" }) as CardView;

  function prompt(choice: Partial<PendingChoiceView>): void {
    render(
      ChoiceDockHarness as never,
      {
        snap: dockTestView({
          pending_choices: [
            { id: "c1", chooser: "me", from_player: "me", reason: "", options: [], ...choice },
          ],
        } as unknown as Partial<GameView>),
        viewerID: "me",
        sendAction: (_t: ActionType) => {},
        lastError: null,
      } as never,
    );
  }
  function press(name: string): void {
    const b = [...document.querySelectorAll<HTMLElement>("button")].find(
      (x) => (x.getAttribute("aria-label") ?? x.textContent?.trim()) === name,
    );
    if (!b) throw new Error(`no button "${name}"`);
    b.focus();
    click(b);
  }
  const three = [card("a", "Island"), card("b", "Forest"), card("c", "Swamp")];

  it("scry: the next card's button, then the last card's own way back", async () => {
    prompt({ kind: "scry", options: three.slice(0, 2) });
    press("put Island on the bottom");
    await settle();
    expect(focusedName()).toBe("put Forest on the bottom");
    press("put Forest on the bottom");
    await settle();
    expect(focusedName()).toBe("keep Forest on top");
  });

  it("surveil: the last in the list goes with its card", async () => {
    prompt({ kind: "surveil", options: three });
    press("put Swamp into your graveyard");
    await settle();
    expect(focusedName()).toBe("keep Swamp on top");
  });

  it("the ↑ button: with the card, and with the place once it is at the top", async () => {
    prompt({ kind: "scry", options: three });
    press("move Swamp up");
    await settle();
    expect(focusedName()).toBe("move Swamp up");
    press("move Swamp up");
    await settle();
    expect(focusedName()).toBe("move Island up");
  });

  it("leaves the focus alone after a mouse click", async () => {
    prompt({ kind: "scry", options: three });
    const b = document.querySelector<HTMLElement>('[aria-label="put Island on the bottom"]')!;
    b.focus();
    byMouse(b);
    click(b);
    await settle();
    expect(focusedName()).not.toContain("Forest");
    expect(focusedName()).not.toContain("Island");
  });

  it("sideboarding: the next line's button", async () => {
    const pool = {
      seat: 1,
      player_id: "me",
      deck: three,
      sideboard: [card("d", "Shock")],
      registered: three.map((c) => c.instance_id),
    } as MatchPoolView;
    const sideboarding = {
      deadline: "2026-11-11T00:03:00Z",
      seconds_left: 125,
      ready: [],
      chooser_seat: 0,
      deck_min: 60,
      sideboard_max: 15,
      pools: [pool],
    };
    const none = () => {};
    render(
      SideboardingSheet as never,
      {
        match: { best_of: 3, game: 1, wins: [0, 0], games: [], sideboarding },
        sideboarding,
        pool,
        seats: [],
        viewerSeat: 1,
        onSetDeck: none,
        onChoosePlayFirst: none,
        onReady: none,
        onConcedeMatch: none,
        onHide: none,
      } as never,
    );
    const names = [...document.querySelectorAll('[aria-label$="to your sideboard"]')].map(
      (b) => b.getAttribute("aria-label")!,
    );
    press(names[0]);
    await settle();
    expect(focusedName()).toBe(names[1]);
  });
});
