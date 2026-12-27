// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import MatchClock from "./components/board/MatchClock.svelte";
import type { SideboardingView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("the clock between games", () => {
  // On a slow device a millisecond passes between any two reads. The effect
  // that notes the frame's arrival must not run again because of that.
  it("starts when every read of the time is later than the last", () => {
    let t = 1_000_000;
    vi.spyOn(Date, "now").mockImplementation(() => ++t);
    const sideboarding = {
      deadline: "2026-11-11T00:03:00Z",
      seconds_left: 125,
    } as SideboardingView;
    const { container } = render(
      MatchClock as never,
      { sideboarding, label: "Time left" } as never,
    );
    expect(container.querySelector('[role="timer"]')?.textContent).toBe("2:05");
  });
});
