// @vitest-environment jsdom
//
// #519, the rendered half: the board admitting it is stale.
//
// The unit tests next door pin the copy. This pins the thing the copy
// was useless without — that it actually reaches the DOM, in each of
// the three states a player meets, with a live region a screen reader
// will read and a retry a mouse can press.

import { describe, it, expect, afterEach, vi } from "vitest";

import ConnectionBanner from "./components/ConnectionBanner.svelte";
import { STALE_BOARD_SENTENCE } from "./connectionBanner";
import { L } from "./labels";
import { click, cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

function mount(props: Record<string, unknown>) {
  return render(ConnectionBanner as never, props);
}

function banner(container: HTMLElement): HTMLElement | null {
  return container.querySelector(".connection-banner");
}

function liveRegion(container: HTMLElement): HTMLElement | null {
  return container.querySelector('[role="status"][aria-live="polite"]');
}

describe("the connection banner", () => {
  it("is absent on a live connection", () => {
    const { container } = mount({ status: "connected" });
    expect(banner(container)).toBeNull();
  });

  // The opening dial of a fresh mount has no snapshot to be stale
  // about; a banner here would fire on every normal page load.
  it("is absent on the opening dial", () => {
    const { container } = mount({ status: "connecting" });
    expect(banner(container)).toBeNull();
  });

  it("appears while reconnecting, and says what the board is", () => {
    const { container } = mount({ status: "reconnecting", attempt: 2 });
    const el = banner(container);
    expect(el).not.toBeNull();
    expect(el?.textContent).toContain("Connection lost");
    expect(el?.textContent).toContain(STALE_BOARD_SENTENCE);
  });

  it("carries the attempt count", () => {
    const { container } = mount({ status: "reconnecting", attempt: 4 });
    expect(banner(container)?.textContent).toContain("attempt 4");
  });

  it("appears when the client has given up", () => {
    const { container } = mount({ status: "disconnected" });
    expect(banner(container)?.textContent).toContain("Disconnected");
  });

  it("distinguishes the two stale states by tone", () => {
    const { container, setProps } = mount({ status: "reconnecting", attempt: 1 });
    expect(banner(container)?.classList.contains("tone-retrying")).toBe(true);
    setProps({ status: "disconnected" });
    expect(banner(container)?.classList.contains("tone-lost")).toBe(true);
  });

  // #1475: the dead-session state, its own tone.
  it("appears when the session has ended", () => {
    const { container } = mount({ status: "session_ended" });
    const el = banner(container);
    expect(el).not.toBeNull();
    expect(el?.classList.contains("tone-ended")).toBe(true);
    expect(el?.textContent).toContain("session ended");
  });

  // #5082: an archived table, its own words and no retry button.
  it("says the table was closed and links to Tables", () => {
    const { container } = mount({ status: "table_closed", onRetry: vi.fn() });
    const el = banner(container);
    expect(el?.classList.contains("tone-ended")).toBe(true);
    expect(el?.textContent).toContain(L.gameClosed);
    expect(container.querySelector("button.retry")).toBeNull();
    expect(container.querySelector("a.leave")?.getAttribute("href")).toBe("#/lobby");
  });

  // The whole point: it goes away on its own when the table comes
  // back, without anything having to blank the board to prove it.
  it("clears when the connection returns", () => {
    const { container, setProps } = mount({ status: "reconnecting", attempt: 3 });
    expect(banner(container)).not.toBeNull();
    setProps({ status: "connected", attempt: 0 });
    expect(banner(container)).toBeNull();
  });
});

describe("the retry control", () => {
  it("calls back when pressed", () => {
    const onRetry = vi.fn();
    const { container } = mount({ status: "reconnecting", attempt: 1, onRetry });
    const button = container.querySelector("button.retry");
    expect(button).not.toBeNull();
    click(button as Element);
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("is omitted when no handler was given", () => {
    const { container } = mount({ status: "disconnected" });
    expect(container.querySelector("button.retry")).toBeNull();
  });

  // #1475: a dead session cannot be fixed by dialling harder, so this
  // renders a real link instead of the retry button — even when a
  // handler was passed, the way Game.svelte always passes one.
  it("is replaced by a Login link for a guest whose session ended", () => {
    const onRetry = vi.fn();
    const { container } = mount({ status: "session_ended", onRetry });
    expect(container.querySelector("button.retry")).toBeNull();
    const link = container.querySelector("a.leave");
    expect(link).not.toBeNull();
    expect(link?.getAttribute("href")).toBe("#/login");
  });

  it("links a signed-in identity to Tables instead", () => {
    const { container } = mount({ status: "session_ended", signedIn: true });
    const link = container.querySelector("a.leave");
    expect(link?.getAttribute("href")).toBe("#/lobby");
    expect(link?.textContent).toContain("Tables");
  });
});

// #8860: the strip lies over the command bar and its Lobby button.
describe("the way out", () => {
  const ALL_BANNERS = [
    "reconnecting",
    "disconnected",
    "session_ended",
    "table_closed",
    "table_missing",
    "no_seat",
    "seat_lost",
    "seat_elsewhere",
    "watch_lost",
    "admin_lost",
    "removed",
  ] as const;

  it.each(ALL_BANNERS)("is in the %s banner", (status) => {
    const { container } = mount({ status, onRetry: vi.fn(), onLeave: vi.fn() });
    expect(banner(container)?.querySelectorAll(".leave").length).toBe(1);
  });

  it("is the table's own while the client is still trying", () => {
    const onLeave = vi.fn();
    const { container } = mount({ status: "reconnecting", onLeave, leaveLabel: "Back to draft" });
    const button = container.querySelector("button.leave");
    expect(button?.textContent).toBe("Back to draft");
    click(button as Element);
    expect(onLeave).toHaveBeenCalledTimes(1);
  });

  it("is the draft in a match's ended banner", () => {
    const place = { kind: "match", draftHref: "#/draft/d-1", draftSeat: true };
    const { container } = mount({ status: "table_missing", place, onRetry: vi.fn() });
    expect(container.querySelector("button.retry")).toBeNull();
    const link = container.querySelector("a.leave");
    expect(link?.textContent).toBe(L.draftBackToDraft);
    expect(link?.getAttribute("href")).toBe("#/draft/d-1");
  });

  // #8907: Back must not lead to a practice game that is over.
  it("opens another practice game in this one's place", () => {
    location.hash = "#/games/old";
    const before = history.length;
    const { container } = mount({ status: "table_missing", place: { kind: "practice" } });
    expect(container.querySelector("a.also")?.getAttribute("href")).toBe("#/lobby");
    click(container.querySelector("a.leave") as Element);
    expect(location.hash).toBe("#/practice");
    expect(history.length).toBe(before);
  });

  it("sits beside Try again for a missing table and Back to your seat", () => {
    const onRetry = vi.fn();
    const { container, setProps } = mount({ status: "table_missing", onRetry });
    expect(container.querySelector("button.retry")?.textContent).toBe("Try again");
    expect(container.querySelector("a.leave")?.getAttribute("href")).toBe("#/lobby");
    setProps({ status: "seat_elsewhere", onRetry });
    expect(container.querySelector("button.retry")?.textContent).toBe(L.backToSeat);
    click(container.querySelector("button.retry") as Element);
    expect(onRetry).toHaveBeenCalledTimes(1);
  });
});

describe("with no board behind it", () => {
  it("is a card once the client has its answer, and a strip until then", () => {
    const { container, setProps } = mount({ status: "reconnecting", attempt: 1, hasBoard: false });
    expect(banner(container)?.classList.contains("as-card")).toBe(false);
    setProps({ status: "no_seat", hasBoard: false });
    expect(banner(container)?.classList.contains("as-card")).toBe(true);
    setProps({ status: "no_seat", hasBoard: true });
    expect(banner(container)?.classList.contains("as-card")).toBe(false);
  });
});

describe("the live region", () => {
  // Mounted outside the {#if} on purpose. A region that appears at the
  // same moment its content does may not be announced at all, and
  // recovery — which the banner signals by silently vanishing — has to
  // be announced too.
  it("exists even on a healthy connection", () => {
    const { container } = mount({ status: "connected" });
    expect(liveRegion(container)).not.toBeNull();
  });

  it("announces each of the three states distinctly", () => {
    const { container, setProps } = mount({ status: "connected" });
    const seen = new Set<string>();
    for (const status of ["connected", "reconnecting", "disconnected"] as const) {
      setProps({ status, attempt: 1 });
      seen.add(liveRegion(container)?.textContent?.trim() ?? "");
    }
    expect(seen.size).toBe(3);
  });

  it("says the table came back", () => {
    const { container, setProps } = mount({ status: "reconnecting", attempt: 1 });
    setProps({ status: "connected", attempt: 0 });
    expect(liveRegion(container)?.textContent).toContain("Reconnected");
  });

  // #2995: a fresh table connects for the first time; nothing dropped,
  // so nothing is "reconnected".
  it("stays silent on the first connect", () => {
    const { container, setProps } = mount({ status: "connecting" });
    setProps({ status: "connected", attempt: 0 });
    expect(liveRegion(container)?.textContent?.trim()).toBe("");
  });

  // A real GameClient starts "disconnected" and the route mounts the
  // banner before connect() runs, so that first state is not a drop.
  it("stays silent when the client starts disconnected and then connects", () => {
    const { container, setProps } = mount({ status: "disconnected" });
    setProps({ status: "connecting", attempt: 0 });
    setProps({ status: "connected", attempt: 0 });
    expect(liveRegion(container)?.textContent?.trim()).toBe("");
  });

  it("says reconnected after a drop to disconnected", () => {
    const { container, setProps } = mount({ status: "disconnected" });
    setProps({ status: "connected", attempt: 0 });
    setProps({ status: "disconnected" });
    setProps({ status: "connected", attempt: 0 });
    expect(liveRegion(container)?.textContent).toContain("Reconnected");
  });

  it("says reconnected after a drop, however it arrived", () => {
    const { container, setProps } = mount({ status: "connected" });
    setProps({ status: "reconnecting", attempt: 1 });
    setProps({ status: "connected", attempt: 0 });
    expect(liveRegion(container)?.textContent).toContain("Reconnected");
  });

  // Exactly one live region. The banner itself carries no live role,
  // so a state change is never read twice.
  it("is the only live region the component renders", () => {
    const { container } = mount({ status: "disconnected" });
    expect(container.querySelectorAll("[aria-live]").length).toBe(1);
  });
});
