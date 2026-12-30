// @vitest-environment jsdom
// #4449 — the elimination cue's rules: which seats a frame says left, the
// burst's pieces, and the commander a tombstone names.

import { beforeEach, describe, expect, it } from "vitest";

import {
  finalLife,
  formatLife,
  SPARK_COUNT,
  burstShards,
  burstSparks,
  commanderLine,
  commanderNames,
  eliminatedSeats,
  finalBoardCommanders,
  tombstoneCommanders,
} from "./elimination";
import type { CardView, FinalCardView, GameView, LogEvent, PlayerView } from "./protocol";

const out = (seq: number, seat: number, cause = "life"): LogEvent =>
  ({ seq, kind: "eliminated", seat, cause, text: "" }) as LogEvent;

describe("eliminatedSeats", () => {
  it("names each seat that left, once, in log order", () => {
    expect(eliminatedSeats([out(1, 2), out(2, 0), out(3, 2)])).toEqual([2, 0]);
  });

  it("counts a concession as leaving the game", () => {
    expect(eliminatedSeats([out(1, 3, "concede")])).toEqual([3]);
  });

  it("ignores every other kind of entry and a seat that is not one", () => {
    const other = { seq: 1, kind: "damage", seat: 1, text: "" } as LogEvent;
    const over = { seq: 2, kind: "game_over", seat: 0, text: "" } as LogEvent;
    expect(eliminatedSeats([other, over, out(3, -1)])).toEqual([]);
    expect(eliminatedSeats([])).toEqual([]);
  });
});

describe("the burst", () => {
  it("cuts the avatar into eight wedges that fly apart", () => {
    const shards = burstShards();
    expect(shards).toHaveLength(8);
    expect(new Set(shards.map((s) => s.clip)).size).toBe(8);
    for (const s of shards) expect(Math.hypot(s.dx, s.dy)).toBeGreaterThan(0.5);
  });

  it("flings the same sparks for the same seat, and others for another", () => {
    expect(burstSparks("p2")).toEqual(burstSparks("p2"));
    expect(burstSparks("p2")).not.toEqual(burstSparks("p3"));
    expect(burstSparks("p2")).toHaveLength(SPARK_COUNT);
  });

  it("alternates ember and gold sparks", () => {
    const sparks = burstSparks("p2");
    expect(sparks.filter((s) => s.ember)).toHaveLength(SPARK_COUNT / 2);
    for (const s of sparks) expect(s.size).toBeGreaterThan(0);
  });
});

const card = (name: string, extra: Partial<CardView> = {}): CardView =>
  ({ instance_id: name, name, owner: "p1", controller: "p1", ...extra }) as unknown as CardView;

const zone = (cards: CardView[] = []) => ({ kind: "z", count: cards.length, cards });

const fcard = (name: string, extra: Partial<FinalCardView> = {}): FinalCardView => ({
  instance_id: name,
  name,
  ...extra,
});

const seat = (over: Partial<PlayerView> = {}): PlayerView =>
  ({
    id: "p1",
    name: "Pia",
    seat: 1,
    life: 40,
    graveyard: zone(),
    command: zone(),
    ...over,
  }) as unknown as PlayerView;

const gameView = (over: Partial<GameView> = {}): GameView =>
  ({
    id: "g1",
    battlefield: zone(),
    stack: zone(),
    exile: zone(),
    seats: [],
    ...over,
  }) as unknown as GameView;

describe("commanders on a tombstone", () => {
  beforeEach(() => sessionStorage.clear());

  it("reads the commander from the command zone", () => {
    const s = seat({ command: zone([card("Atraxa, Praetors' Voice", { is_commander: true })]) });
    expect(commanderNames(gameView(), s)).toEqual(["Atraxa, Praetors' Voice"]);
  });

  it("leaves a dungeon in the command zone out when no card is flagged", () => {
    const s = seat({
      command: zone([
        card("Tomb of Annihilation", { type_line: "Dungeon" }),
        card("Edea, Possessed Sorceress"),
      ]),
    });
    expect(commanderNames(gameView(), s)).toEqual(["Edea, Possessed Sorceress"]);
  });

  it("finds a commander out on the battlefield, and each partner", () => {
    const view = gameView({
      battlefield: zone([card("Kraum", { is_commander: true })]),
    });
    const s = seat({ command: zone([card("Tymna", { is_commander: true })]) });
    expect(commanderNames(view, s)).toEqual(["Tymna", "Kraum"]);
    expect(commanderLine(["Tymna", "Kraum"])).toBe("Tymna & Kraum");
  });

  it("does not take another seat's commander, nor one the seat had stolen", () => {
    const view = gameView({
      battlefield: zone([
        card("Kraum", { is_commander: true, owner: "p2", controller: "p2" }),
        card("Tymna", { is_commander: true, owner: "p2", controller: "p1" }),
      ]),
    });
    expect(commanderNames(view, seat())).toEqual([]);
  });

  it("names the Oathbreaker and never its signature spell (#8972)", () => {
    const spell = card("Lightning Bolt", { is_commander: true, is_signature_spell: true });
    const walker = card("Chandra", { is_commander: true });
    expect(commanderNames(gameView(), seat({ command: zone([spell, walker]) }))).toEqual([
      "Chandra",
    ]);
    // The Oathbreaker in play: the spell alone in the command zone is still
    // not a commander, flagged or not.
    const inPlay = gameView({ battlefield: zone([walker]) });
    expect(commanderNames(inPlay, seat({ command: zone([spell]) }))).toEqual(["Chandra"]);
    // And the spell on the stack is not one either.
    const cast = gameView({ battlefield: zone([walker]), stack: zone([spell]) });
    expect(commanderNames(cast, seat())).toEqual(["Chandra"]);
    // A final board that lists cards but no names.
    expect(
      finalBoardCommanders({
        command: [
          fcard("Lightning Bolt", { is_commander: true, is_signature_spell: true }),
          fcard("Chandra", { is_commander: true }),
        ],
      }),
    ).toEqual(["Chandra"]);
  });

  it("names a commander a fresh client never saw, from the final board (#4547)", () => {
    // A spectator, or a player on a new device, opens the game after Pia
    // left: no earlier frame, nothing remembered, and her zones are empty
    // (CR 800.4a). The seat's final board names her commanders.
    const fresh = gameView();
    const out = seat({
      eliminated: true,
      final_board: {
        command: [fcard("Tymna", { is_commander: true })],
        commanders: ["Tymna", "Kraum"],
      },
    });
    expect(commanderNames(fresh, out)).toEqual([]);
    expect(tombstoneCommanders(fresh, out)).toEqual(["Tymna", "Kraum"]);
    expect(sessionStorage.length).toBe(0);
  });

  it("prefers the final board's names to what the frame shows", () => {
    // The departure that ends the game leaves the board in place: the
    // record still decides, so the line is the same on every frame.
    const view = gameView({
      battlefield: zone([card("Kraum", { is_commander: true })]),
    });
    const out = seat({
      eliminated: true,
      command: zone([card("Tymna", { is_commander: true })]),
      final_board: { commanders: ["Tymna", "Kraum"] },
    });
    expect(tombstoneCommanders(view, out)).toEqual(["Tymna", "Kraum"]);
  });

  it("reads an older record's command zone when it names no commanders", () => {
    expect(
      finalBoardCommanders({
        command: [
          fcard("Tomb of Annihilation", { type_line: "Dungeon" }),
          fcard("Atraxa", { is_commander: true }),
        ],
        battlefield: [fcard("Stolen Kraum", { is_commander: true })],
      }),
    ).toEqual(["Atraxa"]);
    expect(finalBoardCommanders({ commanders: ["Atraxa", "Atraxa"] })).toEqual(["Atraxa"]);
    expect(finalBoardCommanders(undefined)).toEqual([]);
    expect(finalBoardCommanders({})).toEqual([]);
  });

  it("falls back to what the frame shows for a seat with no record", () => {
    // A seat restored from a snapshot older than the record, whose
    // departure ended the game and so left its board in place.
    const s = seat({
      eliminated: true,
      command: zone([card("Kenrith", { is_commander: true })]),
    });
    expect(tombstoneCommanders(gameView(), s)).toEqual(["Kenrith"]);
    expect(tombstoneCommanders(gameView(), seat({ eliminated: true }))).toEqual([]);
  });
});

// #10167: the life an eliminated seat ended on.
describe("finalLife", () => {
  const seat = (over: Partial<PlayerView>): PlayerView =>
    ({ id: "b", name: "B", seat: 1, life: -7, ...over }) as PlayerView;

  it("is null for a seat still in the game, so live seats are untouched", () => {
    expect(finalLife({}, seat({ life: 12 }))).toBeNull();
  });

  it("keeps a negative total, unclamped", () => {
    expect(finalLife({}, seat({ eliminated: true }))).toBe(-7);
    expect(formatLife(-7)).toBe("\u22127");
    expect(formatLife(0)).toBe("0");
    expect(formatLife(25)).toBe("25");
  });

  it("is the team's shared total where the team shares life (CR 810.4)", () => {
    const s = seat({ eliminated: true, team: 1, life: 3 });
    const teams = [{ team: 1, players: ["a", "b"], life: -11, lost: true }];
    expect(finalLife({ teams }, s)).toBe(-11);
  });
});
