import { describe, it, expect } from "vitest";

import {
  formatTimerLeft,
  promptTimer,
  promptTimerText,
  timerLeftNow,
  timerTitle,
} from "./wallTimers";
import type { WallTimerView } from "./protocol";

const running: WallTimerView = {
  id: "t",
  source_name: "Noyd, Keeper of the Void",
  length_ms: 1_800_000,
  remaining_ms: 90_000,
  running: true,
};

describe("wall timers (S8-20)", () => {
  it("formats minutes and hours", () => {
    expect(formatTimerLeft(1_800_000)).toBe("30:00");
    expect(formatTimerLeft(61_001)).toBe("1:02");
    expect(formatTimerLeft(3_723_000)).toBe("1:02:03");
    expect(formatTimerLeft(-5)).toBe("0:00");
  });

  it("counts down locally only while running", () => {
    expect(timerLeftNow(running, 1000, 11_000)).toBe(80_000);
    expect(timerLeftNow(running, 1000, 999_999)).toBe(0);
    expect(timerLeftNow({ ...running, running: false }, 1000, 11_000)).toBe(90_000);
  });

  it("titles the marker with the card and its state", () => {
    expect(timerTitle(running, 80_000)).toBe("Noyd, Keeper of the Void's timer: 1:20 left");
    expect(timerTitle({ ...running, running: false }, 80_000)).toContain("paused");
    expect(timerTitle({ ...running, running: false, remaining_ms: 0 }, 0)).toBe(
      "Noyd, Keeper of the Void's timer has run out",
    );
  });
});

describe("timed prompts (S9-09)", () => {
  const timed: WallTimerView = {
    id: "p",
    source_name: "Scavenger Hunt",
    length_ms: 10_000,
    remaining_ms: 7_400,
    running: true,
    prompt_id: "choice-1",
  };
  const seats = [
    { id: "me", timers: [running, timed] },
    { id: "them", timers: [{ ...timed, prompt_id: "choice-2" }] },
  ];

  it("finds the prompt's timer on the chooser's seat only", () => {
    expect(promptTimer(seats, "me", "choice-1")).toBe(timed);
    expect(promptTimer(seats, "me", "choice-2")).toBeNull();
    expect(promptTimer(seats, "nobody", "choice-1")).toBeNull();
  });

  it("words the countdown", () => {
    expect(promptTimerText(timed, 7_400)).toBe("0:08 left");
    expect(promptTimerText({ ...timed, running: false }, 7_400)).toBe(
      "0:08 left (paused while a seat is away)",
    );
    expect(promptTimerText(timed, 0)).toBe("Time is up");
  });
});
