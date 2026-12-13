// ADR 0215 slice 3: the pure half of the scheduled-table pages: the
// zone arithmetic the form sends, the words the pages say, and which
// buttons a viewer gets.

import { describe, expect, it } from "vitest";

import { L } from "./labels";
import {
  defaultStart,
  discordEventLine,
  discordSignInURL,
  personName,
  repeatText,
  lengthText,
  offsetMs,
  previewLine,
  planActions,
  removable,
  reserveLabel,
  scheduleErrorLine,
  seatsLine,
  startLine,
  startProblem,
  utcToZoned,
  maxSaved,
  youChip,
  youLine,
  zoneChoices,
  zoneCity,
  zonedToUTC,
  type Plan,
} from "./scheduled";
import { LobbyApiError } from "./session";

const START = Date.UTC(2026, 11, 18, 0, 30); // Fri 18 Dec 2026, 19:30 in New York

function plan(over: Partial<Plan> = {}): Plan {
  return {
    id: "p1",
    name: "Friday pod",
    host: "Ann",
    host_zone: "America/New_York",
    starts_at: START,
    ends_at: START + 3 * 3_600_000,
    doors_open_at: START - 15 * 60_000,
    held_until: START + 10 * 60_000,
    length_minutes: 180,
    players: 4,
    status: "scheduled",
    open_seats: 2,
    waitlist: 0,
    options: {},
    ...over,
  };
}

describe("zone arithmetic (§8)", () => {
  it("reads a wall-clock date and time in a zone as one instant", () => {
    expect(zonedToUTC("2026-12-17", "19:30", "America/New_York")).toBe(START);
    expect(zonedToUTC("2026-12-18", "00:30", "UTC")).toBe(START);
    expect(zonedToUTC("2026-12-18", "09:30", "Asia/Tokyo")).toBe(START);
  });

  it("keeps the wall clock across a daylight-saving change", () => {
    // 19:30 in New York is 23:30 UTC in summer and 00:30 UTC in winter.
    expect(zonedToUTC("2026-07-03", "19:30", "America/New_York")).toBe(
      Date.UTC(2026, 6, 3, 23, 30),
    );
    expect(offsetMs(Date.UTC(2026, 6, 3, 23, 30), "America/New_York")).toBe(-4 * 3_600_000);
    expect(offsetMs(START, "America/New_York")).toBe(-5 * 3_600_000);
  });

  it("refuses what isn't a date and a time", () => {
    expect(zonedToUTC("", "19:30", "UTC")).toBeNull();
    expect(zonedToUTC("2026-12-18", "7pm", "UTC")).toBeNull();
    expect(zonedToUTC("2026-12-18", "19:30", "Not/AZone")).toBeNull();
  });

  it("round-trips through the form's fields", () => {
    expect(utcToZoned(START, "America/New_York")).toEqual({ date: "2026-12-17", time: "19:30" });
    expect(utcToZoned(START, "Europe/London")).toEqual({ date: "2026-12-18", time: "00:30" });
  });

  it("starts the form tomorrow at 19:30", () => {
    expect(defaultStart(Date.UTC(2026, 11, 11, 12), "UTC")).toEqual({
      date: "2026-12-12",
      time: "19:30",
    });
  });

  it("lists the browser's zone and UTC among the choices", () => {
    const zones = zoneChoices("Mars/Olympus_Mons");
    expect(zones).toContain("Mars/Olympus_Mons");
    expect(zones).toContain("UTC");
    expect(zoneCity("America/Los_Angeles")).toBe("Los Angeles");
  });

  it("says why a start would be refused (§12)", () => {
    const now = START - 3_600_000;
    expect(startProblem(null, now)).toMatch(/date and a time/);
    expect(startProblem(now + 10 * 60_000, now)).toMatch(/30 minutes/);
    expect(startProblem(now + 31 * 86_400_000, now)).toMatch(/30 days/);
    expect(startProblem(START, now)).toBe("");
  });
});

describe("the words", () => {
  it("shows the start in the viewer's zone, and the host's time when it differs", () => {
    const p = plan({ host_zone: "America/Los_Angeles" });
    expect(startLine(p, "America/Los_Angeles", "en-US")).toBe("Thu, Dec 17, 4:30 PM");
    expect(startLine(p, "America/New_York", "en-US")).toBe(
      "Thu, Dec 17, 7:30 PM · 4:30 PM for the host, Los Angeles",
    );
  });

  it("reads the start back to the host in the zone they picked", () => {
    expect(previewLine(START, "UTC", "UTC", "en-US")).toBe("Fri, Dec 18, 12:30 AM");
    expect(previewLine(START, "America/New_York", "UTC", "en-US")).toBe(
      "Thu, Dec 17, 7:30 PM in New York, which is Fri, Dec 18, 12:30 AM your time",
    );
  });

  it("counts seats and the waitlist for everyone", () => {
    expect(seatsLine({ open_seats: 1, players: 4, waitlist: 2 })).toBe(
      "1 of 4 seats open · 2 on the waitlist",
    );
    expect(seatsLine({ open_seats: 0, players: 3, waitlist: 0 })).toBe("All 3 seats taken");
    expect(lengthText(180)).toBe("3 hours");
  });

  it("names your place", () => {
    expect(youChip(plan({ is_host: true }))).toBe("Host");
    expect(youChip(plan({ you: { state: "waiting", position: 2 } }))).toBe("Waitlist 2");
    expect(youChip(plan({ you: { state: "seat", position: 3 } }))).toBe("Reserved");
    expect(youLine(plan({ you: { state: "seat", position: 3 } }))).toBe(
      "You have a seat (3 of 4).",
    );
    expect(youLine(plan({ you: { state: "waiting", position: 1 } }))).toMatch(
      /number 1 on the waitlist/,
    );
    expect(youLine(plan({ is_host: true, you: { state: "seat", position: 1 } }))).toBe(
      "You're the host: you hold seat 1.",
    );
    expect(youLine(plan())).toBe("");
  });

  it("offers the waitlist once every seat is reserved", () => {
    expect(reserveLabel(plan({ open_seats: 1 }))).toBe(L.reserveSeat);
    expect(reserveLabel(plan({ open_seats: 0 }))).toBe(L.joinWaitlist);
  });

  it("reads the server's refusals as sentences", () => {
    expect(scheduleErrorLine(new LobbyApiError(503, "x"))).toMatch(/aren’t available/);
    expect(scheduleErrorLine(new LobbyApiError(404, "x"))).toMatch(/isn’t there/);
    expect(scheduleErrorLine(new LobbyApiError(409, "The calendar is full"))).toBe(
      "The calendar is full.",
    );
    expect(scheduleErrorLine(new Error("boom"))).toMatch(/Try again/);
  });
});

describe("which buttons a viewer gets", () => {
  it("gives a signed-out visitor Sign in only, and only while the plan is live", () => {
    expect(planActions(plan(), false)).toEqual({
      signIn: true,
      reserve: false,
      leave: false,
      claim: false,
      toTable: false,
      cancel: false,
      answerSaved: false,
      saveSeat: false,
    });
    expect(planActions(plan({ status: "cancelled" }), false).signIn).toBe(false);
  });

  it("gives a stranger Reserve, and someone on the list Leave", () => {
    expect(planActions(plan(), true).reserve).toBe(true);
    const on = planActions(plan({ you: { state: "waiting", position: 1 } }), true);
    expect(on.reserve).toBe(false);
    expect(on.leave).toBe(true);
    expect(planActions(plan({ you: { state: "lapsed" } }), true).reserve).toBe(true);
    expect(planActions(plan({ you: { state: "removed" } }), true).reserve).toBe(false);
  });

  it("gives a held seat Take your seat once the doors open", () => {
    const held = { state: "held" as const, position: 2, held_until: START + 600_000 };
    expect(planActions(plan({ you: held }), true).claim).toBe(false);
    expect(planActions(plan({ status: "open", you: held }), true).claim).toBe(true);
    expect(planActions(plan({ status: "open", you: { state: "seated" } }), true).toTable).toBe(
      true,
    );
  });

  it("gives the host Cancel before the doors open, and never Reserve or Leave", () => {
    const host = plan({ is_host: true, you: { state: "seat", position: 1 } });
    const a = planActions(host, true);
    expect(a.cancel).toBe(true);
    expect(a.reserve).toBe(false);
    expect(a.leave).toBe(false);
    expect(planActions({ ...host, status: "open" }, true).cancel).toBe(false);
  });

  it("lets the host remove anyone but themself, a removed row or a seated one", () => {
    expect(removable({ display_name: "Bea", state: "seat", discord_id: "2" })).toBe(true);
    expect(removable({ display_name: "Ann", state: "seat", host: true, discord_id: "1" })).toBe(
      false,
    );
    expect(removable({ display_name: "Cal", state: "removed", discord_id: "3" })).toBe(false);
    expect(removable({ display_name: "Dee", state: "seated", discord_id: "4" })).toBe(false);
    expect(removable({ display_name: "Eve", state: "waiting" })).toBe(false);
  });
});

describe("seats saved for friends (ADR 0215 slice 9)", () => {
  it("gives a friend a seat was saved for Take or Decline, not Reserve, before the doors", () => {
    const saved = planActions(plan({ you: { state: "saved" } }), true);
    expect(saved.answerSaved).toBe(true);
    expect(saved.reserve).toBe(false);
    expect(saved.leave).toBe(false);
    expect(planActions(plan({ status: "open", you: { state: "saved" } }), true).answerSaved).toBe(
      false,
    );
    expect(youLine(plan({ host: "Ann", you: { state: "saved" } }))).toContain(
      "Ann saved you a seat",
    );
    expect(youChip({ you: { state: "saved" } })).toBe("Seat saved for you");
  });

  it("offers the host Save a seat only before the doors and with a seat free", () => {
    const host = { is_host: true, you: { state: "seat" as const, position: 1 } };
    expect(planActions(plan({ ...host, open_seats: 2 }), true).saveSeat).toBe(true);
    expect(planActions(plan({ ...host, open_seats: 0 }), true).saveSeat).toBe(false);
    expect(planActions(plan({ ...host, open_seats: 2, status: "open" }), true).saveSeat).toBe(
      false,
    );
    expect(planActions(plan({ open_seats: 2 }), true).saveSeat).toBe(false);
    expect(maxSaved(4)).toBe(3);
    expect(maxSaved(2)).toBe(1);
  });
});

describe("discordEventLine", () => {
  it("tells the host where the Discord event stands, and nothing when off", () => {
    expect(discordEventLine("posted")).toContain("in the Discord server’s events");
    expect(discordEventLine("pending")).toContain("being added");
    expect(discordEventLine("unavailable")).toContain("Reserving here still works");
    expect(discordEventLine(undefined)).toBe("");
  });
});

describe("Interested in Discord (ADR 0215 slice 5)", () => {
  it("names a member with no account, and starts a sign-in from the page", () => {
    expect(personName({ display_name: "Bea" })).toBe("Bea");
    expect(personName({ display_name: "" })).toBe("A Discord member");
    expect(discordSignInURL("a b")).toBe("/auth/discord/start?scheduled=a%20b");
  });
});

describe("series (ADR 0215 slice 8)", () => {
  it("names the cadence", () => {
    expect(repeatText(1)).toBe("Every week");
    expect(repeatText(2)).toBe("Every other week");
  });
});
