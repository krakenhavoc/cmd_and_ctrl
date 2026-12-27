import { expect, test, type Locator, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { COMMANDER_NAME } from "./deck-fixture";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { adminMoveByName, openAdminClient, type AdminClient } from "./s19-helpers";

// The table on a desktop zoomed to 200%: half the window in CSS pixels, at
// twice the pixel ratio. It may be cramped; every control must be reachable
// and every text a player needs must be readable.

const softly = expect.configure({ soft: true });
const FULL = { width: 1440, height: 900 };
const ZOOMED = [
  { width: 720, height: 450 }, // 1440x900
  { width: 960, height: 540 }, // 1920x1080
];
const CREATURES = [
  "Grizzly Bears",
  "Balduvian Bears",
  "Runeclaw Bear",
  "Llanowar Elves",
  "Colossal Dreadmaw",
  "Gigantosaurus",
];
const DECK =
  [
    "Commander:",
    `1 ${COMMANDER_NAME}`,
    "",
    "Mainboard:",
    ...CREATURES.map((n) => `1 ${n}`),
    `${99 - CREATURES.length} Forest`,
  ].join("\n") + "\n";

/** The opening hand's lines and the dock's box, top to bottom: which lie over the next one or off the window. */
function overprinted(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const parts = [
      ".dock-sheet.stage .sheet-title",
      ".first-turn",
      ".opening-roll-copy",
      ".mulligan-cards",
      ".mulligan-cost",
      ".action-dock",
    ].map((sel) => {
      const r = document.querySelector(sel)!.getBoundingClientRect();
      return { sel, top: r.top, bottom: r.bottom };
    });
    const out = parts.slice(1).flatMap((p, i) => {
      const above = parts[i];
      return p.top < above.bottom - 1 ? [`${p.sel} over ${above.sel}`] : [];
    });
    if (parts[0].top < 45) out.push("the title is under the top bar");
    if (parts.at(-1)!.bottom > window.innerHeight) out.push("the dock is off the window");
    return out;
  });
}

/** Which of these a pointer can't land on anywhere. */
function unreachable(cards: Locator): Promise<string[]> {
  return cards.evaluateAll((els) =>
    els
      .filter((el) => {
        const r = el.getBoundingClientRect();
        for (let x = 0.05; x < 1; x += 0.1)
          for (let y = 0.05; y < 1; y += 0.1) {
            const hit = document.elementFromPoint(r.left + r.width * x, r.top + r.height * y);
            if (hit && el.contains(hit)) return false;
          }
        return true;
      })
      .map((el) => el.getAttribute("aria-label") ?? "?"),
  );
}

test("a four-seat table at 200% browser zoom", async ({ browser, request }) => {
  test.setTimeout(180_000);
  const players: JoinedPlayer[] = [];
  let admins: AdminClient[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(request, adminToken, `Zoomed ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing");
    // "manual": no browser passes while the board is staged. No tips.
    const settings = {
      __version: 27,
      gameplay: { passMode: "manual" },
      help: { tipsOff: true },
    };
    for (const name of ["Alexandra", "Bo", "Christopher W", "Dee"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, name, settings, {
          viewport: FULL,
          deviceScaleFactor: 2,
        }),
      );
    }
    for (const p of players) await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    const me = (await startGameAs(request, adminToken, game.id)).starting_seat ?? 0;
    const page = players[me].page;
    const mine = players[me].playerID;

    // 1. The opening hand: no line is printed over another.
    await expect(page.getByRole("button", { name: "Keep hand" })).toBeVisible({
      timeout: 20_000,
    });
    for (const size of ZOOMED) {
      await page.setViewportSize(size);
      await softly
        .poll(() => overprinted(page), {
          message: `the opening hand at ${size.width}px`,
        })
        .toEqual([]);
      await softly(page.getByRole("button", { name: "Mulligan" })).toBeInViewport({ ratio: 1 });
    }

    // On to a main phase with a board.
    admins = await Promise.all(
      players.map((p) => openAdminClient(adminToken, game.id, p.playerID, p.playerID)),
    );
    const a = admins[me];
    const as = (id: string, type: string) =>
      admins[players.findIndex((p) => p.playerID === id)].sendActionAsPlayer(id, type, {});
    for (let kept = 0; kept < players.length; kept++) {
      const v = await a.waitFor(
        (s) => s.mulligans_open !== true || s.seats.some((q) => q.mulligan_turn === true),
        "a seat to decide",
      );
      const who = v.seats.find((q) => q.mulligan_turn === true);
      if (!who) break;
      await as(who.id, "keep_hand");
      await a.waitFor(
        (s) => s.seats.find((q) => q.mulligan_turn === true)?.id !== who.id,
        "the next seat",
      );
    }
    await a.waitFor((v) => v.state === "active", "game state active");
    await expect(async () => {
      const v = a.snapshot();
      if (v.turn?.step === "precombat_main") return;
      const holder = v.seats[v.turn?.priority_holder ?? -1]?.id;
      if (holder) await as(holder, "pass_priority");
      expect(a.snapshot().turn?.step).toBe("precombat_main");
    }).toPass({ timeout: 60_000, intervals: [100] });
    for (const name of CREATURES) await adminMoveByName(a, mine, name, "library", "battlefield");
    const creatures = page.locator(".panel.self .grid-creatures .card[data-instance-id]");
    await expect(creatures).toHaveCount(CREATURES.length);

    // 2. Your library's menu stands on the screen, at any size.
    const library = page.locator(".panel.self").getByRole("button", { name: /^library:/ });
    for (const size of [FULL, ...ZOOMED]) {
      await page.setViewportSize(size);
      await library.click();
      for (const row of ["Draw a card", "Shuffle library"]) {
        await softly(
          page.getByRole("menuitem", { name: row }),
          `"${row}" at ${size.width}px`,
        ).toBeInViewport({ ratio: 1 });
      }
      await page.keyboard.press("Escape");
    }

    for (const size of ZOOMED) {
      await page.setViewportSize(size);
      // 3. Every creature of yours can be pointed at beside the dock.
      await softly
        .poll(() => unreachable(creatures), {
          message: `your creatures at ${size.width}px`,
        })
        .toEqual([]);
      // An opponent's board opens large enough to read, and so does yours. A
      // hover opens neither: it would come up under the pointer.
      // The top of the avatar: hand and life sit on its lower half.
      await page
        .locator(".panel.opponent .avatar-wrap")
        .first()
        .hover({ position: { x: 40, y: 20 } });
      await page.waitForTimeout(800);
      const expanded = page.locator("[data-board-expanded]");
      await softly(expanded, `opened on hover at ${size.width}px`).toHaveCount(0);
      for (const name of [/^Expand .*'s board$/, /^Expand your own board$/]) {
        await page.getByRole("button", { name }).first().click({ timeout: 5_000 });
        await expect(expanded).toBeVisible();
        await softly
          .poll(async () => (await expanded.boundingBox())!.height, {
            message: `an expanded board's height at ${size.width}px`,
          })
          .toBeGreaterThan(size.height * 0.6);
        await softly
          .poll(() => unreachable(expanded.locator(".grid-creatures .card[data-instance-id]")), {
            message: `creatures on an expanded board at ${size.width}px`,
          })
          .toEqual([]);
        await page.keyboard.press("Escape");
        await expect(expanded).toHaveCount(0);
      }

      // 4. Hovering a card shows its rules text, all of it.
      await page
        .locator(".panel.self .grid-creatures")
        .getByLabel("Llanowar Elves")
        .first()
        .hover({
          position: { x: 20, y: 8 },
        });
      const zoom = page.locator(".overlay", { has: page.locator(".oracle") });
      await expect(zoom.locator(".oracle").first()).toContainText("Add {G}");
      const cut = () =>
        zoom.evaluate((el) => {
          const text = el.querySelector(".oracle")!;
          const [box, r] = [el, text].map((e) => e.getBoundingClientRect());
          return Math.max(r.bottom - box.bottom, text.scrollHeight - text.clientHeight);
        });
      await softly
        .poll(cut, { message: `px of rules text cut off at ${size.width}px` })
        .toBeLessThanOrEqual(0);
      await page.mouse.move(size.width / 2, 20);
      await expect(zoom).toHaveCount(0);
    }

    // 5. Life history lists every seat inside its own panel.
    await page.setViewportSize(FULL);
    const dock = page.getByRole("region", { name: L.actions, exact: true });
    await dock.getByRole("button", { name: "more actions" }).click();
    await dock.getByText("Life history", { exact: true }).click();
    const history = page.locator("#life-history-popover");
    await expect(history.locator("h4")).toHaveCount(players.length);
    const outside = await history.evaluate((el) => {
      const p = el.getBoundingClientRect();
      return [...el.querySelectorAll("h4")]
        .filter((h) => {
          const r = h.getBoundingClientRect();
          return r.left < p.left || r.right > p.right || r.top < p.top || r.bottom > p.bottom;
        })
        .map((h) => h.textContent?.trim().replace(/\s+/g, " "));
    });
    expect(outside, "life totals printed outside the life history panel").toEqual([]);
  } finally {
    admins.forEach((c) => c.close());
    await closeAll(...players);
  }
});
