import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { setupS19Game } from "./s19-helpers";

// #8963: a spectator of a finished table follows the players to the
// rematch, whose table is private and has no link.
test("a spectator watches the rematch", async ({ browser, request }) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  const watching = await browser.newContext();
  try {
    const page = await watching.newPage();
    const t = encodeURIComponent(s.game.spectator_invite!);
    await page.goto(`/#/games/${s.game.id}/join?t=${t}&spectator=1`);
    await page.getByPlaceholder("your name (chat label)").fill("Watcher");
    await page.getByRole("button", { name: "watch" }).click();
    await expect(page.getByText("spectating")).toBeVisible();

    await s.admin.sendActionAsPlayer(s.opponent.playerID, "concede", {});
    await expect(page.getByRole("button", { name: "Back to lobby" })).toBeVisible();
    const watch = page.getByRole("button", { name: L.watchRematch });
    await expect(watch).toHaveCount(0);

    // Caster joined first, so they host.
    await s.caster.page.getByTestId("fanfare-rematch").click();
    await watch.click();
    await expect(page).not.toHaveURL(new RegExp(s.game.id));
    await expect(page.getByText("Not started")).toBeVisible();
    await expect(page.getByText("spectating")).toBeVisible();
    await expect(page.getByText("connected", { exact: true })).toBeVisible();
  } finally {
    await watching.close();
    await s.shutdown();
  }
});
