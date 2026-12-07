// @vitest-environment jsdom
//
// S9-12: "Choose any number of modes that total exactly 4. You may
// choose the same mode more than once." (Pick Your Poison). The picker
// sums each bullet's bracketed weight, shows it as "[n]", refuses a
// bullet that would pass the total, and confirms only on the total.

import { describe, it, expect, afterEach } from "vitest";

import ModePickerModal from "./components/board/ModePickerModal.svelte";
import type { CardView } from "./protocol";
import { render, click, cleanup } from "./test/render.svelte";
import DockHarness from "./test/DockHarness.svelte";

afterEach(cleanup);

function pickYourPoison(): CardView {
  return {
    instance_id: "pyp-1",
    name: "Pick Your Poison",
    owner: "me",
    controller: "me",
    modes: {
      prompt: "Choose any number of modes that total exactly 4",
      min: 1,
      max: 4,
      repeatable: true,
      pawprints: 4,
      exact_total: true,
      options: [
        { label: "Put a +1/+1 counter on target creature.", pawprints: 1 },
        { label: "Create a 1/1 black Snake creature token with deathtouch.", pawprints: 2 },
        { label: "All creatures get -2/-2 until end of turn.", pawprints: 4 },
      ],
    },
  } as unknown as CardView;
}

const optionButtons = (c: HTMLElement): HTMLElement[] =>
  Array.from(c.querySelectorAll(".dock-sheet .prompt-options .prompt-opt")) as HTMLElement[];
const text = (el: Element | null | undefined): string =>
  el?.textContent?.replace(/\s+/g, " ").trim() ?? "";
const castButton = (c: HTMLElement): HTMLButtonElement =>
  [...c.querySelectorAll<HTMLButtonElement>(".dock-bar button.request-primary")][0];

function mountPicker(confirmed: number[][]) {
  return render(
    DockHarness as never,
    {
      component: ModePickerModal,
      props: {
        card: pickYourPoison(),
        onConfirm: (modes: number[]) => confirmed.push(modes),
        onCancel: () => {},
      },
    } as never,
  );
}

describe("ModePickerModal — modes that total exactly N (S9-12)", () => {
  it("shows each bullet's printed weight in brackets, not as {P}", () => {
    const { container } = mountPicker([]);
    const opts = optionButtons(container);
    expect(opts.map((o) => text(o.querySelector(".paws")))).toEqual(["[1]", "[2]", "[4]"]);
  });

  it("confirms only when the weights reach the total", () => {
    const confirmed: number[][] = [];
    const { container } = mountPicker(confirmed);
    const opts = optionButtons(container);

    click(opts[1]); // 2
    expect(text(container.querySelector(".prompt-count"))).toBe("2 / 4");
    expect(castButton(container).disabled).toBe(true);
    click(opts[0]); // 3
    expect(castButton(container).disabled).toBe(true);
    // The [4] bullet would pass the total.
    expect(opts[2].getAttribute("aria-disabled")).toBe("true");
    click(opts[0]); // 4
    expect(text(container.querySelector(".prompt-count"))).toBe("4 / 4");
    expect(castButton(container).disabled).toBe(false);
    click(castButton(container));
    expect(confirmed).toEqual([[1, 0, 0]]);
  });
});
