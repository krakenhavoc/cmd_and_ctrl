// #9355: setting up a Two-Headed Giant table, and the same rules for the
// other options that seat the table their own way.

import { describe, expect, it } from "vitest";

import type { GameMeta, SeatInfo } from "./api";
import { L } from "./labels";
import { observeReady, NO_MEMORY } from "./readyMoment";
import { DEFAULT_TABLE_SETTINGS, settingsSummary } from "./tableSettings";
import { setupSummary, type SetupSettings } from "./tableSetup";
import { allDecksIn, lobbyPrimary, readiness, type LobbyViewer } from "./tablesPage";
import { teamOptionBlocked } from "./teams";

const seat = (n: number, extra: Partial<SeatInfo> = {}): SeatInfo => ({
  player_id: `p${n}`,
  name: `P${n}`,
  seat: n,
  deck_uploaded: true,
  ...extra,
});

const table = (n: number, extra: Partial<GameMeta> = {}): GameMeta => ({
  id: "g",
  name: "T",
  created_at: "2026-12-28T00:00:00Z",
  players: Array.from({ length: n }, (_, i) => seat(i)),
  state: "lobby",
  ...extra,
});

const host: LobbyViewer = {
  me: seat(0, { is_host: true }),
  heldElsewhere: false,
  takesSeat: false,
  mayStart: true,
  spectator: false,
};

describe("Start waits for the exact number of players", () => {
  it.each([
    [{ two_headed_giant: true }, 4, L.twoHeadedGiantSetting],
    [{ emperor: true, max_seats: 6 }, 6, L.emperorSetting],
    [{ star: true, max_seats: 5 }, 5, L.starSetting],
  ])("%o", (option, players, name) => {
    const short = table(players - 1, option);
    const reason = `${name} needs exactly ${players} players`;
    expect(lobbyPrimary(short, host)).toEqual({
      kind: "wait",
      label: L.waitingFor("1 more player"),
      disabled: true,
      title: reason,
    });
    expect(lobbyPrimary(table(1, option), host).title).toBe(reason);
    expect(lobbyPrimary(short, { ...host, me: null }).kind).toBe("open");
    expect(readiness(short, host.me, { bots: true })).toMatchObject({
      lead: "1 seat open",
      status: reason,
    });
    expect(allDecksIn(short)).toBe(false);

    const full = table(players, option);
    expect(lobbyPrimary(full, host)).toMatchObject({ kind: "start", disabled: false });
    expect(lobbyPrimary(full, { ...host, me: null }).kind).toBe("start");
    expect(readiness(full, host.me, { bots: true }).status).toBe("Every deck is in");

    // "You can start the game" is said when the last player arrives.
    const before = observeReady(NO_MEMORY, [table(players - 2, option)]);
    const almost = observeReady(before.memory, [short]);
    expect(almost.moments).toEqual([]);
    expect(observeReady(almost.memory, [full]).moments).toHaveLength(1);
  });

  it("still names a missing deck first, and people whose seats are held", () => {
    const g = table(3, { two_headed_giant: true });
    g.players[2] = seat(2, { deck_uploaded: false });
    expect(readiness(g, host.me, { bots: true }).status).toBe("waiting on P2's deck");
    const held = table(3, { two_headed_giant: true, held_seats: 1 });
    expect(readiness(held, host.me, { bots: true }).status).toBe(
      "waiting for the people who reserved",
    );
  });

  it("a free-for-all table still starts with two or more", () => {
    for (const n of [2, 3, 4]) {
      expect(lobbyPrimary(table(n), host).kind).toBe("start");
      expect(allDecksIn(table(n))).toBe(true);
    }
    expect(lobbyPrimary(table(1), host).label).toBe(L.waitingFor("players"));
  });
});

describe("teamOptionBlocked", () => {
  it("allows one option at a time, in a format that seats four", () => {
    expect(teamOptionBlocked({}, "two_headed_giant")).toBeNull();
    expect(teamOptionBlocked({ format: "oathbreaker" }, "emperor")).toBeNull();
    for (const key of ["two_headed_giant", "emperor", "star"] as const) {
      expect(teamOptionBlocked({ format: "standard" }, key)).toBe("Standard is for two players.");
    }
    expect(teamOptionBlocked({ two_headed_giant: true }, "emperor")).toBe(
      `Turn off ${L.twoHeadedGiantSetting} first.`,
    );
    expect(teamOptionBlocked({ emperor: true }, "two_headed_giant")).toBe(
      `Turn off ${L.emperorSetting} first.`,
    );
  });

  it("never stops one that is on from being turned off", () => {
    const both = { two_headed_giant: true, emperor: true, format: "standard" };
    expect(teamOptionBlocked(both, "two_headed_giant")).toBeNull();
    expect(teamOptionBlocked(both, "emperor")).toBeNull();
  });
});

describe("the life the teams start at", () => {
  it("is on the table's settings line beside the option", () => {
    expect(
      settingsSummary({ ...DEFAULT_TABLE_SETTINGS, starting_life: 30, two_headed_giant: true }),
    ).toBe(`30 life · 1 undo · ${L.twoHeadedGiantSetting}`);
    expect(settingsSummary(DEFAULT_TABLE_SETTINGS)).toBe("40 life · 1 undo · standard rules");
  });

  it.each<[SetupSettings, string]>([
    [{ starting_life: 40 }, ""],
    [{ starting_life: 40, starting_life_chosen: false }, ""],
    [{ starting_life: 30 }, ""],
    [{ starting_life: 40, starting_life_chosen: true }, "starting life 40"],
    [{ starting_life: 60 }, "starting life 60"],
  ])("a saved setup with %o says %j", (settings, said) => {
    const line = setupSummary({
      settings: { two_headed_giant: true, ...settings },
      bots: [],
      tablemates: [],
    });
    expect(line).toBe([L.twoHeadedGiantSetting, "no bots", said].filter(Boolean).join(" · "));
  });
});
