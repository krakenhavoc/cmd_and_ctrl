// @vitest-environment jsdom
//
// costSheets.render.test.ts — ADR 0111 Delivery PR 6 (S56, #1958). Every
// cost picker Board.svelte mounts during a cast or an activation is a
// sheet that grows up out of the action dock (owner decision 2), no
// longer a centred modal over a blurred board. For each one: it opens
// as a `.dock-sheet` inside region "actions", in a non-modal dialog
// named as the modal was; its confirm is the action bar's primary and
// its Cancel (Back, for the division) the bar's secondary, each sending
// what the modal's footer sent; no backdrop and no `aria-modal` is
// left; and Enter confirms and Escape cancels through the dock's one key
// handler (the pickers' own document listeners are gone).
//
// (The X picker is pinned by dockSheet.render.test.ts.)

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import type { Component } from "svelte";

vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: vi.fn(async () => ({ ok: true, cost: "{2}", plan: [] })),
}));

import PhyrexianCostModal from "./components/board/PhyrexianCostModal.svelte";
import SacrificeCostModal from "./components/board/SacrificeCostModal.svelte";
import CrewCostModal from "./components/board/CrewCostModal.svelte";
import CounterCostModal from "./components/board/CounterCostModal.svelte";
import FacePickerModal from "./components/board/FacePickerModal.svelte";
import AlternativeCostModal from "./components/board/AlternativeCostModal.svelte";
import AltCostPaymentModal from "./components/board/AltCostPaymentModal.svelte";
import DiscardCostModal from "./components/board/DiscardCostModal.svelte";
import DivideDamageModal from "./components/board/DivideDamageModal.svelte";
import TapCostModal from "./components/board/TapCostModal.svelte";
import DelveCostModal from "./components/board/DelveCostModal.svelte";
import ModePickerModal from "./components/board/ModePickerModal.svelte";
import PaperPaymentModal from "./components/board/PaperPaymentModal.svelte";
import DockHarness from "./test/DockHarness.svelte";
import { _resetForTests as resetDock } from "./dock";
import { _resetForTests as resetModals } from "./modalLayers";
import { defaultSettings, settings } from "./settings";
import { isZoomPinned } from "./touchInspect";
import type { CardView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";
import {
  barPrimary,
  barSecondaries,
  dockDialog,
  dockRegion,
  nameOf,
  pressKey,
  sheetPanel,
} from "./test/dockView";

beforeEach(() => {
  settings.set(defaultSettings());
  resetDock();
  resetModals();
});
afterEach(cleanup);

const card = (id: string, name: string, extra: Partial<CardView> = {}): CardView =>
  ({ instance_id: id, name, owner: "me", controller: "me", ...extra }) as CardView;

interface Calls {
  confirmed: unknown[][];
  cancelled: number;
}

interface Case {
  title: string;
  component: Component<never>;
  props: (c: Calls) => Record<string, unknown>;
  // The dialog's name: the modal's heading without its source tag.
  dialog: string;
  // The primary's name once `pick` has run.
  primary: string;
  cancel?: string;
  // Clicks in the sheet that make the confirm enabled, if it starts off.
  pick?: (sheet: HTMLElement) => void;
  // What onConfirm receives.
  confirms: unknown[];
}

const ox = card("ox", "Ox", { power: 3, toughness: 3 });
const elk = card("elk", "Elk", { power: 2, toughness: 2 });
const TRUTHS_PROMPT = {
  slots: [
    { symbol: "{B}", options: ["B"] },
    { symbol: "{1}", options: ["W", "U", "B", "R", "G", "C"] },
    { symbol: "{1}", options: ["W", "U", "B", "R", "G", "C"] },
  ],
};

const firstOption = (sheet: HTMLElement): void =>
  click(sheet.querySelector<HTMLElement>(".prompt-options .prompt-opt")!);

const CASES: Case[] = [
  {
    title: "the Phyrexian mana stepper",
    component: PhyrexianCostModal as never,
    props: (c) => ({
      gameID: "g1",
      card: card("dm", "Dismember", { mana_cost: "{1}{B/P}{B/P}" }),
      symbols: 2,
      life: 20,
      onConfirm: (n: number) => c.confirmed.push([n]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Phyrexian mana for Dismember",
    primary: "Cast",
    confirms: [0],
  },
  {
    title: "the sacrifice picker",
    component: SacrificeCostModal as never,
    props: (c) => ({
      source: card("altar", "Ashnod's Altar"),
      label: "a creature",
      options: [ox, elk],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Ashnod's Altar",
    primary: "Sacrifice",
    pick: firstOption,
    confirms: [["ox"]],
  },
  {
    title: "the alternative-cost tap picker",
    component: SacrificeCostModal as never,
    props: (c) => ({
      source: card("cure", "Orim's Cure"),
      label: "an untapped creature you control",
      options: [ox],
      verb: "Tap",
      castName: "Orim's Cure",
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Orim's Cure",
    primary: "Tap",
    pick: firstOption,
    confirms: [["ox"]],
  },
  {
    title: "the crew picker",
    component: CrewCostModal as never,
    props: (c) => ({
      card: card("cart", "Smuggler's Copter"),
      ability: { index: 0, crew_cost: 1 },
      options: [ox],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Smuggler's Copter",
    primary: "Crew",
    pick: firstOption,
    confirms: [["ox"]],
  },
  {
    // #2695 (CR 702.171a): a Mount's saddle ability is crew's picker with
    // its own word, over the other creatures the server lists.
    title: "the saddle picker",
    component: CrewCostModal as never,
    props: (c) => ({
      card: card("mount", "Gilded Ghoda"),
      ability: { index: 0, crew_cost: 1, saddle: true },
      options: [ox],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Gilded Ghoda",
    primary: "Saddle",
    pick: firstOption,
    confirms: [["ox"]],
  },
  {
    // S82: Mossbridge Troll's keyword-less total-power cost is the same
    // picker, worded as the tap it is.
    title: "the total-power tap picker",
    component: CrewCostModal as never,
    props: (c) => ({
      card: card("troll", "Mossbridge Troll"),
      ability: { index: 0, crew_cost: 1, tap_power: true },
      options: [ox],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Mossbridge Troll",
    primary: "Tap",
    pick: firstOption,
    confirms: [["ox"]],
  },
  {
    title: "the counter-cost picker",
    component: CounterCostModal as never,
    props: (c) => ({
      card: card("hok", "Heart of Kiran"),
      ability: {
        index: 0,
        counter_cost_kind: "loyalty",
        counter_cost_n: 1,
        counter_cost_options: [
          { card_id: "pw1", kinds: [{ kind: "loyalty", count: 4 }] },
          { card_id: "pw2", kinds: [{ kind: "loyalty", count: 3 }] },
        ],
      },
      board: [card("pw1", "Nissa"), card("pw2", "Jace")],
      onConfirm: (choices: unknown[]) => c.confirmed.push([choices]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Heart of Kiran",
    primary: "Remove",
    pick: firstOption,
    confirms: [[{ cardID: "pw1", kind: "loyalty", count: 4, n: 1 }]],
  },
  {
    // #3987: "Remove two counters from Ghost-Spider" — the among
    // stepper over the source's own kinds.
    title: "the self any-kinds counter picker",
    component: CounterCostModal as never,
    props: (c) => ({
      card: card("gs", "Ghost-Spider"),
      ability: {
        index: 0,
        counter_cost_n: 2,
        counter_cost_self: true,
        counter_cost_among: true,
        counter_cost_options: [
          {
            card_id: "gs",
            kinds: [
              { kind: "+1/+1", count: 1 },
              { kind: "shield", count: 1 },
            ],
          },
        ],
      },
      board: [card("gs", "Ghost-Spider")],
      onConfirm: (choices: unknown[]) => c.confirmed.push([choices]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Ghost-Spider",
    primary: "Remove",
    pick: (sheet) => {
      for (const b of sheet.querySelectorAll<HTMLElement>('button[aria-label^="Remove one more"]'))
        click(b);
    },
    confirms: [
      [
        { cardID: "gs", kind: "+1/+1", count: 1, n: 1 },
        { cardID: "gs", kind: "shield", count: 1, n: 1 },
      ],
    ],
  },
  {
    title: "the face picker",
    component: FacePickerModal as never,
    props: (c) => ({
      card: card("sg", "Sea Gate Restoration", {
        layout: "modal_dfc",
        faces: [
          { name: "Sea Gate Restoration", type_line: "Sorcery", mana_cost: "{4}{U}{U}{U}" },
          { name: "Sea Gate, Reborn", type_line: "Land", mana_cost: "" },
        ],
      }),
      onConfirm: (face: number, fused: boolean) => c.confirmed.push([face, fused]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Sea Gate Restoration",
    primary: "Cast Sea Gate Restoration",
    confirms: [0, false],
  },
  {
    title: "the alternative-cost picker",
    component: AlternativeCostModal as never,
    props: (c) => ({
      card: card("rift", "Cyclonic Rift", {
        mana_cost: "{1}{U}",
        alternative_costs: [{ key: "overload", label: "Overload {6}{U}", mana_cost: "{6}{U}" }],
      }),
      onConfirm: (key: string | undefined, optional: number[]) => c.confirmed.push([key, optional]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Cyclonic Rift",
    primary: "Cast",
    confirms: [undefined, []],
  },
  {
    title: "the alternative-cost payment picker",
    component: AltCostPaymentModal as never,
    props: (c) => ({
      card: card("fow", "Force of Will"),
      offer: { key: "pitch", label: "Exile a blue card", pay_label: "a blue card" },
      options: [card("brainstorm", "Brainstorm")],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Force of Will",
    primary: "Pay",
    pick: firstOption,
    confirms: [["brainstorm"]],
  },
  {
    title: "the alternative-cost discard picker",
    component: AltCostPaymentModal as never,
    props: (c) => ({
      card: card("snag", "Snag"),
      offer: {
        key: "discard",
        label: "Discard a Forest card rather than pay this spell's mana cost",
        pay_label: "a Forest card",
        discards: true,
        pay_options: { cards: ["forest"], min: 1, max: 1 },
      },
      options: [card("forest", "Forest")],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Snag",
    primary: "Discard",
    pick: firstOption,
    confirms: [["forest"]],
  },
  {
    title: "the discard-cost picker",
    component: DiscardCostModal as never,
    props: (c) => ({
      card: card("fs", "Fauna Shaman"),
      options: [card("bear", "Grizzly Bears")],
      need: 1,
      label: "Discard a creature card",
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Fauna Shaman",
    primary: "Discard",
    pick: firstOption,
    confirms: [["bear"]],
  },
  {
    title: "the division picker",
    component: DivideDamageModal as never,
    props: (c) => ({
      sourceName: "Fury",
      targets: [
        { id: "a", name: "Ox" },
        { id: "b", name: "Elk" },
      ],
      total: 4,
      onConfirm: (d: Record<string, number>) => c.confirmed.push([d]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Divide 4 — Fury",
    primary: "Confirm",
    cancel: "Back",
    confirms: [{ a: 2, b: 2 }],
  },
  {
    title: "the convoke / waterbend picker",
    component: TapCostModal as never,
    props: (c) => ({
      card: card("cs", "Chord of Calling"),
      cost: { key: "convoke", label: "Convoke" },
      options: [ox],
      limit: 3,
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Chord of Calling",
    primary: "Tap nothing",
    confirms: [[]],
  },
  {
    title: "the delve picker",
    component: DelveCostModal as never,
    props: (c) => ({
      gameID: "g1",
      card: card("tc", "Treasure Cruise"),
      options: [card("g1c", "Opt")],
      onConfirm: (ids: string[]) => c.confirmed.push([ids]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Treasure Cruise",
    primary: "Exile nothing",
    confirms: [[]],
  },
  {
    title: "the cast-time mode picker",
    component: ModePickerModal as never,
    props: (c) => ({
      card: card("cc", "Cryptic Command", {
        modes: {
          prompt: "Choose two —",
          min: 2,
          max: 2,
          options: [{ label: "Counter target spell." }, { label: "Draw a card." }],
        },
      }),
      onConfirm: (modes: number[]) => c.confirmed.push([modes]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "Cryptic Command",
    primary: "Cast",
    pick: (sheet) => {
      for (const b of sheet.querySelectorAll<HTMLElement>(".prompt-options .prompt-opt")) click(b);
    },
    confirms: [[0, 1]],
  },
  {
    // #3855: "What did you pay?" — a waived payment something reads.
    title: "the paper payment picker",
    component: PaperPaymentModal as never,
    props: (c) => ({
      cardName: "Painful Truths",
      prompt: TRUTHS_PROMPT,
      onConfirm: (p: unknown) => c.confirmed.push([p]),
      onCancel: () => c.cancelled++,
    }),
    dialog: "What did you pay for Painful Truths?",
    primary: "Cast, {B}{W}{C} paid on paper",
    pick: (sheet) => click(sheet.querySelectorAll<HTMLElement>(".slot")[1]!.querySelector(".opt")!),
    confirms: [{ mana: [{ color: "B" }, { color: "W" }, { color: "C" }] }],
  },
];

describe("the self any-kinds counter picker (#3987)", () => {
  it("says the counters come off this permanent, in any kinds", () => {
    mount(CASES.find((k) => k.title === "the self any-kinds counter picker")!);
    expect(sheetPanel()!.querySelector(".prompt-hint")!.textContent).toBe(
      "Remove 2 counters of any kinds from this permanent to pay for this ability. Choose how many of each.",
    );
  });
});

describe("the paper payment picker (#3855)", () => {
  it("prefills the shortfall, and Cast without paying its mana cost answers free", () => {
    const calls = mount(CASES.find((k) => k.title === "the paper payment picker")!);
    expect(nameOf(barPrimary()!)).toBe("Cast, {B}{C}{C} paid on paper");
    const free = barSecondaries().find((b) => nameOf(b) === "Cast without paying its mana cost")!;
    expect(free).toBeDefined();
    click(free);
    expect(calls.confirmed).toEqual([[{ free: true }]]);
  });

  it("offers a coloured slot only its colour", () => {
    mount(CASES.find((k) => k.title === "the paper payment picker")!);
    const first = sheetPanel()!.querySelectorAll<HTMLElement>(".slot")[0]!;
    expect([...first.querySelectorAll(".opt")].map((b) => b.textContent?.trim())).toEqual(["{B}"]);
  });

  it("asks per mana whether an artifact made it when a reader counts artifact mana", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: PaperPaymentModal,
        props: {
          cardName: "Grizzly Bears",
          prompt: {
            slots: [{ symbol: "{1}", options: ["W", "U", "B", "R", "G", "C"] }],
            artifact_sources: true,
          },
          onConfirm: (p: unknown) => calls.confirmed.push([p]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    click(sheetPanel()!.querySelector<HTMLElement>(".artifact input")!);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[{ mana: [{ color: "C", artifact: true }] }]]);
  });
});

function mount(k: Case) {
  const calls: Calls = { confirmed: [], cancelled: 0 };
  render(DockHarness as never, { component: k.component, props: k.props(calls) } as never);
  flushSync();
  return calls;
}

describe.each(CASES)("$title is a dock sheet (ADR 0111 PR 6)", (k) => {
  it("opens in region actions, in a non-modal dialog with the modal's name", () => {
    mount(k);
    const dialog = dockDialog();
    expect(dialog).not.toBeNull();
    expect(dockRegion()!.contains(dialog)).toBe(true);
    expect(dialog!.getAttribute("aria-label")).toBe(k.dialog);
    expect(dialog!.hasAttribute("aria-modal")).toBe(false);
    const sheet = sheetPanel();
    expect(sheet).not.toBeNull();
    expect(dialog!.contains(sheet)).toBe(true);
    expect(document.querySelector(".prompt-backdrop")).toBeNull();
    expect(document.querySelector(".prompt-modal")).toBeNull();
    expect(document.querySelector('[aria-modal="true"]')).toBeNull();
  });

  it("puts its confirm and its Cancel in the dock's bar, and they answer", () => {
    const calls = mount(k);
    k.pick?.(sheetPanel()!);
    const primary = barPrimary()!;
    expect(nameOf(primary)).toBe(k.primary);
    expect(primary.disabled).toBe(false);
    expect(primary.getAttribute("aria-keyshortcuts")).toBe("Enter");
    const cancel = barSecondaries().find((b) => nameOf(b) === (k.cancel ?? "Cancel"))!;
    expect(cancel).toBeDefined();
    expect(cancel.getAttribute("aria-keyshortcuts")).toBe("Escape");
    click(primary);
    expect(calls.confirmed).toEqual([k.confirms]);
    click(cancel);
    expect(calls.cancelled).toBe(1);
  });

  it("answers Enter and Escape through the dock's one handler", () => {
    const calls = mount(k);
    k.pick?.(sheetPanel()!);
    (document.activeElement as HTMLElement | null)?.blur();
    pressKey("Enter");
    expect(calls.confirmed).toEqual([k.confirms]);
    pressKey("Escape");
    expect(calls.cancelled).toBe(1);
  });
});

// #9286: Z reads the card a pick stands for, as it reads a card on the
// board; Escape then closes the zoom and not the cost.
describe.each(
  CASES.filter((k) =>
    [
      "the sacrifice picker",
      "the crew picker",
      "the saddle picker",
      "the counter-cost picker",
      "the alternative-cost payment picker",
      "the alternative-cost discard picker",
      "the discard-cost picker",
      "the convoke / waterbend picker",
    ].includes(k.title),
  ),
)("Z on a pick in $title (#9286)", (k) => {
  it("opens the card's zoom, and Escape closes it without cancelling", async () => {
    const calls = mount(k);
    const pick = sheetPanel()!.querySelector<HTMLElement>("button.prompt-opt, li button")!;
    pick.focus();
    pressKey("z", pick);
    expect(isZoomPinned()).toBe(true);
    await new Promise((r) => setTimeout(r));
    pressKey("Escape", pick);
    expect(isZoomPinned()).toBe(false);
    expect(calls.cancelled).toBe(0);
    expect(document.activeElement).toBe(pick);
    pressKey("Escape", pick);
    expect(calls.cancelled).toBe(1);
  });
});

describe("a cost sheet's keys", () => {
  it("leave a disabled confirm alone on Enter", () => {
    const calls = mount(CASES.find((k) => k.title === "the sacrifice picker")!);
    expect(barPrimary()!.disabled).toBe(true);
    pressKey("Enter");
    expect(calls.confirmed).toEqual([]);
  });

  it("the division's Escape goes Back to the picks, and nothing else", () => {
    const calls = mount(CASES.find((k) => k.title === "the division picker")!);
    pressKey("Escape");
    expect(calls.cancelled).toBe(1);
    expect(calls.confirmed).toEqual([]);
  });
});

// ADR 0135 §2: Foil's "an Island card and another card" is a discard
// with a set rule. The confirm stays off until the picks fill both
// parts one-to-one: two non-Islands do not, an Island and another card
// do.
describe("an alternative-cost discard with a set rule", () => {
  const foil = (c: Calls) => ({
    card: card("foil", "Foil"),
    offer: {
      key: "discard",
      label: "Discard an Island card and another card rather than pay this spell's mana cost",
      pay_label: "an Island card and another card",
      discards: true,
      pay_options: {
        cards: ["isl", "mtn", "spell"],
        min: 2,
        max: 2,
        each_of: [
          { label: "an Island card", cards: ["isl"] },
          { label: "another card", cards: ["isl", "mtn", "spell"] },
        ],
      },
    },
    options: [card("isl", "Island"), card("mtn", "Mountain"), card("spell", "Opt")],
    onConfirm: (ids: string[]) => c.confirmed.push([ids]),
    onCancel: () => c.cancelled++,
  });
  const option = (name: string): HTMLElement =>
    [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-options .prompt-opt")].find((b) =>
      (b.textContent ?? "").includes(name),
    )!;

  it("holds confirm on two non-Island cards and opens it on an Island and another card", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      { component: AltCostPaymentModal as never, props: foil(calls) } as never,
    );
    flushSync();
    expect(sheetPanel()!.textContent).toContain(
      "One card for each part: an Island card, another card.",
    );
    click(option("Mountain"));
    click(option("Opt"));
    expect(barPrimary()!.disabled).toBe(true);
    click(option("Opt"));
    click(option("Island"));
    expect(barPrimary()!.disabled).toBe(false);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[["mtn", "isl"]]]);
  });
});

// #4689: Kindle the Inner Flame's "Behold three Elementals" is worded
// "Behold", says nothing leaves its zone, and confirms only on exactly
// three picks, from the hand and the battlefield together.
// #6084: Nethergoyf's "Exile any number of other cards from your graveyard
// with four or more card types among them" is an any-number pick worded
// "Exile", ready once the card types among the picks (the server's
// `pay_card_types`) reach four, a card of two types counting both.
describe("an alternative-cost card-type picker", () => {
  const goyfOffer = (types: Record<string, string[]>) => ({
    key: "escape",
    label:
      "Escape—{2}{B}, Exile any number of other cards from your graveyard with four or more card types among them",
    mana_cost: "{2}{B}",
    pay_label: "other cards from your graveyard with four or more card types among them",
    card_types_at_least: 4,
    pay_card_types: types,
    pay_options: { cards: Object.keys(types), min: 1, max: Object.keys(types).length },
  });

  it("counts the card types among the picks and confirms at four", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: AltCostPaymentModal as never,
        props: {
          card: card("goyf", "Nethergoyf"),
          offer: goyfOffer({
            opt: ["Instant"],
            opt2: ["Instant"],
            rite: ["Sorcery"],
            golem: ["Artifact", "Creature"],
          }),
          options: [
            card("opt", "Opt"),
            card("opt2", "Consider"),
            card("rite", "Rite"),
            card("golem", "Iron Golem"),
          ],
          onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    const option = (name: string): HTMLElement =>
      [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-options .prompt-opt")].find((b) =>
        (b.textContent ?? "").includes(name),
      )!;
    expect(barPrimary()!.textContent).toContain("Exile");
    expect(option("Iron Golem").textContent).toContain("Artifact Creature");
    click(option("Opt"));
    click(option("Consider"));
    click(option("Rite"));
    expect(sheetPanel()!.textContent).toContain("card types 2 of 4");
    expect(barPrimary()!.disabled).toBe(true);
    click(option("Iron Golem"));
    expect(sheetPanel()!.textContent).toContain("card types 4 of 4");
    expect(barPrimary()!.disabled).toBe(false);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[["opt", "opt2", "rite", "golem"]]]);
  });

  it("says nothing can pay when the options hold fewer than four types", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: AltCostPaymentModal as never,
        props: {
          card: card("goyf", "Nethergoyf"),
          offer: goyfOffer({ opt: ["Instant"], rite: ["Sorcery"], swamp: ["Land"] }),
          options: [card("opt", "Opt"), card("rite", "Rite"), card("swamp", "Swamp")],
          onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    expect(sheetPanel()!.textContent).toContain("You have nothing that can pay this cost.");
    expect(barPrimary()!.disabled).toBe(true);
  });
});

describe("an alternative-cost behold picker", () => {
  it("is worded Behold and waits for three", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: AltCostPaymentModal as never,
        props: {
          card: card("kindle", "Kindle the Inner Flame"),
          offer: {
            key: "flashback",
            label: "Flashback—{1}{R}, Behold three Elementals",
            mana_cost: "{1}{R}",
            pay_label: "three Elementals",
            behold: true,
            pay_options: { cards: ["hand-el", "smoke", "ember"], min: 3, max: 3 },
          },
          options: [
            card("hand-el", "Flame Elemental"),
            card("smoke", "Smoke Elemental"),
            card("ember", "Ember Elemental"),
          ],
          onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    const text = sheetPanel()!.textContent ?? "";
    expect(text).toContain("Choose three Elementals to behold.");
    expect(text).toContain("nothing leaves its zone");
    expect(barPrimary()!.textContent).toContain("Behold");
    const opts = [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-options .prompt-opt")];
    click(opts[0]!);
    click(opts[1]!);
    expect(barPrimary()!.disabled).toBe(true);
    click(opts[2]!);
    expect(barPrimary()!.disabled).toBe(false);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[["hand-el", "smoke", "ember"]]]);
  });
});

// #9889: escape's "exile N other cards from your graveyard" comes with
// its options in the engine's payment order (`pay_ordered`), so the
// picker has Choose for me, which fills in the first N and waits.
describe("an alternative-cost graveyard exile in payment order", () => {
  const escape = (calls: Calls, payOrdered: boolean) => ({
    component: AltCostPaymentModal as never,
    props: {
      card: card("uro", "Uro, Titan of Nature's Wrath"),
      offer: {
        key: "escape",
        label: "Escape—{G}{G}{U}{U}, Exile five other cards from your graveyard",
        mana_cost: "{G}{G}{U}{U}",
        pay_label: "five other cards from your graveyard",
        pay_options: { cards: ["land", "dead1", "dead2", "dead3", "dead4", "fb"], min: 5, max: 5 },
        ...(payOrdered ? { pay_ordered: true } : {}),
      },
      options: [
        card("land", "Spent Land"),
        card("dead1", "Opt"),
        card("dead2", "Ponder"),
        card("dead3", "Preordain"),
        card("dead4", "Brainstorm"),
        card("fb", "Deep Analysis"),
      ],
      onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
      onCancel: () => calls.cancelled++,
    },
  });

  it("Choose for me fills in the first five, keeping the flashback card, and does not confirm", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(DockHarness as never, escape(calls, true) as never);
    flushSync();
    const forMe = barSecondaries().find((b) => nameOf(b) === "Choose for me")!;
    expect(forMe).toBeTruthy();
    click(forMe);
    expect(calls.confirmed).toEqual([]);
    const on = [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-opt.on .name")].map(
      (e) => e.textContent,
    );
    expect(on).toEqual(["Spent Land", "Opt", "Ponder", "Preordain", "Brainstorm"]);
    expect(barPrimary()!.disabled).toBe(false);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[["land", "dead1", "dead2", "dead3", "dead4"]]]);
  });

  it("an offer not in payment order has no Choose for me", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(DockHarness as never, escape(calls, false) as never);
    flushSync();
    expect(barSecondaries().map(nameOf)).not.toContain("Choose for me");
  });
});

// #9954: collect evidence N as the price and Nethergoyf's card-type floor
// list their options in the engine's payment order, and Choose for me
// fills in the server's sufficient set (`pay_default`) and waits.
describe("an alternative-cost graveyard exile up to a floor", () => {
  const evidence = (calls: Calls, preset: boolean) => ({
    component: AltCostPaymentModal as never,
    props: {
      card: card("unraveled", "Dead Weight"),
      offer: {
        key: "collect_evidence",
        label: "Collect evidence 4",
        collect_evidence: 4,
        pay_label: "cards from your graveyard with total mana value 4 or more",
        pay_options: { cards: ["dead1", "dead2", "dead3", "fb"], min: 1, max: 4 },
        ...(preset ? { pay_default: ["dead1", "dead2"] } : {}),
      },
      options: [
        card("dead1", "Opt", { mana_cost: "{U}" }),
        card("dead2", "Divination", { mana_cost: "{2}{U}" }),
        card("dead3", "Ponder", { mana_cost: "{U}" }),
        card("fb", "Deep Analysis", { mana_cost: "{3}{U}" }),
      ],
      onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
      onCancel: () => calls.cancelled++,
    },
  });

  it("lists the options in the server's order and Choose for me fills in pay_default without confirming", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(DockHarness as never, evidence(calls, true) as never);
    flushSync();
    const names = [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-opt .name")].map(
      (e) => e.textContent,
    );
    expect(names).toEqual(["Opt", "Divination", "Ponder", "Deep Analysis"]);
    const forMe = barSecondaries().find((b) => nameOf(b) === "Choose for me")!;
    expect(forMe).toBeTruthy();
    click(forMe);
    expect(calls.confirmed).toEqual([]);
    const on = [...sheetPanel()!.querySelectorAll<HTMLElement>(".prompt-opt.on .name")].map(
      (e) => e.textContent,
    );
    expect(on).toEqual(["Opt", "Divination"]);
    click(barPrimary()!);
    expect(calls.confirmed).toEqual([[["dead1", "dead2"]]]);
  });

  it("an offer with no pay_default has no Choose for me", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(DockHarness as never, evidence(calls, false) as never);
    flushSync();
    expect(barSecondaries().map(nameOf)).not.toContain("Choose for me");
  });
});

// ADR 0135 §1: the tap picker paying a SPELL's alternative cost names the
// spell, not "this ability", and is shown even when the board offers
// exactly the one creature the cost needs.
describe("an alternative-cost tap picker", () => {
  it("says which spell the tap pays for", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: SacrificeCostModal as never,
        props: {
          source: card("cure", "Orim's Cure"),
          label: "an untapped creature you control",
          options: [ox],
          verb: "Tap",
          castName: "Orim's Cure",
          onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    const text = sheetPanel()!.textContent ?? "";
    expect(text).toContain("Tap an untapped creature you control to cast Orim's Cure.");
    expect(text).not.toContain("to pay for this ability");
  });
});

// #8889: what the sheet says it pays for, and its heading, for a spell and
// for an ability.
describe("what a cost sheet says it is", () => {
  const sheetText = (component: unknown, props: Record<string, unknown>): string => {
    render(
      DockHarness as never,
      { component, props: { onConfirm: () => {}, onCancel: () => {}, ...props } } as never,
    );
    flushSync();
    return sheetPanel()!.textContent!.replace(/\s+/g, " ");
  };

  it("a spell's sacrifice names the spell", () => {
    const text = sheetText(SacrificeCostModal, {
      source: card("rites", "Village Rites"),
      label: "Sacrifice a creature",
      options: [ox],
      castName: "Village Rites",
      additional: true,
    });
    expect(text).toContain("Sacrifice a creature to cast Village Rites.");
    expect(text).not.toContain("Sacrifice Sacrifice");
    expect(text).not.toContain("this ability");
    expect(text).toContain("additional cost");
  });

  it("an ability's sacrifice is the ability's cost", () => {
    const text = sheetText(SacrificeCostModal, {
      source: card("altar", "Ashnod's Altar"),
      label: "a creature",
      options: [ox],
    });
    expect(text).toContain("Sacrifice a creature to pay for this ability.");
    expect(text).toContain("ability cost");
    expect(text).not.toContain("additional cost");
  });
});

// ADR 0135 §4: the emerge picker shows each creature's mana value and the
// price the spell is cast at with it sacrificed.
describe("an emerge sacrifice picker", () => {
  it("shows each candidate's price", () => {
    const calls: Calls = { confirmed: [], cancelled: 0 };
    render(
      DockHarness as never,
      {
        component: SacrificeCostModal as never,
        props: {
          source: card("fiend", "Elder Deep-Fiend"),
          label: "a creature",
          options: [ox],
          castName: "Elder Deep-Fiend",
          prices: { [ox.instance_id]: { mana_value: 4, price: "{1}{U}{U}" } },
          onConfirm: (ids: string[]) => calls.confirmed.push([ids]),
          onCancel: () => calls.cancelled++,
        },
      } as never,
    );
    flushSync();
    const text = sheetPanel()!.textContent ?? "";
    expect(text).toContain("Sacrifice a creature to cast Elder Deep-Fiend.");
    expect(text).toContain("MV 4 · costs {1}{U}{U}");
  });
});

// ADR 0186 Decision 6 (#3550): the crew picker counts what the server
// counts. A lone 1/1 that crews "as though its power were 2 greater"
// pays crew 3, and the row says so only when the counted power differs.
describe("the crew picker's counted power", () => {
  const pilot = card("pilot", "Pilot", { power: 1, toughness: 1 });
  const props = (c: Calls, crewPower?: Record<string, number>, threshold?: number) => ({
    card: card("cart", "Smuggler's Copter"),
    ability: threshold === undefined ? { index: 0, crew_cost: 3, crew_power: crewPower } : null,
    threshold,
    options: [pilot],
    onConfirm: (ids: string[]) => c.confirmed.push([ids]),
    onCancel: () => c.cancelled++,
  });
  const open = (p: unknown) => {
    render(DockHarness as never, { component: CrewCostModal as never, props: p } as never);
    flushSync();
  };

  it("enables Crew with a lone 1/1 counted as 3 on a crew-3 Vehicle, and says so", () => {
    open(props({ confirmed: [], cancelled: 0 }, { pilot: 3 }));
    expect(sheetPanel()!.textContent).toContain("counts as 3");
    expect(sheetPanel()!.textContent).not.toContain("not enough");
    click(sheetPanel()!.querySelector<HTMLElement>(".prompt-options .prompt-opt")!);
    expect(barPrimary()!.disabled).toBe(false);
  });

  it("shows no note when the counted power equals the power", () => {
    open(props({ confirmed: [], cancelled: 0 }, { pilot: 1 }));
    expect(sheetPanel()!.textContent).not.toContain("counts as");
  });

  it("leaves a teamwork prompt on plain power", () => {
    open(props({ confirmed: [], cancelled: 0 }, undefined, 3));
    expect(sheetPanel()!.textContent).not.toContain("counts as");
    expect(sheetPanel()!.textContent).toContain("not enough");
  });
});

// The rule named beside the title is the kind of cost the sheet asks for.
describe("the cost picker's rule tag", () => {
  const tag = (extra: Partial<CardView>): string | undefined => {
    const spell = card("spell", "Spell", { mana_cost: "{1}{U}", ...extra });
    const props = { card: spell, onConfirm: () => {}, onCancel: () => {} };
    render(DockHarness as never, { component: AlternativeCostModal as never, props } as never);
    flushSync();
    return dockRegion()?.querySelector(".prompt-src")?.textContent?.trim();
  };
  const kicker = [{ index: 0, key: "kicker", label: "Kicker {1}", mana_cost: "{1}" }];
  const overload = [{ key: "overload", label: "Overload {6}{U}", mana_cost: "{6}{U}" }];

  it("calls a kicker on its own an additional cost", () => {
    expect(tag({ optional_costs: kicker })).toBe("additional cost · CR 118.8");
  });

  it("calls an overload an alternative cost, with or without a kicker beside it", () => {
    expect(tag({ alternative_costs: overload })).toBe("alternative cost · CR 118.9");
    cleanup();
    expect(tag({ alternative_costs: overload, optional_costs: kicker })).toBe(
      "alternative cost · CR 118.9",
    );
  });

  it("calls assist on its own assist", () => {
    expect(tag({ assist: { max: 3, players: ["opp"] } })).toBe("assist · CR 702.132a");
  });
});

// CR 903.8: a commander's second cast owes the tax whichever cost is
// chosen, so both rows quote the server's price and not the printed cost.
describe("the cost picker for a taxed commander", () => {
  it("shows the commander tax on every row", () => {
    const commander = card("cmd", "The Ur-Dragon", {
      mana_cost: "{4}{W}{U}{B}{R}{G}",
      alternative_costs: [
        { key: "granted-wubrg", label: "Fist of Suns", mana_cost: "{W}{U}{B}{R}{G}" },
      ],
      cast_prices: [
        { alternative_cost: "granted-wubrg", cost: "{2}{W}{U}{B}{R}{G}" },
        { cost: "{6}{W}{U}{B}{R}{G}" },
      ],
    });
    const props = { card: commander, onConfirm: () => {}, onCancel: () => {} };
    render(DockHarness as never, { component: AlternativeCostModal as never, props } as never);
    flushSync();
    const costs = [...sheetPanel()!.querySelectorAll(".note.cost [data-cost]")].map((el) =>
      el.getAttribute("data-cost"),
    );
    expect(costs).toEqual(["{6}{W}{U}{B}{R}{G}", "{2}{W}{U}{B}{R}{G}"]);
  });
});
