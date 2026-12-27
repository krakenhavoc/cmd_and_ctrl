import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import path from "node:path";
import { L } from "../../client/src/lib/labels";
import { adminLogin, joinViaAPI, startGameAs, uploadDeckAs } from "./lobby-api";
import { makeCommanderDeck } from "./deck-fixture";
import { ADMIN_TOKEN, CLIENT_ORIGIN } from "./env";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { openAdminClient, type AdminClient } from "./s19-helpers";

// #8524, ADR 0252 §5: a Star table made in the create form, five seats
// filled and started. Each of two players, one on the row layout and one
// on the quadrant layout, sees all four opponents at 820 px and 1440 px:
// every avatar on screen, none under the dock or another avatar. The
// board marks each opponent as one of the viewer's two enemies (the
// players not beside them) or an ally.
//
// SHOT_DIR writes the screenshots.

const NAMES = ["Ana", "Ben", "Cal", "Dee", "Eve"];
const SIZES = [
  { width: 820, height: 1180 },
  { width: 1440, height: 900 },
];
const TIPS_OFF = { help: { tipsOff: true } };

type Box = { x: number; y: number; width: number; height: number };
const overlap = (a: Box, b: Box): number => {
  const w = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x);
  const h = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y);
  return w > 0 && h > 0 ? w * h : 0;
};

async function createStarTable(
  page: Page,
  name: string,
): Promise<{ id: string; invite_token: string }> {
  await page.context().addInitScript((seed: string) => {
    try {
      if (localStorage.getItem("cmdctrl.settings.v1") === null) {
        localStorage.setItem("cmdctrl.settings.v1", seed);
      }
    } catch {
      // storage unavailable: fall back to the defaults
    }
  }, JSON.stringify(TIPS_OFF));
  await page.goto("/#/admin");
  await page.getByPlaceholder("admin token").fill(ADMIN_TOKEN);
  await page.getByRole("button", { name: "log in" }).click();
  await expect(page).toHaveURL(/#\/lobby$/);
  await page.getByRole("button", { name: "new table" }).click();
  await page.getByPlaceholder("game name").fill(name);
  await page
    .getByRole("checkbox", { name: new RegExp(`^${L.starSetting}`) })
    .check();
  const created = page.waitForResponse(
    (r) => r.url().endsWith("/games") && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "create", exact: true }).click();
  const res = await created;
  expect(res.ok(), await res.text()).toBe(true);
  expect(res.request().postDataJSON()).toMatchObject({ star: true });
  const meta = (await res.json()) as {
    id: string;
    invite_token?: string;
    max_seats?: number;
  };
  expect(meta.max_seats).toBe(5);
  if (!meta.invite_token) throw new Error("invite token missing");
  return { id: meta.id, invite_token: meta.invite_token };
}

async function keepAll(
  view: AdminClient,
  act: (id: string, type: string) => Promise<unknown>,
): Promise<void> {
  for (let i = 0; i < 24; i++) {
    const v = await view.waitFor(
      (s) =>
        s.mulligans_open !== true ||
        s.seats.some((p) => p.mulligan_turn === true),
      "a seat to decide on its opening hand",
      10_000,
    );
    if (v.mulligans_open !== true) return;
    const who = v.seats.find((p) => p.mulligan_turn === true)!;
    await act(who.id, "keep_hand");
    await view.waitFor(
      (s) =>
        s.mulligans_open !== true ||
        s.seats.find((p) => p.mulligan_turn === true)?.id !== who.id,
      "the next seat to decide",
      10_000,
    );
  }
  throw new Error("the opening hands were not all kept");
}

test.describe("Star table (#8524)", () => {
  test.setTimeout(240_000);

  test("create a five-seat Star table, start it, and see each opponent as an enemy or an ally", async ({
    browser,
    request,
    playwright,
  }, testInfo) => {
    const config = await request.get("/config");
    const offered =
      ((await config.json()) as { features?: { star?: boolean } }).features
        ?.star === true;
    test.skip(!offered, "this server does not offer Star");

    const hostCtx = await browser.newContext();
    const host = await hostCtx.newPage();
    const players: JoinedPlayer[] = [];
    const admins: AdminClient[] = [];
    try {
      const game = await createStarTable(host, `Star 8524 ${Date.now()}`);
      // Seat 0 on the row layout, seat 1 on the quadrant layout; the
      // other three join over the API.
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, NAMES[0], {
          ...TIPS_OFF,
          display: { tableLayout: "row" },
        }),
      );
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, NAMES[1], {
          ...TIPS_OFF,
          display: { tableLayout: "quadrant" },
        }),
      );
      const ids = players.map((p) => p.playerID);
      for (const name of NAMES.slice(2)) {
        const ctx = await playwright.request.newContext({
          baseURL: CLIENT_ORIGIN,
        });
        ids.push(
          (await joinViaAPI(ctx, game.id, game.invite_token, name)).player_id,
        );
        await ctx.dispose();
      }
      const adminToken = await adminLogin(request);
      const deck = makeCommanderDeck();
      for (const id of ids) {
        await uploadDeckAs(request, adminToken, game.id, id, deck);
      }
      await startGameAs(request, adminToken, game.id);
      // Seats 0–3 in pairs, seat 4 on its own client.
      admins.push(await openAdminClient(adminToken, game.id, ids[0], ids[1]));
      admins.push(await openAdminClient(adminToken, game.id, ids[2], ids[3]));
      admins.push(await openAdminClient(adminToken, game.id, ids[4], ids[0]));
      const actorFor = (id: string) =>
        admins[Math.min(Math.floor(ids.indexOf(id) / 2), 2)];
      await keepAll(admins[0], (id, type) =>
        actorFor(id).sendActionAsPlayer(id, type, {}),
      );
      // The view field the walk reads that SnapshotPlayer does not declare.
      type Starred = { id: string; seat: number; star_enemies?: string[] };
      const starred = (s: { seats: unknown[] }) => s.seats as Starred[];
      const v = await admins[0].waitFor(
        (s) =>
          s.seats.length === 5 &&
          starred(s).every((p) => p.star_enemies?.length === 2),
        "five seats, each with two enemies",
        15_000,
      );
      const bySeat = [...starred(v)].sort((a, b) => a.seat - b.seat);
      for (const [s, p] of bySeat.entries()) {
        expect(p.star_enemies).toEqual([
          bySeat[(s + 2) % 5].id,
          bySeat[(s + 3) % 5].id,
        ]);
      }

      for (const [i, p] of players.entries()) {
        const page = p.page;
        await expect(page.locator(".board > .slot")).toHaveCount(5, {
          timeout: 15_000,
        });
        for (const size of SIZES) {
          await page.setViewportSize(size);
          await page.waitForTimeout(800);
          const tag = `star-${i === 0 ? "row" : "quadrant"}-${size.width}x${size.height}`;
          const shot = await page.screenshot();
          await testInfo.attach(tag, { body: shot, contentType: "image/png" });
          if (process.env.SHOT_DIR) {
            writeFileSync(path.join(process.env.SHOT_DIR, `${tag}.png`), shot);
          }
          const boxes = await page.evaluate(() => {
            const r = (e: Element) => {
              const b = e.getBoundingClientRect();
              return { x: b.x, y: b.y, width: b.width, height: b.height };
            };
            const dock = document.querySelector(".action-dock");
            const avatars = [
              ...document.querySelectorAll(
                ".board > .slot .avatar-wrap[data-seat-id]",
              ),
            ].map((e) => ({ id: e.getAttribute("data-seat-id")!, box: r(e) }));
            return { dock: dock ? r(dock) : null, avatars };
          });
          const seen = new Set(boxes.avatars.map((a) => a.id));
          expect(seen.size, `${tag}: avatars drawn`).toBe(5);
          for (const a of boxes.avatars) {
            expect(
              a.box.width,
              `${tag}: avatar ${a.id} has a size`,
            ).toBeGreaterThan(0);
            expect(a.box.x).toBeGreaterThanOrEqual(0);
            expect(a.box.y).toBeGreaterThanOrEqual(0);
            expect(a.box.x + a.box.width).toBeLessThanOrEqual(size.width);
            expect(a.box.y + a.box.height).toBeLessThanOrEqual(size.height);
            if (boxes.dock) {
              expect(
                overlap(boxes.dock, a.box),
                `${tag}: dock over ${a.id}`,
              ).toBe(0);
            }
            for (const b of boxes.avatars) {
              if (b.id === a.id) continue;
              expect(
                overlap(a.box, b.box),
                `${tag}: ${a.id} over ${b.id}`,
              ).toBe(0);
            }
          }
        }
      }

      // The Star tag of the seat `id` on `page`, whichever way its
      // identity is drawn (a full panel or a summary).
      const markOf = (page: Page, id: string) =>
        page
          .locator(".board > .slot .identity")
          .filter({ has: page.locator(`.avatar-wrap[data-seat-id="${id}"]`) })
          .locator(".tag.star")
          .first();
      const seatID = (s: number) => bySeat[s].id;
      // Ana (seat 0): enemies on seats 2 and 3, allies on 1 and 4.
      const ana = players[0].page;
      await expect(markOf(ana, seatID(2))).toHaveText(L.starEnemy);
      await expect(markOf(ana, seatID(3))).toHaveText(L.starEnemy);
      await expect(markOf(ana, seatID(1))).toHaveText(L.starAlly);
      await expect(markOf(ana, seatID(4))).toHaveText(L.starAlly);
      // Ben (seat 1): enemies on seats 3 and 4, and Ana is an ally.
      const ben = players[1].page;
      await expect(markOf(ben, seatID(3))).toHaveText(L.starEnemy);
      await expect(markOf(ben, seatID(4))).toHaveText(L.starEnemy);
      await expect(markOf(ben, seatID(0))).toHaveText(L.starAlly);
    } finally {
      for (const a of admins) a.close();
      await closeAll(...players);
      await hostCtx.close();
    }
  });
});
