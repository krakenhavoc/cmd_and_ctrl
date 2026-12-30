import { expect, test, type Page } from "@playwright/test";
import { makeCommanderDeck } from "./deck-fixture";
import {
  adminLogin,
  joinViaAPI,
  startGameAs,
  uploadDeckAs,
  type GameMeta,
} from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { openAdminClient, type AdminClient } from "./s19-helpers";

// #10281: on a phone your command zone is a chip ("CMD 1", ExileStrip's
// .strip-toggle) at the foot of your panel, beside your rail. At 360x780 it
// was drawn over your exile pile's label and count at the foot of the rail,
// at every table. Here your exile tile's label and count are clear of the
// chip, and the tile is inside your panel, at a free-for-all, a
// Two-Headed Giant and an Emperor table, at 360, 390 and 412 px wide; so is the widest
// chip the strip draws ("exile" with an "N ready" badge), whose badge at a
// team table's half-width panel is a ready-coloured dot.

type Box = { x: number; y: number; width: number; height: number };

const PHONES = [
  { width: 360, height: 780 },
  { width: 390, height: 844 },
  { width: 412, height: 915 },
];

function overlaps(a: Box, b: Box): boolean {
  return (
    a.x < b.x + b.width &&
    b.x < a.x + a.width &&
    a.y < b.y + b.height &&
    b.y < a.y + a.height
  );
}

async function rect(page: Page, selector: string): Promise<Box> {
  const box = await page.locator(selector).first().boundingBox();
  if (!box) throw new Error(`${selector} is not on the page`);
  return box;
}

async function checkPhones(
  page: Page,
  me: string,
  table: string,
): Promise<void> {
  const panelSel = `.panel.self:has([data-pile="exile"][data-pile-owner="${me}"])`;
  const tile = `${panelSel} [data-pile="exile"][data-pile-owner="${me}"]`;
  for (const vp of PHONES) {
    await page.setViewportSize(vp);
    await expect(page.locator(`${panelSel} .strip-toggle`)).toBeVisible();
    // The rail scrolls on a short panel: bring the pile up as a player would.
    await page.locator(tile).scrollIntoViewIfNeeded();
    await expect(page.locator(tile)).toBeVisible();
    // Two frames for container queries and the rail's layout to settle.
    await page.evaluate(
      () =>
        new Promise((r) =>
          requestAnimationFrame(() => requestAnimationFrame(r)),
        ),
    );
    const chip = await rect(page, `${panelSel} .strip-toggle`);
    const label = await rect(page, `${tile} .label`);
    const count = await rect(page, `${tile} .count`);
    const pile = await rect(page, tile);
    const panel = await rect(page, panelSel);
    await test.info().attach(`${table}-${vp.width}x${vp.height}.png`, {
      body: await page.screenshot(),
      contentType: "image/png",
    });
    const where = `${table} ${vp.width}x${vp.height}: chip ${JSON.stringify(chip)}, label ${JSON.stringify(label)}, count ${JSON.stringify(count)}, tile ${JSON.stringify(pile)}, panel ${JSON.stringify(panel)}`;
    console.log(where);
    expect(overlaps(chip, pile), `chip over the exile pile: ${where}`).toBe(
      false,
    );
    expect(overlaps(chip, label), `chip over the exile label: ${where}`).toBe(
      false,
    );
    expect(overlaps(chip, count), `chip over the exile count: ${where}`).toBe(
      false,
    );
    expect(chip.x, `chip out of the panel: ${where}`).toBeGreaterThanOrEqual(
      panel.x,
    );
    expect(
      pile.y + pile.height,
      `exile tile below the panel: ${where}`,
    ).toBeLessThanOrEqual(panel.y + panel.height + 0.5);

    // The widest chip the strip draws: the word "exile" (a castable
    // exiled card beside no commander) and an "N ready" badge. A stand-in:
    // the real count is cloned, so it wears the strip's own styles.
    const restore = await page.evaluate((sel) => {
      const chip = document.querySelector<HTMLElement>(sel)!;
      const word = chip.querySelector<HTMLElement>(".toggle-label")!;
      const was = word.textContent;
      word.textContent = "exile";
      const ready = chip
        .querySelector<HTMLElement>(".toggle-count")!
        .cloneNode() as HTMLElement;
      ready.classList.add("ready");
      ready.textContent = "12 ready";
      chip.appendChild(ready);
      return was;
    }, `${panelSel} .strip-toggle`);
    await page.evaluate(
      () =>
        new Promise((r) =>
          requestAnimationFrame(() => requestAnimationFrame(r)),
        ),
    );
    const wide = await rect(page, `${panelSel} .strip-toggle`);
    const pile2 = await rect(page, tile);
    await test.info().attach(`${table}-${vp.width}x${vp.height}-widest.png`, {
      body: await page.screenshot(),
      contentType: "image/png",
    });
    const where2 = `${table} ${vp.width}x${vp.height} widest chip ${JSON.stringify(wide)}, tile ${JSON.stringify(pile2)}, panel ${JSON.stringify(panel)}`;
    console.log(where2);
    expect(
      overlaps(wide, pile2),
      `widest chip over the exile pile: ${where2}`,
    ).toBe(false);
    expect(
      wide.x,
      `widest chip out of the panel: ${where2}`,
    ).toBeGreaterThanOrEqual(panel.x);
    if (panel.width < 240) {
      // A panel under 240px (a team table's half of the screen) is too
      // narrow for the "N ready" badge: it is a ready-coloured dot.
      const dot = page.locator(`${panelSel} .strip-toggle .toggle-count.ready`);
      await expect(dot).toBeVisible();
      const box = await rect(
        page,
        `${panelSel} .strip-toggle .toggle-count.ready`,
      );
      expect(box.width, `ready dot: ${where2}`).toBeGreaterThanOrEqual(6);
      expect(
        await dot.evaluate((el) => getComputedStyle(el).backgroundColor),
      ).toBe("rgb(47, 216, 238)");
    }
    await page.evaluate(
      ([sel, was]) => {
        const chip = document.querySelector<HTMLElement>(sel)!;
        chip.querySelector(".toggle-count.ready")?.remove();
        chip.querySelector<HTMLElement>(".toggle-label")!.textContent = was;
      },
      [`${panelSel} .strip-toggle`, restore ?? ""] as const,
    );
  }
}

const TABLES = {
  "free-for-all": { flag: null, others: ["Ann"] },
  "two-headed-giant": {
    flag: "two_headed_giant",
    others: ["Ann", "Ben", "Cara"],
  },
  emperor: { flag: "emperor", others: ["Ann", "Ben", "Cara", "Eve", "Fay"] },
} as const;

for (const [table, spec] of Object.entries(TABLES)) {
  test(`#10281 ${table}: your command chip clears your exile pile on a phone`, async ({
    browser,
    request,
  }) => {
    test.setTimeout(120_000);
    if (spec.flag) {
      const config = (await (await request.get("/config")).json()) as {
        features?: Record<string, boolean>;
      };
      test.skip(
        config.features?.[spec.flag] !== true,
        `this server does not offer ${table}`,
      );
    }
    const adminToken = await adminLogin(request);
    const res = await request.post("/games", {
      data: {
        name: `Phone chip 10281 ${table} ${Date.now()}`,
        ...(spec.flag ? { [spec.flag]: true } : {}),
      },
      headers: { Authorization: `Bearer ${adminToken}` },
    });
    expect(res.ok(), await res.text()).toBe(true);
    const meta = (await res.json()) as GameMeta;
    const invite = meta.invite_token!;
    const players: JoinedPlayer[] = [];
    try {
      const others: string[] = [];
      for (const name of spec.others) {
        others.push((await joinViaAPI(meta.id, invite, name)).player_id);
      }
      const me = await joinAsPlayer(
        browser,
        meta.id,
        invite,
        "Dan",
        undefined,
        {
          viewport: PHONES[0],
          hasTouch: true,
          isMobile: true,
        },
      );
      players.push(me);
      for (const id of [...others, me.playerID]) {
        await uploadDeckAs(
          request,
          adminToken,
          meta.id,
          id,
          makeCommanderDeck(),
        );
      }
      await startGameAs(request, adminToken, meta.id);
      // One admin socket per pair of seats: each acts only for its own.
      const ids = [...others, me.playerID];
      const admins: AdminClient[] = [];
      const by = new Map<string, AdminClient>();
      try {
        for (let i = 0; i < ids.length; i += 2) {
          const a = await openAdminClient(
            adminToken,
            meta.id,
            ids[i],
            ids[i + 1],
          );
          admins.push(a);
          by.set(ids[i], a).set(ids[i + 1], a);
        }
        // Every seat keeps, in the order the server asks (CR 103.5).
        for (let i = 0; i < 16; i++) {
          const v = await admins[0].waitFor(
            (s) =>
              s.mulligans_open !== true ||
              s.seats.some((p) => p.mulligan_turn === true),
            "a seat to decide on its opening hand",
          );
          if (v.mulligans_open !== true) break;
          const who = v.seats.find((p) => p.mulligan_turn === true)!;
          await by.get(who.id)!.sendActionAsPlayer(who.id, "keep_hand", {});
          await admins[0].waitFor(
            (s) =>
              s.mulligans_open !== true ||
              s.seats.find((p) => p.mulligan_turn === true)?.id !== who.id,
            "the next seat to decide",
          );
        }
      } finally {
        for (const a of admins) a.close();
      }
      await checkPhones(me.page, me.playerID, table);
    } finally {
      await closeAll(...players);
    }
  });
}
