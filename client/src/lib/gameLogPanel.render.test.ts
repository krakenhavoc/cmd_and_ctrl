// @vitest-environment jsdom
//
// gameLogPanel.render.test.ts — ADR 0119 §5 (S60, #2204). The log's
// `trigger` and `activate` entries carry a decorative mark beside the
// server's sentence; every other entry renders as it did.

import { readFileSync } from "node:fs";
import { join } from "node:path";

import { afterEach, describe, expect, it, vi } from "vitest";

import GameLogPanel from "./components/board/GameLogPanel.svelte";
import { cancelAction, pushDockRequest } from "./dock";
import { pushModalLayer } from "./modalLayers";
import type { CardView, GameView, LogEvent, PlayerView } from "./protocol";
import { cleanup, flushSync, render } from "./test/render.svelte";
import { pinZoom } from "./touchInspect";

afterEach(() => cleanup());

function line(seq: number, kind: LogEvent["kind"], text: string): LogEvent {
  return { seq, kind, seat: 0, text } as LogEvent;
}

function view(log: LogEvent[]): GameView {
  const seat = { id: "p1", name: "Alice" } as PlayerView;
  return { seats: [seat], log } as unknown as GameView;
}

// jsdom lays nothing out, so the layout rules are read from the source.
const css = readFileSync(
  join(process.cwd(), "src/lib/components/board/GameLogPanel.svelte"),
  "utf8",
);
const rule = (sel: string) => css.slice(css.indexOf(`  ${sel} {`)).split("}")[0];

describe("GameLogPanel", () => {
  it("marks a trigger and an activation, and no other line", () => {
    const { container } = render(GameLogPanel, {
      view: view([
        line(1, "step", "Turn 1 — Alice · precombat main"),
        line(2, "cast", "Alice cast Mulldrifter"),
        line(3, "trigger", "Alice's trigger: Mulldrifter — draw two cards"),
        line(4, "activate", "Alice activated Prodigal Sorcerer — {T}: deal 1 damage to any target"),
        line(5, "resolve", "Mulldrifter — draw two cards resolved"),
      ]),
      viewerID: "p1",
      onClose: () => {},
    });
    const rows = [...container.querySelectorAll("li.log-entry")];
    const marked = rows.filter((r) => r.querySelector(".log-icon"));
    expect(marked.map((r) => r.querySelector(".log-text")?.textContent)).toEqual([
      "Alice's trigger: Mulldrifter — draw two cards",
      "Alice activated Prodigal Sorcerer — {T}: deal 1 damage to any target",
    ]);
    for (const r of marked) {
      expect(r.querySelector(".log-icon")?.getAttribute("aria-hidden")).toBe("true");
      expect(r.classList.contains("tone-cast")).toBe(true);
    }
  });

  // ADR 0121 §3: the opening roll's two kinds render the server's
  // sentence as a plain line, with no mark.
  it("renders the opening roll and the starting player as the server's text", () => {
    const { container } = render(GameLogPanel, {
      view: view([
        line(1, "roll", "Alice rolled a d20: 17"),
        line(2, "opening_roll", "Alice won the opening roll with 17"),
        line(3, "starting_player", "Alice chose to take the first turn"),
      ]),
      viewerID: "p1",
      onClose: () => {},
    });
    const rows = [...container.querySelectorAll("li.log-entry")];
    const byText = (t: string) => rows.find((r) => r.querySelector(".log-text")?.textContent === t);
    const won = byText("Alice won the opening roll with 17");
    const first = byText("Alice chose to take the first turn");
    expect(won?.classList.contains("tone-cast")).toBe(true);
    expect(first?.classList.contains("tone-step")).toBe(true);
    expect(won?.querySelector(".log-icon")).toBeNull();
    expect(first?.querySelector(".log-icon")).toBeNull();
  });

  // The drawer ends above the action dock. When the dock grew after a line
  // arrived, the newest lines were left under the drawer's bottom edge.
  describe("when the drawer changes height", () => {
    // jsdom lays nothing out: give the body a size and a scroll position.
    function mountSized() {
      const { container, setProps } = render(GameLogPanel, {
        view: view([line(1, "cast", "Alice cast Mulldrifter")]),
        viewerID: "p1",
        dockHeight: 200,
        onClose: () => {},
      });
      const body = container.querySelector<HTMLElement>(".log-body")!;
      const size = { clientHeight: 400, scrollHeight: 1000 };
      Object.defineProperty(body, "clientHeight", { get: () => size.clientHeight });
      Object.defineProperty(body, "scrollHeight", { get: () => size.scrollHeight });
      return { body, size, setProps };
    }

    it("keeps the newest line in view for a reader at the bottom", () => {
      const { body, size, setProps } = mountSized();
      body.scrollTop = 600;
      body.dispatchEvent(new Event("scroll"));
      size.clientHeight = 300;
      setProps({ dockHeight: 300 });
      expect(body.scrollTop).toBe(1000); // the browser clamps it to the end
    });

    it("leaves a reader who has scrolled up where they are", () => {
      const { body, size, setProps } = mountSized();
      body.scrollTop = 200;
      body.dispatchEvent(new Event("scroll"));
      size.clientHeight = 300;
      setProps({ dockHeight: 300 });
      expect(body.scrollTop).toBe(200);
    });

    it("follows the tail when the window gets shorter", () => {
      const { body, size } = mountSized();
      body.scrollTop = 600;
      body.dispatchEvent(new Event("scroll"));
      size.clientHeight = 300;
      window.dispatchEvent(new Event("resize"));
      expect(body.scrollTop).toBe(1000);
    });
  });

  it("says so when none of it is the reader's, instead of that nothing happened", () => {
    const { container } = render(GameLogPanel, {
      view: view([line(1, "step", "Turn 1"), { ...line(2, "cast", "Bob cast Opt"), seat: 1 }]),
      viewerID: "p1",
      onClose: () => {},
    });
    const count = () => container.querySelector(".log-count")?.textContent;
    expect(count()).toBe("1 entry");
    container.querySelector<HTMLInputElement>(".log-filter input")!.click();
    flushSync();
    expect(count()).toBe("0 of 1");
    expect(container.querySelector(".log-body")?.textContent?.trim()).toBe(
      "Nothing involving you yet.",
    );
  });

  describe("Escape", () => {
    function open() {
      const onClose = vi.fn();
      render(GameLogPanel, { view: view([]), viewerID: "p1", onClose });
      const press = () =>
        document.body.dispatchEvent(
          new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }),
        );
      return { onClose, press };
    }

    it("closes the log", () => {
      const { onClose, press } = open();
      press();
      expect(onClose).toHaveBeenCalledTimes(1);
    });

    it("leaves it open for a dialog that closes on the same key", () => {
      const { onClose, press } = open();
      const drop = pushModalLayer();
      document.body.addEventListener("keydown", () => drop(), { once: true });
      press();
      expect(onClose).not.toHaveBeenCalled();
      press();
      expect(onClose).toHaveBeenCalledTimes(1);
    });

    it("leaves it open for a prompt whose Cancel is on the key", () => {
      const { onClose, press } = open();
      const cancel = cancelAction(() => {});
      const request = pushDockRequest({ rank: "flow", label: "pick a target", primary: cancel });
      press();
      expect(onClose).not.toHaveBeenCalled();
      request.close();
    });

    it("closes a card's zoom first", async () => {
      const { onClose, press } = open();
      pinZoom({ instance_id: "c1", name: "Opt" } as unknown as CardView);
      await new Promise((r) => setTimeout(r, 1)); // it takes the key from the next task
      press();
      expect(onClose).not.toHaveBeenCalled();
      press();
      expect(onClose).toHaveBeenCalledTimes(1);
    });
  });

  // A player's name can be one word of 40 characters, wider than the drawer.
  it("wraps a name with no spaces instead of running off the drawer", () => {
    expect(rule(".log-text")).toContain("overflow-wrap: anywhere");
    expect(rule(".log-text")).toContain("min-width: 0");
    expect(rule(".log-header")).toContain("overflow-wrap: anywhere");
  });

  // The turn header sticks to the top while its lines scroll under it.
  it("draws the turn header over the lines that scroll under it", () => {
    expect(rule(".log-header")).toContain("position: sticky");
    expect(rule(".log-header")).toContain("top: -0.2rem"); // .log-body's top padding
    expect(rule(".log-body")).toContain("padding: 0.2rem ");
    expect(rule(".log-header")).toContain("z-index: 1");
  });
});
