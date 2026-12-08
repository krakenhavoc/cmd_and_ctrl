// @vitest-environment jsdom
//
// #781, the client half. A colour or creature type chosen as a
// permanent entered is announced at the table (CR 105.4) and is what
// makes the rest of the card readable: CR 607.2d links "choose a
// color" to "creatures you control of the chosen color", and that set
// cannot be computed without the answer. Before this the engine stored
// the choice and told nobody — not even the player who made it.
//
// The chip is rendered from `chosenValueChips`, the one module that
// turns "G" into "Green", so the card tile, the zone browser (which
// renders the same tile) and the hover panel cannot disagree.

import { describe, it, expect, afterEach } from "vitest";

import Card from "./components/board/Card.svelte";
import { chosenValueChips } from "./chosenValues";
import type { CardView } from "./protocol";
import { render, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const permanent = (extra: Record<string, unknown>): CardView =>
  ({
    instance_id: "perm",
    name: "Coldsteel Heart",
    owner: "me",
    controller: "me",
    known_by_you: true,
    type_line: "Artifact",
    ...extra,
  }) as unknown as CardView;

function chips(container: HTMLElement): { text: string; title: string }[] {
  return [...container.querySelectorAll<HTMLElement>(".kw-chosen")].map((el) => ({
    text: el.textContent?.trim() ?? "",
    title: el.getAttribute("title") ?? "",
  }));
}

describe("chosenValueChips", () => {
  it("is empty for the card that chose nothing", () => {
    expect(chosenValueChips({})).toEqual([]);
    expect(
      chosenValueChips({
        chosen_color: "",
        named_tribe: "",
        chosen_option: "",
        chosen_name: "",
      }),
    ).toEqual([]);
  });

  it("names the colour rather than shipping the letter", () => {
    expect(chosenValueChips({ chosen_color: "G" })[0].label).toBe("Green");
    expect(chosenValueChips({ chosen_color: "U" })[0].label).toBe("Blue");
    expect(chosenValueChips({ chosen_color: "B" })[0].label).toBe("Black");
  });

  it("quotes the linked clause in the tooltip (CR 607.2d)", () => {
    expect(chosenValueChips({ chosen_color: "R" })[0].title).toContain('"the chosen color"');
    expect(chosenValueChips({ named_tribe: "Elf" })[0].title).toContain('"the chosen type"');
  });

  it("labels a chosen option (#1572, a Siege's anchor word) as a mode", () => {
    const chip = chosenValueChips({ chosen_option: "Temur" })[0];
    expect(chip.kind).toBe("option");
    expect(chip.label).toBe("Mode: Temur");
    expect(chip.title).toContain('"the chosen option"');
  });

  it("labels the life paid as it entered (#1941, Phyrexian Processor), and not zero", () => {
    const chip = chosenValueChips({ chosen_number: 7 })[0];
    expect(chip.kind).toBe("number");
    expect(chip.label).toBe("Paid: 7");
    expect(chosenValueChips({ chosen_number: 0 })).toEqual([]);
  });

  it("shows a card's intensity (S7-14), zero included, and nothing without one", () => {
    const chip = chosenValueChips({ intensity: 3 })[0];
    expect(chip.kind).toBe("intensity");
    expect(chip.label).toBe("Intensity 3");
    expect(chosenValueChips({ intensity: 0 })[0].label).toBe("Intensity 0");
    expect(chosenValueChips({})).toEqual([]);
  });

  it("lists the dice results stored on the permanent (S9-03), and nothing without any", () => {
    const chip = chosenValueChips({ stored_dice: [3, 3, 6] })[0];
    expect(chip.kind).toBe("stored-dice");
    expect(chip.label).toBe("Dice: 3 · 3 · 6");
    expect(chip.title).toContain("3, 3, 6");
    expect(chosenValueChips({ stored_dice: [] })).toEqual([]);
  });

  it("lists what was noted for the permanent (#6097, #5948), shortened on the chip", () => {
    const chip = chosenValueChips({ notes: ["1", "4"] })[0];
    expect(chip.kind).toBe("notes");
    expect(chip.label).toBe("Noted: 1 · 4");
    expect(chip.title).toBe("noted for this permanent: 1 · 4");
    const long = chosenValueChips({
      notes: ["Number 3141592653", "Crossed out the 3 in place 1", "Crossed out the 1 in place 2"],
    })[0];
    expect(long.label.length).toBeLessThanOrEqual("Noted: ".length + 48);
    expect(long.label.endsWith("…")).toBe(true);
    expect(long.title).toContain("Crossed out the 1 in place 2");
    expect(chosenValueChips({ notes: [] })).toEqual([]);
  });

  it("labels a chosen name (#1210, Pithing Needle) as named", () => {
    const chip = chosenValueChips({ chosen_name: "Sol Ring" })[0];
    expect(chip.kind).toBe("name");
    expect(chip.label).toBe("Named: Sol Ring");
    expect(chip.title).toContain('"the chosen name"');
  });

  it("shows a letter it does not recognise rather than dropping the answer", () => {
    // A future server that learns a sixth colour must not make the
    // client silently forget that a choice was made.
    expect(chosenValueChips({ chosen_color: "Z" })[0].label).toBe("Z");
  });

  it("puts the colour first when a permanent chose both", () => {
    const both = chosenValueChips({ chosen_color: "W", named_tribe: "Elf" });
    expect(both.map((c) => c.kind)).toEqual(["color", "tribe"]);
  });

  it("orders colour, type, option, name when a permanent somehow chose all four", () => {
    const all = chosenValueChips({
      chosen_color: "W",
      named_tribe: "Elf",
      chosen_option: "Temur",
      chosen_name: "Sol Ring",
    });
    expect(all.map((c) => c.kind)).toEqual(["color", "tribe", "option", "name"]);
  });
});

describe("a commander's colour chosen before the game (#5948, CR 903.4b)", () => {
  it("names the colour and cites the rule", () => {
    const chip = chosenValueChips({ commander_color: "R" })[0];
    expect(chip.kind).toBe("commander-color");
    expect(chip.label).toBe("Red");
    expect(chip.title).toContain("CR 903.4b");
  });

  it("shows on the commander's tile in the command zone", () => {
    const { container } = mountCard(
      permanent({
        name: "The Prismatic Piper",
        type_line: "Legendary Creature — Shapeshifter",
        zone: "command",
        colors: ["R"],
        commander_color: "R",
      }),
    );
    expect(chips(container).map((c) => c.text)).toEqual(["Red"]);
  });
});

describe("the chosen-value chip on a card", () => {
  it("is absent on a permanent that chose nothing", () => {
    const { container } = mountCard(permanent({ name: "Sol Ring" }));
    expect(chips(container)).toEqual([]);
  });

  it("shows the chosen colour by name", () => {
    const { container } = mountCard(permanent({ chosen_color: "G" }));
    expect(chips(container).map((c) => c.text)).toEqual(["Green"]);
    expect(chips(container)[0].title).toMatch(/Green/);
  });

  it("shows the named creature type", () => {
    const { container } = mountCard(permanent({ name: "Adaptive Automaton", named_tribe: "Elf" }));
    expect(chips(container).map((c) => c.text)).toEqual(["Elf"]);
  });

  it("shows both, colour first, on a permanent that chose both", () => {
    const { container } = mountCard(permanent({ chosen_color: "R", named_tribe: "Goblin" }));
    expect(chips(container).map((c) => c.text)).toEqual(["Red", "Goblin"]);
  });

  it("shows the chosen option (a Siege's anchor word) on the card", () => {
    const { container } = mountCard(
      permanent({ name: "Frostcliff Siege", chosen_option: "Temur" }),
    );
    expect(chips(container).map((c) => c.text)).toEqual(["Mode: Temur"]);
    expect(chips(container)[0].title).toMatch(/Temur/);
  });

  it("shows the chosen name (Pithing Needle) on the card", () => {
    const { container } = mountCard(permanent({ name: "Pithing Needle", chosen_name: "Sol Ring" }));
    expect(chips(container).map((c) => c.text)).toEqual(["Named: Sol Ring"]);
    expect(chips(container)[0].title).toMatch(/Sol Ring/);
  });

  it("shows no chip when the chosen option or name is an empty string", () => {
    const { container } = mountCard(
      permanent({ name: "Pithing Needle", chosen_option: "", chosen_name: "" }),
    );
    expect(chips(container)).toEqual([]);
  });

  it("shows no chip when the chosen option or name is absent (prompt not yet answered)", () => {
    const { container } = mountCard(permanent({ name: "Pithing Needle" }));
    expect(chips(container)).toEqual([]);
  });

  it("renders alongside the keyword badges rather than replacing them", () => {
    const { container } = mountCard(
      permanent({
        name: "Adaptive Automaton",
        type_line: "Artifact Creature — Construct",
        named_tribe: "Elf",
        abilities: ["flying"],
      }),
    );
    const row = container.querySelector(".keyword-row");
    expect(row, "the badge row should be rendered").toBeTruthy();
    expect(row!.querySelectorAll(".kw-badge").length).toBe(2);
  });

  // The server clears both fields for a viewer who is not a knower of
  // the card — "Elf" names Cavern of Souls as loudly as loyalty says
  // "planeswalker". This pins the client half: it renders what it is
  // given and invents nothing for a card it cannot read.
  it("renders nothing for a card the viewer does not know", () => {
    const { container } = mountCard(
      permanent({
        known_by_you: false,
        name: "",
        type_line: "",
        chosen_color: undefined,
        chosen_option: undefined,
        chosen_name: undefined,
      }),
    );
    expect(chips(container)).toEqual([]);
  });
});

function mountCard(card: CardView) {
  return render(Card as never, { card } as Record<string, unknown>);
}
