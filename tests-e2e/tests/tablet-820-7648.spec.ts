import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { COMMANDER_NAME } from "./deck-fixture";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { adminMoveByName, findCardOnBattlefield, openAdminClient } from "./s19-helpers";

// #7648: the narrowest table we support, a tablet held upright (820px)
// with three opponents.
//
//   - The attention strip is narrower there than any message in it, so the
//     opening-hands roll-call spilled out of its box and over the board.
//   - An opponent with an enchantment, an artifact and lands had the first
//     one cut off at their panel's edge.
//   - The labels of those three groups sat at different heights.

const NAMED = ["Sol Ring", "Rhystic Study"];
const DECK =
  ["Commander:", `1 ${COMMANDER_NAME}`, "", "Mainboard:", ...NAMED.map((n) => `1 ${n}`), "97 Plains"].join(
    "\n",
  ) + "\n";

test("four seats at 820px: messages keep their text, and no back-row card is cut off", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const players: JoinedPlayer[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(request, adminToken, `Tablet 7648 ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing");
    for (let i = 0; i < 4; i++) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, `Seat ${i + 1}`, undefined, {
          viewport: { width: 820, height: 1180 },
        }),
      );
    }
    for (const p of players) await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    await startGameAs(request, adminToken, game.id);

    const { page } = players[0];
    const banner = page.getByLabel(L.openingHandDecisions, { exact: true });
    await expect(banner).toBeVisible({ timeout: 30_000 });
    const spill = await banner.evaluate((el) => {
      const b = el.getBoundingClientRect();
      const kids = [...el.querySelectorAll("*")].map((k) => k.getBoundingClientRect());
      return {
        past: Math.max(...kids.map((k) => k.right - b.right)),
        page: b.right - document.documentElement.clientWidth,
        // #4537: it stays up, so it covers nobody's name.
        names: [...document.querySelectorAll(".panel .identity .name-line")]
          .filter((n) => {
            const r = n.getBoundingClientRect();
            return r.left < b.right && b.left < r.right && r.top < b.bottom && b.top < r.bottom;
          })
          .map((n) => (n.textContent ?? "").trim()),
      };
    });
    expect.soft(spill.past, "the roll-call stays inside its box").toBeLessThanOrEqual(1);
    expect.soft(spill.page, "and on the page").toBeLessThanOrEqual(0);
    expect.soft(spill.names, "and covers nobody's name").toEqual([]);

    const admins = await Promise.all(
      players.map((p) => openAdminClient(adminToken, game.id, p.playerID, p.playerID)),
    );
    try {
      // Hands are kept in turn order, each by its own seat.
      for (let kept = 0; kept < players.length; kept++) {
        const v = await admins[0].waitFor(
          (s) => s.mulligans_open !== true || s.seats.some((q) => q.mulligan_turn === true),
          "a seat to decide",
        );
        const who = v.seats.find((q) => q.mulligan_turn === true);
        if (!who) break;
        const seat = players.findIndex((p) => p.playerID === who.id);
        await admins[seat].sendActionAsPlayer(who.id, "keep_hand", {});
        await admins[0].waitFor(
          (s) => s.seats.find((q) => q.mulligan_turn === true)?.id !== who.id,
          "the next seat",
        );
      }
      await admins[0].waitFor((v) => v.state === "active", "game state active");
      for (const [i, p] of players.entries()) {
        for (const name of [...NAMED, "Plains"]) {
          await adminMoveByName(admins[i], p.playerID, name, "library", "battlefield");
        }
        await admins[i].waitFor(
          (v) => NAMED.every((n) => findCardOnBattlefield(v, n)),
          `seat ${i + 1}'s board is out`,
        );
      }
    } finally {
      admins.forEach((a) => a.close());
    }

    const cards = page.locator(".panel.opponent .grid-middle .card[data-instance-id]");
    await expect(cards).toHaveCount(9, { timeout: 30_000 });
    // Polled, because the rows settle a frame or two after the cards arrive.
    await expect
      .poll(
        () =>
          cards.evaluateAll((els) =>
            Math.max(
              ...els.map((el) => {
                const c = el.getBoundingClientRect();
                const m = el.closest(".grid-middle")!.getBoundingClientRect();
                return Math.max(m.left - c.left, c.right - m.right);
              }),
            ),
          ),
        { message: "a back-row card runs past its panel" },
      )
      .toBeLessThanOrEqual(1);

    // The lands' cards are smaller than their neighbours' here, but the
    // labels over them share a line, below the avatar and its life total.
    const labels = await page.locator(".panel.opponent").evaluateAll((panels) =>
      panels.map((p) => {
        const tops = [...p.querySelectorAll(".grid-middle .row-label")].map(
          (l) => l.getBoundingClientRect().top,
        );
        const seat = p.querySelector("[data-seat-identity]")!;
        const foot = Math.max(
          ...[seat, ...seat.querySelectorAll("*")].map((e) => e.getBoundingClientRect().bottom),
        );
        return {
          count: tops.length,
          spread: Math.max(...tops) - Math.min(...tops),
          clear: Math.min(...tops) - foot,
        };
      }),
    );
    for (const [i, l] of labels.entries()) {
      expect(l.count, `opponent ${i + 1}: labels in the back row`).toBe(3);
      expect.soft(l.spread, `opponent ${i + 1}: labels share a line`).toBeLessThanOrEqual(1);
      expect.soft(l.clear, `opponent ${i + 1}: labels are below the avatar`).toBeGreaterThanOrEqual(0);
    }
  } finally {
    await closeAll(...players);
  }
});
