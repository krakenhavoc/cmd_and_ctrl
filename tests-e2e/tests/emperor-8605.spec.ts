import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import path from "node:path";
import { L } from "../../client/src/lib/labels";
import { adminLogin, joinViaAPI, startGameAs, uploadDeckAs } from "./lobby-api";
import { makeCommanderDeck } from "./deck-fixture";
import { ADMIN_TOKEN, CLIENT_ORIGIN } from "./env";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { openAdminClient, type AdminClient } from "./s19-helpers";

// #8605, ADR 0250 §7: an Emperor table made in the create form, six seats
// filled and started. Each of two players, one on the row layout and one
// on the quadrant layout, sees all five opponents at 820 px and 1440 px:
// every avatar on screen, none under the dock or another avatar. The
// board marks each opponent against the viewer's range of influence (CR
// 801.2) and the neighbours they may attack (CR 809.3c).
//
// SHOT_DIR writes the screenshots.

const NAMES = ["Ana", "Ben", "Cal", "Dee", "Eve", "Fay"];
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

async function createEmperorTable(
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
    .getByRole("checkbox", { name: new RegExp(`^${L.emperorSetting}`) })
    .check();
  const created = page.waitForResponse(
    (r) => r.url().endsWith("/games") && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "create", exact: true }).click();
  const res = await created;
  expect(res.ok(), await res.text()).toBe(true);
  expect(res.request().postDataJSON()).toMatchObject({ emperor: true });
  const meta = (await res.json()) as {
    id: string;
    invite_token?: string;
    max_seats?: number;
  };
  expect(meta.max_seats).toBe(6);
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

test.describe("Emperor table (#8605)", () => {
  test.setTimeout(240_000);

  test("create a six-seat Emperor table, start it, and see all five opponents", async ({
    browser,
    request,
    playwright,
  }, testInfo) => {
    const config = await request.get("/config");
    const offered =
      ((await config.json()) as { features?: { emperor?: boolean } }).features
        ?.emperor === true;
    test.skip(!offered, "this server does not offer Emperor");

    const hostCtx = await browser.newContext();
    const host = await hostCtx.newPage();
    const players: JoinedPlayer[] = [];
    const admins: AdminClient[] = [];
    try {
      const game = await createEmperorTable(host, `Emperor 8605 ${Date.now()}`);
      // Seat 0 (a general) on the row layout, seat 1 (an emperor) on the
      // quadrant layout; the other four join over the API.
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
      for (let i = 0; i < 6; i += 2) {
        admins.push(
          await openAdminClient(adminToken, game.id, ids[i], ids[i + 1]),
        );
      }
      const actorFor = (id: string) => admins[Math.floor(ids.indexOf(id) / 2)];
      await keepAll(admins[0], (id, type) =>
        actorFor(id).sendActionAsPlayer(id, type, {}),
      );
      // The view fields the walk reads that SnapshotPlayer does not declare.
      type Teamed = { seat: number; team?: number; emperor?: boolean };
      const teamed = (s: { seats: unknown[] }) => s.seats as Teamed[];
      const v = await admins[0].waitFor(
        (s) =>
          s.seats.length === 6 && teamed(s).every((p) => p.team !== undefined),
        "six seats in two teams",
        15_000,
      );
      const bySeat = [...teamed(v)].sort((a, b) => a.seat - b.seat);
      expect(bySeat.map((p) => p.team)).toEqual([1, 1, 1, 2, 2, 2]);
      expect(bySeat.map((p) => p.emperor === true)).toEqual([
        false,
        true,
        false,
        false,
        true,
        false,
      ]);

      for (const [i, p] of players.entries()) {
        const page = p.page;
        await expect(page.locator(".board > .slot")).toHaveCount(6, {
          timeout: 15_000,
        });
        for (const size of SIZES) {
          await page.setViewportSize(size);
          await page.waitForTimeout(800);
          const tag = `emperor-${i === 0 ? "row" : "quadrant"}-${size.width}x${size.height}`;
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
          expect(seen.size, `${tag}: avatars drawn`).toBe(6);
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

      // Range of influence, as Ana (seat 0, a general) sees it: Fay
      // (seat 5, across the teams' seam) is the one she may attack, and
      // Dee and Eve are out of her range of 1 (CR 801.2, 809.3c).
      // The range tag of the seat `id` on `page`, whichever way its
      // identity is drawn (a full panel or a summary).
      const markOf = (page: Page, id: string) =>
        page
          .locator(".board > .slot .identity")
          .filter({ has: page.locator(`.avatar-wrap[data-seat-id="${id}"]`) })
          .locator(".tag.range")
          .first();
      const ana = players[0].page;
      await expect(markOf(ana, ids[5])).toHaveText(L.rangeAttackable);
      await expect(markOf(ana, ids[3])).toHaveText(L.rangeOut);
      await expect(markOf(ana, ids[4])).toHaveText(L.rangeOut);
      // Teammates carry no range mark.
      await expect(markOf(ana, ids[1])).toHaveCount(0);
      // Ben (seat 1, an emperor) reaches two seats each way, so Dee and
      // Fay are in range and Eve, the other emperor, is not; an emperor
      // between two generals may attack nobody (CR 809.3c).
      const ben = players[1].page;
      await expect(markOf(ben, ids[3])).toHaveText(L.rangeIn);
      await expect(markOf(ben, ids[5])).toHaveText(L.rangeIn);
      await expect(markOf(ben, ids[4])).toHaveText(L.rangeOut);
    } finally {
      for (const a of admins) a.close();
      await closeAll(...players);
      await hostCtx.close();
    }
  });
});
