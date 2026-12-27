import { expect, test } from "@playwright/test";
import { adminLogin, createGame, joinViaAPI } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";

// A narrow desktop window, or a desktop at 200% zoom: 720px wide, the
// lobby's four seats side by side.

test.use({ viewport: { width: 720, height: 700 } });

test("a seat's name reads beside its tags, and Settings never scrolls sideways", async ({
  browser,
  request,
}) => {
  let host: JoinedPlayer | null = null;
  try {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Narrow ${Date.now()}`);
    host = await joinAsPlayer(browser, game.id, game.invite_token!, "Christopher", undefined, {
      viewport: { width: 720, height: 700 },
    });
    await joinViaAPI(game.id, game.invite_token!, "Bo");
    await host.page.goto("/#/lobby");
    const names = host.page.locator(".seat.tile .who .name");
    // Yours carries two tags, HOST and YOU.
    await expect(names.filter({ hasText: "Christopher" }).first()).toBeVisible();
    await expect(names.filter({ hasText: "Bo" }).first()).toBeVisible();
    const cut = await names.evaluateAll((els) =>
      els.filter((el) => el.scrollWidth > el.clientWidth).map((el) => el.textContent),
    );
    expect(cut).toEqual([]);

    await host.page.getByRole("button", { name: /^account menu:/ }).click();
    await host.page.getByRole("button", { name: "Settings", exact: true }).click();
    const panel = host.page.locator(".settings-panel");
    for (const tab of await panel.locator("nav button").all()) {
      await tab.click();
      const over = await panel
        .locator(".body > section")
        .evaluate((el) => el.scrollWidth - el.clientWidth);
      expect.soft(over, `${await tab.textContent()} scrolls sideways`).toBe(0);
    }
  } finally {
    await closeAll(host);
  }
});
