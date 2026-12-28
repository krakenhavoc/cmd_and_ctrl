import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import path from "node:path";
import { L } from "../../client/src/lib/labels";
import { adminLogin, joinViaAPI, startGameAs, uploadDeckAs } from "./lobby-api";
import { makeCommanderDeck } from "./deck-fixture";
import { ADMIN_TOKEN } from "./env";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { openAdminClient, type AdminClient } from "./s19-helpers";

// #9491, ADR 0250 §12: a larger Emperor table, offered on a Casual table
// only (the owner's decision of 2026-12-27). The create form draws the
// team size and team count only while Casual is ticked. Two teams of four
// are made there, eight seats filled and started. Each of two players,
// one on the row layout and one on the quadrant layout, sees all seven
// opponents at phone, tablet and desktop widths: every avatar on screen,
// none under the dock or another avatar, each opponent with its team and
// range mark.
//
// SHOT_DIR writes the screenshots.

const NAMES = ["Ana", "Ben", "Cal", "Dee", "Eve", "Fay", "Gus", "Hal"];
const SIZES = [
  { width: 390, height: 844 },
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

async function createLargeEmperorTable(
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
  const teamSize = page.getByRole("combobox", {
    name: new RegExp(`^${L.emperorTeamSize}`),
  });
  const teams = page.getByRole("combobox", {
    name: new RegExp(`^${L.emperorTeams}`),
  });
  // A standard Emperor table is two teams of three: no layout control.
  await expect(teamSize).toHaveCount(0);
  await page
    .getByRole("checkbox", { name: new RegExp(`^${L.casualSetting}`) })
    .check();
  await expect(teamSize).toBeVisible();
  await expect(teams).toBeVisible();
  await teamSize.selectOption("4");
  // Three teams of four would be twelve seats, more than the ten built.
  await expect(teams.locator('option[value="3"]')).toHaveJSProperty(
    "disabled",
    true,
  );
  await expect(teams).toHaveValue("2");
  const created = page.waitForResponse(
    (r) => r.url().endsWith("/games") && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "create", exact: true }).click();
  const res = await created;
  expect(res.ok(), await res.text()).toBe(true);
  expect(res.request().postDataJSON()).toMatchObject({
    emperor: true,
    casual: true,
    emperor_team_size: 4,
  });
  const meta = (await res.json()) as {
    id: string;
    invite_token?: string;
    max_seats?: number;
  };
  expect(meta.max_seats).toBe(8);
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

test.describe("Larger Emperor table on Casual (#9491)", () => {
  test.setTimeout(240_000);

  test("create two teams of four on a Casual table, start it, and see all seven opponents", async ({
    browser,
    request,
  }, testInfo) => {
    const config = await request.get("/config");
    const features = (
      (await config.json()) as {
        features?: { emperor?: boolean; emperor_layout?: boolean };
      }
    ).features;
    test.skip(
      features?.emperor !== true || features?.emperor_layout !== true,
      "this server does not offer larger Emperor tables",
    );

    const hostCtx = await browser.newContext();
    const host = await hostCtx.newPage();
    const players: JoinedPlayer[] = [];
    const admins: AdminClient[] = [];
    try {
      const game = await createLargeEmperorTable(
        host,
        `Emperor 9491 ${Date.now()}`,
      );
      // Seat 0 (a general) on the row layout, seat 1 (an emperor) on the
      // quadrant layout; the other six join over the API.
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
        ids.push(
          (await joinViaAPI(game.id, game.invite_token, name)).player_id,
        );
      }
      const adminToken = await adminLogin(request);
      const deck = makeCommanderDeck();
      for (const id of ids) {
        await uploadDeckAs(request, adminToken, game.id, id, deck);
      }
      await startGameAs(request, adminToken, game.id);
      for (let i = 0; i < 8; i += 2) {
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
          s.seats.length === 8 && teamed(s).every((p) => p.team !== undefined),
        "eight seats in two teams",
        15_000,
      );
      const bySeat = [...teamed(v)].sort((a, b) => a.seat - b.seat);
      expect(bySeat.map((p) => p.team)).toEqual([1, 1, 1, 1, 2, 2, 2, 2]);
      // CR 809.2 at an even team: the emperor sits just left of the
      // middle, the second seat of each run of four (ADR 0250 §12).
      expect(bySeat.map((p) => p.emperor === true)).toEqual([
        false,
        true,
        false,
        false,
        false,
        true,
        false,
        false,
      ]);

      for (const [i, p] of players.entries()) {
        const page = p.page;
        await expect(page.locator(".board > .slot")).toHaveCount(8, {
          timeout: 15_000,
        });
        for (const size of SIZES) {
          await page.setViewportSize(size);
          await page.waitForTimeout(800);
          const tag = `emperor-9491-${i === 0 ? "row" : "quadrant"}-${size.width}x${size.height}`;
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
          expect(seen.size, `${tag}: avatars drawn`).toBe(8);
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

      // Every opponent wears its team, and each one on the other team a
      // range mark. Ana (seat 0, a general beside the other team) has
      // range 1 (CR 809.6a): Hal, across the teams' seam, is the one she
      // may attack, and the rest of his team is out of her range.
      const identityOf = (page: Page, id: string) =>
        page
          .locator(".board > .slot .identity")
          .filter({ has: page.locator(`.avatar-wrap[data-seat-id="${id}"]`) })
          .first();
      const ana = players[0].page;
      for (const id of ids.slice(1)) {
        await expect(identityOf(ana, id).locator(".tag.team")).toHaveCount(1);
      }
      const markOf = (page: Page, id: string) =>
        identityOf(page, id).locator(".tag.range").first();
      await expect(markOf(ana, ids[7])).toHaveText(L.rangeAttackable);
      for (const id of ids.slice(4, 7)) {
        await expect(markOf(ana, id)).toHaveText(L.rangeOut);
      }
      // Teammates carry no range mark.
      await expect(markOf(ana, ids[1])).toHaveCount(0);
    } finally {
      for (const a of admins) a.close();
      await closeAll(...players);
      await hostCtx.close();
    }
  });
});
