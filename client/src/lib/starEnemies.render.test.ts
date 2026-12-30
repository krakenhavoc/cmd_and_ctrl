// @vitest-environment jsdom
//
// #10193 (ADR 0252 §2): at a Star table your goal is to knock out your two
// enemies. Your own seat names them, striking each through once out, and
// an enemy who is out keeps the Enemy mark on their tombstone.

import { afterEach, describe, expect, it } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import { L } from "./labels";
import type { PlayerView } from "./protocol";
import { starEnemies, starMark } from "./teams";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

// Seat s's enemies are s+2 and s+3 (mod 5).
const ids = ["p0", "p1", "p2", "p3", "p4"];
const names = ["Al", "Bo", "Cy", "Di", "Ed"];
const table = (out: string[] = []): PlayerView[] =>
  ids.map(
    (id, s) =>
      ({
        id,
        name: names[s],
        seat: s,
        life: 40,
        star_enemies: [ids[(s + 2) % 5], ids[(s + 3) % 5]],
        eliminated: out.includes(id),
        library: { kind: "library", count: 0, cards: [] },
        hand: { kind: "hand", count: 0, cards: [] },
        graveyard: { kind: "graveyard", count: 0, cards: [] },
        command: { kind: "command", count: 0, cards: [] },
        commander_damage: {},
        life_history: [],
      }) as unknown as PlayerView,
  );

const props = (seats: PlayerView[], seat: PlayerView, isSelf: boolean, viewer = "p0") => ({
  seat,
  isSelf,
  isActive: false,
  hasPriority: false,
  attackTargetable: false,
  isMonarch: false,
  isInitiative: false,
  sendAction: () => {},
  star: starMark(seats, viewer, seat),
  ownStarEnemies: isSelf ? starEnemies(seats, seat) : [],
});

const line = (c: HTMLElement) => c.querySelector("[data-star-enemies]");

describe("your Star enemies", () => {
  it("lists a seat's two enemies, marking each who is out", () => {
    expect(starEnemies(table(["p3"]), table(["p3"])[0]!)).toEqual([
      { name: "Cy", out: false },
      { name: "Di", out: true },
    ]);
    expect(starEnemies(table(), { ...table()[0]!, star_enemies: undefined })).toEqual([]);
  });

  it("names them on your own seat", () => {
    const seats = table();
    const { container } = render(PlayerIdentity as never, props(seats, seats[0]!, true) as never);
    const el = line(container)!;
    expect(el.textContent?.replace(/\s+/g, " ").trim()).toBe(`${L.starEnemiesLead}: Cy, Di`);
    expect(el.querySelector("[data-out]")).toBeNull();
  });

  // #10241: the tag is a flex box (app.css .tag, gap 0.35rem), so each of
  // its children is spaced apart. The names are one child, the colon's
  // run of text the other, and no gap can fall before a comma.
  it("keeps the names and their commas in one run", () => {
    const seats = table(["p3"]);
    const { container } = render(PlayerIdentity as never, props(seats, seats[0]!, true) as never);
    const el = line(container)!;
    const runs = [...el.childNodes].filter(
      (n) => n.nodeType === Node.ELEMENT_NODE || n.textContent?.trim(),
    );
    expect(runs.map((n) => n.textContent?.trim())).toEqual([`${L.starEnemiesLead}:`, "Cy, Di"]);
    expect([...el.querySelectorAll(".foes > .foe")].map((e) => e.textContent)).toEqual([
      "Cy",
      "Di",
    ]);
  });

  it("strikes through an enemy who is out", () => {
    const seats = table(["p2"]);
    const { container } = render(PlayerIdentity as never, props(seats, seats[0]!, true) as never);
    const out = [...line(container)!.querySelectorAll("[data-out]")].map((e) => e.textContent);
    expect(out).toEqual(["Cy"]);
    expect(line(container)!.getAttribute("title")).toContain("1 of 2 out");
  });

  it("is not on an opponent's seat", () => {
    const seats = table();
    const { container } = render(PlayerIdentity as never, props(seats, seats[2]!, false) as never);
    expect(line(container)).toBeNull();
    expect(container.querySelector(".tag.star")?.textContent).toBe(L.starEnemy);
  });

  it("keeps the Enemy mark on an enemy who is out, and drops an ally's", () => {
    const seats = table(["p2", "p1"]);
    expect(starMark(seats, "p0", seats[2]!)).toBe("enemy");
    expect(starMark(seats, "p0", seats[1]!)).toBeNull();
    const { container } = render(PlayerIdentity as never, props(seats, seats[2]!, false) as never);
    expect(container.querySelector(".tag.star")?.textContent).toBe(L.starEnemy);
  });
});
