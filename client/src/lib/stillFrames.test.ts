// Turning a tablet mid-combat: the board has its new size in one frame,
// the rows refit their cards over the next several, and an arrow measured
// only on the resize stayed where the cards had been.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { followUntilStill } from "./stillFrames";

let queue: FrameRequestCallback[] = [];

/** Runs up to `n` animation frames; returns how many had a callback. */
function frames(n: number): number {
  let ran = 0;
  for (; ran < n && queue.length > 0; ran++) {
    const now = queue;
    queue = [];
    for (const cb of now) cb(0);
  }
  return ran;
}

beforeEach(() => {
  queue = [];
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => queue.push(cb));
  vi.stubGlobal("cancelAnimationFrame", () => (queue = []));
});
afterEach(() => vi.unstubAllGlobals());

describe("followUntilStill", () => {
  it("measures on while the cards move, and stops once they are still", () => {
    let x = 0;
    let last = -1;
    followUntilStill(() => [(last = x)]);
    for (x = 100; x < 1000; x += 100) frames(5);
    expect(frames(1000)).toBeLessThan(30);
    expect(last).toBe(x);
  });

  it("counts a flyer's sway of a pixel or two as still", () => {
    let i = 0;
    followUntilStill(() => [100 + (i++ % 2)]);
    expect(frames(1000)).toBeLessThan(30);
  });

  it("waits by the clock when frames are slow", () => {
    let now = 0;
    vi.spyOn(performance, "now").mockImplementation(() => now);
    const measure = vi.fn(() => ((now += 80), [100]));
    followUntilStill(measure);
    frames(1000);
    // The first look, then five still frames: 400ms, not fifteen (1.2s).
    expect(measure).toHaveBeenCalledTimes(6);
    vi.restoreAllMocks();
  });

  it("gives up on something that never stops moving", () => {
    let x = 0;
    followUntilStill(() => [(x += 10)]);
    expect(frames(1000)).toBeLessThan(300);
  });

  it("measures once when nothing is drawn, and not at all once cancelled", () => {
    const none = vi.fn(() => []);
    followUntilStill(none);
    frames(10);
    expect(none).toHaveBeenCalledTimes(1);

    const cancelled = vi.fn(() => [1]);
    followUntilStill(cancelled)();
    frames(10);
    expect(cancelled).not.toHaveBeenCalled();
  });
});
