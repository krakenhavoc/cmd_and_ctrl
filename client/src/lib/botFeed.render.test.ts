// @vitest-environment jsdom
//
// How long a line stays in BotFeed (#9297): ordinary lines go by
// themselves, what the table must be told does not.
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import BotFeed from "./components/BotFeed.svelte";
import { LINE_LIFE_MS } from "./botChat";
import { defaultSettings, settings } from "./settings";
import { cleanup, flushSync, render } from "./test/render.svelte";
import type { ChatMessage } from "./ws";

beforeEach(() => {
  vi.useFakeTimers();
  const s = defaultSettings();
  settings.set({ ...s, gameplay: { ...s.gameplay, showBotReasoning: true } });
});
afterEach(() => {
  cleanup();
  settings.set(defaultSettings());
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const line = (kind: string, text: string): ChatMessage =>
  ({
    id: text,
    authorID: "ag",
    authorName: "Robo",
    text,
    at: new Date(),
    kind,
    reason: "",
  }) as ChatMessage;

const mount = (chat: ChatMessage[], covered = false) =>
  render<Record<string, unknown>>(BotFeed as never, {
    chat,
    seats: [{ id: "ag", is_agent: true, agent_client: "claude-code" }],
    covered,
  });
const feed = (...chat: ChatMessage[]): HTMLElement => mount(chat).container;
function wait(ms: number): void {
  vi.advanceTimersByTime(ms);
  flushSync();
}

describe("how long a line stays on the board", () => {
  it("takes away what an agent said and a bot's reasoning, and nothing else", () => {
    const c = feed(
      line("say", "I would draw two"),
      line("bot_reasoning", "Cast Lightning Bolt"),
      line("bot_improvisation", "Grim Tutor by hand"),
      line("bot_notice", "running without its model"),
    );
    wait(LINE_LIFE_MS - 1);
    expect(c.querySelectorAll(".bot-line")).toHaveLength(4);
    wait(1);
    expect(c.textContent).not.toContain("I would draw two");
    expect(c.textContent).not.toContain("Cast Lightning Bolt");
    wait(LINE_LIFE_MS * 10);
    expect(c.textContent).toContain("Grim Tutor by hand");
    expect(c.textContent).toContain("running without its model");
  });

  it.each([
    ["pointerenter", "pointerleave"],
    ["focusin", "focusout"],
  ])("keeps a line from %s to %s, then starts again", (enter, leave) => {
    const c = feed(line("say", "hello"));
    const el = c.querySelector(".bot-line")!;
    wait(LINE_LIFE_MS - 1);
    el.dispatchEvent(new Event(enter));
    wait(LINE_LIFE_MS * 3);
    expect(c.textContent).toContain("hello");
    el.dispatchEvent(new Event(leave));
    wait(LINE_LIFE_MS - 1);
    expect(c.textContent).toContain("hello");
    wait(1);
    expect(c.textContent).not.toContain("hello");
  });

  it("keeps a line while the opening hand is over it", () => {
    const { container, setProps } = mount([line("say", "hello")], true);
    wait(LINE_LIFE_MS * 3);
    expect(container.textContent).toContain("hello");
    setProps({ covered: false });
    wait(LINE_LIFE_MS - 1);
    expect(container.textContent).toContain("hello");
    wait(1);
    expect(container.textContent).not.toContain("hello");
  });

  it("keeps a line while the tab is hidden", () => {
    const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true);
    const c = feed(line("say", "hello"));
    wait(LINE_LIFE_MS * 3);
    expect(c.textContent).toContain("hello");
    hidden.mockReturnValue(false);
    wait(LINE_LIFE_MS);
    expect(c.textContent).not.toContain("hello");
  });
});
