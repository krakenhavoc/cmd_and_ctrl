// @vitest-environment jsdom
//
// #9028: the dev replay scrubber's Play button shows a play sign, and its
// counter agrees with the slider, at live too.

import { afterEach, expect, it, vi } from "vitest";

import ReplayScrubber from "./components/dev/ReplayScrubber.svelte";
import { cleanup, click, flushSync, render } from "./test/render.svelte";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows a play sign, and the frame the slider is on", async () => {
  const line = (seq: number) =>
    JSON.stringify({
      seq,
      game: {
        id: "g",
        state: "active",
        seats: [],
        battlefield: { cards: [] },
        turn: { number: 1 },
      },
    });
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => new Response([1, 2, 3].map(line).join("\n"), { status: 200 })),
  );
  let index: number | null = null;
  const { container, setProps } = render<Record<string, unknown>>(ReplayScrubber as never, {
    gameID: "g",
    index,
    onselect: (_: unknown, i: number | null) => (index = i),
  });
  click(container.querySelector("button")!);
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
  flushSync();

  const at = (i: number | null) => {
    setProps({ index: i });
    const slider = container.querySelector<HTMLInputElement>("input[type=range]")!;
    return [container.querySelector(".pos")?.textContent, Number(slider.value) + 1];
  };
  expect(index).toBe(2);
  expect(at(0)).toEqual(["1/3", 1]);
  expect(at(1)).toEqual(["2/3", 2]);
  // Back to live: the slider rests at the end.
  expect(at(null)).toEqual(["3/3", 3]);
  expect(container.querySelector('button[title="play"]')?.textContent?.trim()).toMatch(/^▶/);
});
