import {
  expect,
  test,
  type APIRequestContext,
  type Browser,
  type Page,
} from "@playwright/test";
import {
  adminMoveByName,
  giveUntappedLands,
  keepAllHands,
  openAdminClient,
  resolveStack,
  setupS19Game,
} from "./s19-helpers";
import { adminLogin, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";

// A dropped connection between two games of a match (#9130, #9136, #9374), the
// opening hand's extra lines on a laptop screen (#9133), and what someone
// watching is told and shown (#9134, #9135).
//
// Prereqs match full-game.spec.ts: server + Scryfall bulk dump.

const DECK = "Deck\n56 Plains\n4 Island\n\nSideboard\n12 Swamp\n3 Forest\n";

interface Drops {
  __gameSockets: WebSocket[];
  __gameDown: boolean;
}

/** Lets a test close this page's game socket and keep it closed. */
function gameSocketHook(): void {
  const w = window as unknown as Drops & { WebSocket: typeof WebSocket };
  const Native = window.WebSocket;
  w.__gameSockets = [];
  w.__gameDown = false;
  w.WebSocket = class extends Native {
    constructor(url: string | URL, protocols?: string | string[]) {
      const game = String(url).includes("game=");
      super(game && w.__gameDown ? "ws://127.0.0.1:1/ws" : url, protocols);
      if (game) w.__gameSockets.push(this);
    }
  };
}

async function drop(page: Page): Promise<void> {
  await page.evaluate(() => {
    const w = window as unknown as Drops;
    w.__gameDown = true;
    w.__gameSockets.forEach((s) => s.close());
  });
}

async function reconnect(page: Page): Promise<void> {
  await page.evaluate(() => {
    (window as unknown as Drops).__gameDown = false;
  });
  // The next automatic try may get there before the click does.
  await page
    .getByRole("button", { name: /Try now/ })
    .click({ timeout: 2_000 })
    .catch(() => {});
}

async function startMatch(browser: Browser, request: APIRequestContext) {
  const token = await adminLogin(request);
  const res = await request.post("/games", {
    data: { name: `Match ${Date.now()}`, format: "standard", best_of: 3 },
    headers: { Authorization: `Bearer ${token}` },
  });
  expect(res.ok(), await res.text()).toBeTruthy();
  const game = (await res.json()) as { id: string; invite_token: string };
  const ann = await joinAsPlayer(browser, game.id, game.invite_token, "Ann");
  const bea = await joinAsPlayer(browser, game.id, game.invite_token, "Bea");
  for (const p of [ann, bea]) {
    await uploadDeckAs(request, token, game.id, p.playerID, DECK);
    await p.context.addInitScript(gameSocketHook);
  }
  await startGameAs(request, token, game.id);
  await ann.page.reload();
  await bea.page.reload();
  return { token, game, ann, bea };
}

async function box(page: Page, selector: string) {
  const b = await page.locator(selector).first().boundingBox();
  expect(b, `${selector} is not on the page`).not.toBeNull();
  return { top: b!.y, bottom: b!.y + b!.height };
}

async function watch(browser: Browser, id: string, invite: string) {
  const context = await browser.newContext();
  const page = await context.newPage();
  await page.goto(
    `/#/games/${id}/join?t=${encodeURIComponent(invite)}&spectator=1`,
  );
  await page.getByPlaceholder("your name (chat label)").fill("Watcher");
  await page.getByRole("button", { name: "watch" }).click();
  await page.waitForURL(new RegExp(`#/games/${id}$`));
  return { context, page };
}

test("a sideboard swap made while disconnected is saved on the way back", async ({
  browser,
  request,
}) => {
  test.slow();
  const { token, game, ann, bea } = await startMatch(browser, request);
  const admin = await openAdminClient(
    token,
    game.id,
    ann.playerID,
    bea.playerID,
  );
  try {
    await keepAllHands(admin);
    await admin.sendActionAsPlayer(bea.playerID, "concede", {});

    const sheet = ann.page.getByRole("dialog", { name: "Sideboarding" });
    const press = (name: string) => sheet.getByRole("button", { name }).click();
    const state = sheet.getByRole("status");
    await expect(state).toContainText("registered deck");

    await drop(ann.page);
    await expect(ann.page.getByText(/Connection lost/).first()).toBeVisible();
    await press("move one Island to your sideboard");
    await press("move one Swamp to your deck");
    await expect(state).toContainText("Not connected");
    // What the message must never say (#9136).
    await expect(ann.page.getByText("set_match_deck")).toHaveCount(0);

    await reconnect(ann.page);
    await expect(state).toContainText("saved for the next game");
    await expect(
      sheet.getByRole("button", { name: "Ready for the next game" }),
    ).toBeEnabled();
  } finally {
    admin.close();
    await closeAll(ann, bea);
  }
});

test("a choice to draw first made while disconnected reaches the table", async ({
  browser,
  request,
}) => {
  test.slow();
  const { token, game, ann, bea } = await startMatch(browser, request);
  const admin = await openAdminClient(
    token,
    game.id,
    ann.playerID,
    bea.playerID,
  );
  try {
    await keepAllHands(admin);
    await admin.sendActionAsPlayer(ann.playerID, "concede", {});

    const sheet = ann.page.getByRole("dialog", { name: "Sideboarding" });
    const draw = sheet.getByRole("radio", { name: "Draw first" });
    const ready = sheet.getByRole("button", {
      name: "Ready for the next game",
    });
    await expect(ready).toBeEnabled();

    await drop(ann.page);
    await expect(ann.page.getByText(/Connection lost/).first()).toBeVisible();
    await draw.click();
    await expect(draw).toBeChecked();
    await expect(sheet.getByText("Your choice is sent")).toBeVisible();
    await expect(ready).toBeDisabled();

    await reconnect(ann.page);
    await expect(ready).toBeEnabled();
    await expect(draw).toBeChecked();
    await ready.click();
    await bea.page
      .getByRole("dialog", { name: "Sideboarding" })
      .getByRole("button", { name: "Ready for the next game" })
      .click();
    await bea.page.getByRole("button", { name: "open game log" }).click();
    await expect(bea.page.locator('[aria-label="game log"]')).toContainText(
      "Game 2. Ann chose to draw, so Bea plays first",
    );
  } finally {
    admin.close();
    await closeAll(ann, bea);
  }
});

test("the opening hand's lines do not cover each other at 1280x720", async ({
  browser,
  request,
}) => {
  test.slow();
  const { ann, bea } = await startMatch(browser, request);
  try {
    for (const p of [ann, bea]) {
      await p.page.setViewportSize({ width: 1280, height: 720 });
    }
    const mulligan = (p: JoinedPlayer) =>
      p.page.getByRole("button", { name: "Mulligan", exact: true });
    await expect(mulligan(ann)).toBeVisible();
    await expect(mulligan(bea)).toBeVisible();
    const first = (await mulligan(ann).isEnabled()) ? ann : bea;
    await mulligan(first).click();

    // One card to put back, and the other player to wait for: every line
    // the screen can have but a known library top.
    await expect(first.page.locator(".keep-cost")).toBeVisible();
    await expect(first.page.locator(".mulligan-waiting")).toBeVisible();
    await expect
      .poll(async () => {
        const title = await box(first.page, ".dock-sheet.stage .sheet-title");
        const waiting = await box(first.page, ".mulligan-waiting");
        return waiting.top - title.bottom;
      })
      .toBeGreaterThanOrEqual(0);
    const cost = await box(first.page, ".mulligan-cost");
    const phase = await box(first.page, ".action-dock .phase-display");
    expect(cost.bottom).toBeLessThanOrEqual(phase.top + 1);
  } finally {
    await closeAll(ann, bea);
  }
});

test("someone watching reads who the table waits for, and sees every land", async ({
  browser,
  request,
}) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  const w = await watch(browser, s.game.id, s.game.spectator_invite!);
  try {
    await w.page.setViewportSize({ width: 1280, height: 720 });
    await giveUntappedLands(s.admin, s.caster.playerID, 4);
    await adminMoveByName(
      s.admin,
      s.caster.playerID,
      "Temple of Mystery",
      "library",
      "battlefield",
    );
    await resolveStack(s, 20, (v) => !!(v.pending_choices ?? []).length);
    await expect(w.page.locator(".table-wait")).toHaveText(
      "waiting for Caster to answer Temple of Mystery",
    );

    // Every land ends above the name of the seat it belongs to.
    await expect
      .poll(() =>
        w.page.evaluate(() =>
          [...document.querySelectorAll(".seat-panel")].map((p) => {
            const name = p.querySelector(".identity")!.getBoundingClientRect();
            const cards = [...p.querySelectorAll(".grid-middle .card")];
            return Math.max(
              0,
              ...cards.map((c) => c.getBoundingClientRect().bottom - name.top),
            );
          }),
        ),
      )
      .toEqual([0, 0]);
    await expect(w.page.locator(".grid-middle .card").first()).toBeVisible();
  } finally {
    await w.context.close();
    await s.shutdown();
  }
});
