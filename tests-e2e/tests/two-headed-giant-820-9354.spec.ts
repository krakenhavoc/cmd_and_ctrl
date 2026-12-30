import { expect, test, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { makeCommanderDeck } from "./deck-fixture";
import { adminLogin, joinViaAPI, startGameAs, uploadDeckAs, type GameMeta } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { openAdminClient } from "./s19-helpers";

// #9354: a Two-Headed Giant table on a tablet held upright (820px), the
// narrowest we support. The team life readout, with the voice link and the
// bug button beside it, pushed the bar's last buttons off the right edge.

// The voice room and the bug form need a Discord bot and a GitHub token, so
// the server's frames get the voice view of a player who is not in the
// Discord yet: the widest the link is.
async function withVoiceAndBugForm(page: Page): Promise<void> {
  await page.route(/\/bugreport\/config/, (r) => r.fulfill({ json: { enabled: true } }));
  await page.routeWebSocket(/\/ws/, (ws) => {
    const server = ws.connectToServer();
    ws.onMessage((m) => server.send(m));
    server.onMessage((m) => {
      const frame = typeof m === "string" ? JSON.parse(m) : null;
      if (frame?.kind !== "snapshot" || !frame.payload?.game) return ws.send(m);
      frame.payload.game.voice = { enabled: true, status: "ready", you: "not_in_server" };
      ws.send(JSON.stringify(frame));
    });
  });
}

// The bar's buttons and links that the pointer cannot reach.
const unreachable = (page: Page): Promise<string[]> =>
  page.locator("header.bar").evaluate((bar) =>
    [...bar.querySelectorAll<HTMLElement>("button, a")]
      .filter((b) => {
        const r = b.getBoundingClientRect();
        const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
        return r.left < 0 || r.right > innerWidth || !hit || !b.contains(hit);
      })
      .map((b) => b.getAttribute("aria-label") ?? b.innerText),
  );

test("820px: every top bar button and every card in a teammate's hand is in reach", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const config = (await (await request.get("/config")).json()) as {
    features?: { two_headed_giant?: boolean };
  };
  test.skip(!config.features?.two_headed_giant, "this server does not offer Two-Headed Giant");

  const token = await adminLogin(request);
  const made = await request.post("/games", {
    data: { name: `Tablet 9354 ${Date.now()}`, two_headed_giant: true },
    headers: { Authorization: `Bearer ${token}` },
  });
  expect(made.ok(), await made.text()).toBe(true);
  const game = (await made.json()) as GameMeta;

  let alice: JoinedPlayer | null = null;
  const admins: Awaited<ReturnType<typeof openAdminClient>>[] = [];
  try {
    // Tips off: a first-use tip opens over the expanded board's corner,
    // after the page has settled, and covers the teammate's hand (#9962).
    alice = await joinAsPlayer(
      browser,
      game.id,
      game.invite_token!,
      "Alice",
      { help: { tipsOff: true } },
      { viewport: { width: 820, height: 1180 } },
    );
    const ids = [alice.playerID];
    for (const n of ["Bob", "Carol", "Dave"])
      ids.push((await joinViaAPI(game.id, game.invite_token!, n)).player_id);
    for (const id of ids) await uploadDeckAs(request, token, game.id, id, makeCommanderDeck());
    await startGameAs(request, token, game.id);
    for (const id of ids) admins.push(await openAdminClient(token, game.id, id, id));
    for (let i = 0; i < ids.length; i++) {
      const v = await admins[0].waitFor(
        (s) => s.mulligans_open !== true || s.seats.some((p) => p.mulligan_turn === true),
        "a seat to decide",
      );
      const who = v.seats.find((p) => p.mulligan_turn === true);
      if (!who) break;
      await admins[ids.indexOf(who.id)].sendActionAsPlayer(who.id, "keep_hand", {});
      await admins[0].waitFor(
        (s) => s.seats.find((p) => p.mulligan_turn === true)?.id !== who.id,
        "the next seat",
      );
    }

    const { page } = alice;
    await withVoiceAndBugForm(page);
    await page.reload();
    await expect(page.getByRole("group", { name: L.teamLife, exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: /^Voice:/ })).toBeAttached();
    await expect(page.locator("header.bar").getByLabel(L.reportABug)).toBeAttached();
    expect.soft(await unreachable(page), "bar buttons out of reach").toEqual([]);

    await page.getByRole("button", { name: "Expand Bob's board" }).click();
    const hand = page.locator(".panel.expanded").getByLabel(L.teammateHand, { exact: true });
    await expect(hand.locator(".card")).toHaveCount(7);
    await expect
      .poll(() =>
        hand.locator(".card").evaluateAll(
          (cards) =>
            cards.filter((c) => {
              const r = c.getBoundingClientRect();
              for (let y = r.top + 4; y < r.bottom; y += 8)
                for (let x = r.left + 3; x < r.right; x += 4) {
                  const hit = document.elementFromPoint(x, y);
                  if (hit && c.contains(hit)) return true;
                }
              return false;
            }).length,
        ),
      )
      .toBe(7);
  } finally {
    admins.forEach((a) => a.close());
    await closeAll(alice);
  }
});
