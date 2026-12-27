import { expect, test, type Page } from "@playwright/test";
import { adminLogin, createGame } from "./lobby-api";
import { joinAsPlayer } from "./players";

// Reduced motion where the stylesheet's rule is not enough (DESIGN.md §4).

const APP_SETTING = { __version: 27, accessibility: { reduceMotion: true } };

test("a looping pulse rests, it does not flash, with the app's Reduce motion", async ({
  browser,
  request,
}) => {
  const token = await adminLogin(request);
  const game = await createGame(request, token, `Less motion ${Date.now()}`);
  const p = await joinAsPlayer(browser, game.id, game.invite_token!, "Ana", APP_SETTING);
  try {
    // Every socket closes as it opens: the status dot pulses for as long as
    // the client is reconnecting.
    await p.page.routeWebSocket(/\/ws/, (ws) => ws.close());
    await p.page.reload();
    const dot = p.page.locator(".status-reconnecting .dot");
    await expect(dot).toBeAttached();
    const seen = await dot.evaluate(async (el) => {
      const values = new Set<string>();
      for (let i = 0; i < 40 && el.isConnected; i++) {
        values.add(getComputedStyle(el).opacity);
        await new Promise(requestAnimationFrame);
      }
      return [...values];
    });
    expect(seen).toEqual(["1"]);
  } finally {
    await p.context.close();
  }
});

/** The scroll positions between the top and where the link lands. */
async function stopsOnTheWay(page: Page): Promise<number> {
  await page.goto("/#/guide");
  const link = page.getByRole("link", { name: "Get an account" });
  await expect(link).toBeVisible();
  return link.evaluate(async (el) => {
    const seen = new Set<number>();
    (el as HTMLElement).click();
    for (let i = 0; i < 60; i++) {
      seen.add(Math.round(scrollY));
      await new Promise(requestAnimationFrame);
    }
    return seen.size;
  });
}

test("the guide jumps to its section with less motion, from the app or the device", async ({
  browser,
}) => {
  const viewport = { width: 1024, height: 500 };
  const device = await browser.newContext({ viewport, reducedMotion: "reduce" });
  const app = await browser.newContext({ viewport });
  try {
    await app.addInitScript(
      (s) => localStorage.setItem("cmdctrl.settings.v1", s),
      JSON.stringify(APP_SETTING),
    );
    for (const c of [device, app]) {
      expect(await stopsOnTheWay(await c.newPage())).toBeLessThanOrEqual(2);
    }
  } finally {
    await device.close();
    await app.close();
  }
});
