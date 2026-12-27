import { expect, test, type Page } from "@playwright/test";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";

// #8854: with partners, an opponent's second commander sat partly under
// their avatar, and its commander tax was hidden completely. The badge is
// in each card's bottom left corner, so that corner stays clear.

const SIZES = [
  { width: 1920, height: 1080 },
  { width: 1440, height: 900 },
  { width: 1366, height: 768 },
  { width: 1280, height: 720 },
  { width: 1024, height: 768 },
  { width: 820, height: 1180 },
];
const DECK =
  [
    "Commander:",
    "1 Thrasios, Triton Hero",
    "1 Tymna the Weaver",
    "",
    "Mainboard:",
    "50 Forest",
    "48 Island",
  ].join("\n") + "\n";

/**
 * How many of a "+2" badge's sample points, in the corner it is drawn in,
 * are covered by something else, for each card of the seat's command zone.
 */
function coveredCorners(page: Page, name: string): Promise<number[]> {
  return page
    .getByRole("group", { name: new RegExp(`^${name}.* command zone`) })
    .locator(".slot")
    .evaluateAll((slots) =>
      slots.map((slot) => {
        const r = slot.getBoundingClientRect();
        let covered = 0;
        for (const x of [5, 14, 24])
          for (const y of [5, 11, 17]) {
            const hit = document.elementFromPoint(r.left + x, r.bottom - y);
            if (!hit || !slot.contains(hit)) covered++;
          }
        return covered;
      }),
    );
}

test("an opponent's two commanders both show the corner their tax is in", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const players: JoinedPlayer[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(
      request,
      adminToken,
      `Partners 8854 ${Date.now()}`,
    );
    for (const name of ["Alice", "Bob", "Cara", "Dan"]) {
      const p = await joinAsPlayer(browser, game.id, game.invite_token!, name);
      players.push(p);
      await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    }
    await startGameAs(request, adminToken, game.id);

    // The opening-hand dialog covers the table until every hand is kept.
    await Promise.all(
      players.map(async (p) => {
        await p.page.getByRole("button", { name: "Keep hand" }).click();
        await expect(
          p.page.getByRole("dialog", { name: /keep or mulligan/i }),
        ).toHaveCount(0);
      }),
    );

    // Bob is the first opponent in the row: the notices never lie over him.
    const page = players[0].page;
    for (const size of SIZES) {
      await page.setViewportSize(size);
      await expect
        .poll(() => coveredCorners(page, "Bob"), {
          message: `${size.width}x${size.height}`,
        })
        .toEqual([0, 0]);
    }
  } finally {
    await closeAll(...players);
  }
});
