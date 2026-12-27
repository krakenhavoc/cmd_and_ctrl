import { expect, test, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import type { DraftCard, DraftView } from "../../client/src/lib/draft";

// The pages around the table on a touch tablet.
//
//   - The draft room's Build your deck panel stuck behind the site header, so
//     its heading and the build timer were hidden once the page scrolled.
//   - The deck went in from halfway down the page, and the rounds took its
//     place with "Play your match" far above the window.
//   - One of the five totals of a deck's coverage was stacked in a column.
//
// The draft is a stubbed socket: a real one is 42 picks to the build.

const ID = "6f1c2a9e-0000-4000-8000-000000000000";
const SIZES = [
  { width: 820, height: 1180 },
  { width: 1180, height: 820 },
];

const POOL: DraftCard[] = Array.from({ length: 42 }, (_, i) => ({
  id: `c${i}`,
  scryfall_id: `00000000-0000-4000-8000-${String(i).padStart(12, "0")}`,
  name: `Card ${i}`,
  mana_cost: `{${i % 5}}{G}`,
  mana_value: (i % 5) + 1,
  type_line: "Creature — Bear",
  colors: ["G"],
  rarity: "common",
}));

const building = (): DraftView =>
  ({
    id: ID,
    name: "Tablet draft",
    set: "blb",
    set_name: "Bloomburrow",
    booster: "play",
    mode: "pick_one",
    state: "done",
    phase: "building",
    solo: true,
    seats: 2,
    seq: 80,
    you: 0,
    round: 3,
    rounds: 3,
    pick: 14,
    pick_seconds: 60,
    best_of: 1,
    players: [
      { seat: 0, name: "Ian", host: true, connected: true, picked: 42 },
      { seat: 1, name: "Bot 1", bot: true, connected: true, picked: 42, built: true },
    ],
    picks: POOL,
    pool: POOL,
    build: {
      deadline: "2026-11-11T19:15:00Z",
      now: "2026-11-11T19:00:00Z",
      seconds: 900,
      deck_min: 40,
      submitted: false,
    },
  }) as unknown as DraftView;

const rounds = (): DraftView =>
  ({
    ...building(),
    seq: 81,
    phase: "rounds",
    build: undefined,
    deck: { main: POOL.map((c) => c.id), basics: {} },
    play: {
      round: 1,
      rounds: 3,
      matches: [[{ a: 0, b: 1, done: false, wins_a: 0, wins_b: 0 }]],
      standings: [
        { seat: 0, wins: 0, losses: 0, draws: 0 },
        { seat: 1, wins: 0, losses: 0, draws: 0 },
      ],
      yours: { a: 0, b: 1, done: false, wins_a: 0, wins_b: 0 },
      table: "0c0ffee0-0000-4000-8000-000000000000",
    },
  }) as unknown as DraftView;

/** Opens the draft room on the build. A submitted deck begins the rounds. */
async function openBuild(page: Page): Promise<void> {
  const frame = (payload: DraftView) => JSON.stringify({ v: 0, kind: "draft", id: "srv", payload });
  await page.routeWebSocket(/\/draft\//, (ws) => {
    ws.onMessage((raw) => {
      if (JSON.parse(String(raw)).kind === "draft_deck") ws.send(frame(rounds()));
    });
    ws.send(frame(building()));
  });
  await page.addInitScript((id) => {
    localStorage.setItem(
      `cmdctrl.draft.${id}`,
      JSON.stringify({ token: "seat-token", expiresAt: "2999-01-01T00:00:00Z" }),
    );
  }, ID);
  await page.goto(`/#/draft/${ID}`);
  await expect(page.getByTestId("draft-build")).toBeVisible({ timeout: 30_000 });
  await page.evaluate(() => window.scrollTo(0, 700));
}

test.setTimeout(60_000);

for (const viewport of SIZES) {
  test.describe(`at ${viewport.width}x${viewport.height}, by touch`, () => {
    test.use({ viewport, hasTouch: true });

    test("the build panel's heading and timer stay below the site header", async ({ page }) => {
      await openBuild(page);
      const heading = page.getByRole("heading", { name: L.draftBuildDeck });
      const clear = async (): Promise<number> => {
        const head = (await page.locator(".site-header").boundingBox())!;
        return (await heading.boundingBox())!.y - (head.y + head.height);
      };
      await expect.poll(clear, { message: "the heading is under the header" }).toBeGreaterThan(0);
    });

    test("a submitted deck brings the first round into view", async ({ page }) => {
      await openBuild(page);
      await page.getByRole("button", { name: L.draftSubmitDeck }).tap();
      const play = page.getByRole("button", { name: L.draftPlayMatch });
      await expect(play).toBeVisible();
      await expect(play).toBeInViewport({ ratio: 1 });
    });
  });
}

test("a deck's coverage totals are laid out alike", async ({ page }) => {
  await page.setViewportSize({ width: 820, height: 1180 });
  const zero = { manual: 0, unreviewed: 0, caveats: 0, automated: 0, no_effect: 0 };
  await page.route("**/deck-coverage", (route) =>
    route.fulfill({
      json: {
        deck_name: "",
        source: "text",
        source_url: "",
        deck_key: "",
        commanders: ["Atraxa, Praetors' Voice"],
        counts: { ...zero, automated: 1 },
        copies: { ...zero, automated: 1 },
        unknown_copies: 0,
        cards: [{ name: "Sol Ring", oracle_id: "o2", count: 1, bucket: "automated" }],
        unknown: [],
        violations: [],
      },
    }),
  );
  await page.goto("/#/decks");
  await page.getByText("Paste a list", { exact: true }).click();
  await page.locator("textarea").fill("1 Sol Ring");
  await page.getByRole("button", { name: "Check this deck" }).click();
  const totals = page.locator(".legend > li");
  await expect(totals).toHaveCount(5);
  // In each: the label left of its count, on one line, and none of it cut off.
  const odd = await totals.evaluateAll((els) =>
    els
      .filter((el) => {
        const label = el.querySelector(".lg-label")!;
        const [l, n] = [label, el.querySelector(".lg-n")!].map((e) => e.getBoundingClientRect());
        return n.left < l.right || n.top > l.bottom || label.scrollWidth > label.clientWidth;
      })
      .map((el) => el.textContent?.trim()),
  );
  expect(odd, "totals out of line or cut off").toEqual([]);
});
