import { expect, test, type Page } from "@playwright/test";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  openAdminClient,
  seedHandWithCard,
} from "./s19-helpers";

// A four-seat game on a touch tablet, on its side (1024x768) and upright
// (820x1180), the smallest table we support.
//
//   #8763: the action dock covered the pre-game deck dialog's main button.
//   #8764: a card picker's names sat beside the cards, cut to one letter.
//   #8765: your own lands ran off the left edge of a full back row.
//   #8766: "+ Promise" covered an opponent's "Lands" label.
//   #8767: the life, poison and energy steppers were 14 to 18px targets.

// Five separate faults: report each, not only the first.
const softly = expect.configure({ soft: true });
const LANDSCAPE = { width: 1024, height: 768 };
const UPRIGHT = { width: 820, height: 1180 };
const WALKERS = ["Garruk Wildspeaker", "Nissa, Who Shakes the World"];
const ARTIFACTS = [
  "Sol Ring",
  "Arcane Signet",
  "Lightning Greaves",
  "Swiftfoot Boots",
  "Skullclamp",
  "The Great Henge",
];
const ENCHANTMENTS = [
  "Rhystic Study",
  "Doubling Season",
  "Propaganda",
  "Parallel Lives",
];
const NAMED = [...WALKERS, ...ARTIFACTS, ...ENCHANTMENTS];
// Eight, so the hand is over the limit of seven whatever was drawn.
const SPELLS = [
  "Cultivate",
  "Counterspell",
  "Harmonize",
  "Beast Within",
  "Fact or Fiction",
  "Cyclonic Rift",
  "Kodama's Reach",
  "Krosan Grip",
];
const DECK =
  [
    "Commander:",
    "1 Tatyova, Benthic Druid",
    "",
    "Mainboard:",
    ...[...NAMED, ...SPELLS].map((n) => `1 ${n}`),
    "40 Forest",
    `${99 - NAMED.length - SPELLS.length - 40} Island`,
  ].join("\n") + "\n";

/** How far the worst card of your own back row runs past either edge of it. */
function backRowSpill(page: Page): Promise<number> {
  return page.locator(".panel.self .grid-middle").evaluate((m) => {
    const r = m.getBoundingClientRect();
    return Math.max(
      ...[...m.querySelectorAll(".card[data-instance-id]")].map((c) => {
        const b = c.getBoundingClientRect();
        return Math.max(r.left - b.left, b.right - r.right);
      }),
    );
  });
}

/** Waits until no label, card or chip of the table has moved for 400ms. */
async function settled(page: Page): Promise<void> {
  await page.evaluate(async () => {
    const read = () =>
      [
        ...document.querySelectorAll(
          ".row-label, .card[data-instance-id], .promises .add",
        ),
      ]
        .map((e) => {
          const r = e.getBoundingClientRect();
          return `${Math.round(r.left)},${Math.round(r.top)},${Math.round(r.width)}`;
        })
        .join(" ");
    const end = performance.now() + 10_000;
    for (let last = ""; performance.now() < end; ) {
      const now = read();
      if (now === last) return;
      last = now;
      await new Promise((r) => setTimeout(r, 400));
    }
  });
}

test("a touch tablet: the deck dialog, a full board, a discard and the steppers", async ({
  browser,
  request,
}) => {
  test.setTimeout(180_000);
  const players: JoinedPlayer[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(
      request,
      adminToken,
      `Tablet 8763 ${Date.now()}`,
    );
    if (!game.invite_token) throw new Error("invite token missing");
    for (let i = 0; i < 4; i++) {
      players.push(
        await joinAsPlayer(
          browser,
          game.id,
          game.invite_token,
          `Seat ${i + 1}`,
          undefined,
          {
            viewport: LANDSCAPE,
            hasTouch: true,
          },
        ),
      );
    }

    // #8763: nothing lies over any part of the dialog.
    const dialog = players[0].page.locator(".deck-import-modal");
    await expect(dialog).toBeVisible({ timeout: 30_000 });
    const covered = () =>
      dialog.evaluate((d) => {
        const r = d.getBoundingClientRect();
        const out = new Set<string>();
        for (let fx = 0.02; fx < 1; fx += 0.06)
          for (let fy = 0.02; fy < 1; fy += 0.06) {
            const hit = document.elementFromPoint(
              r.left + r.width * fx,
              r.top + r.height * fy,
            );
            if (hit && !d.contains(hit))
              out.add(hit.closest("[class]")?.className ?? hit.tagName);
          }
        return [...out];
      });
    await softly
      .poll(covered, { message: "something covers the deck dialog" })
      .toEqual([]);

    for (const p of players)
      await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    const started = await startGameAs(request, adminToken, game.id);
    const me = started.starting_seat ?? 0;
    const { page } = players[me];

    const admins = await Promise.all(
      players.map((p) =>
        openAdminClient(adminToken, game.id, p.playerID, p.playerID),
      ),
    );
    try {
      for (let kept = 0; kept < players.length; kept++) {
        const v = await admins[0].waitFor(
          (s) =>
            s.mulligans_open !== true ||
            s.seats.some((q) => q.mulligan_turn === true),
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
      const mine = players[me].playerID;
      for (const name of NAMED) {
        await adminMoveByName(admins[me], mine, name, "library", "battlefield");
      }
      for (let i = 0; i < 6; i++) {
        for (const land of ["Forest", "Island"]) {
          await adminMoveByName(
            admins[me],
            mine,
            land,
            "library",
            "battlefield",
          );
        }
      }
      for (const [i, p] of players.entries()) {
        if (i === me) continue;
        // Two piles of four fill the row at 820px, so its label starts at
        // the panel's edge.
        for (let k = 0; k < 4; k++) {
          for (const land of ["Forest", "Island"]) {
            await adminMoveByName(
              admins[i],
              p.playerID,
              land,
              "library",
              "battlefield",
            );
          }
        }
      }

      // #8765: your whole back row is on the board.
      await expect(
        page.locator(".panel.self .grid-middle .card[data-instance-id]"),
      ).toHaveCount(NAMED.length + 12, { timeout: 30_000 });
      await settled(page);
      await softly
        .poll(() => backRowSpill(page), {
          message: "a card of your back row is off the board",
        })
        .toBeLessThanOrEqual(1);

      // #8767: 11px out from the middle of each stepper still hits it.
      const missed = await page
        .locator(".panel.self .identity")
        .evaluate((id) =>
          [...id.querySelectorAll(".life-btn, .counter-btn")].flatMap((b) => {
            const r = b.getBoundingClientRect();
            const x = r.left + r.width / 2;
            const y = r.top + r.height / 2;
            return [
              [-11, 0],
              [11, 0],
              [0, -11],
              [0, 11],
            ]
              .filter(
                ([dx, dy]) => document.elementFromPoint(x + dx, y + dy) !== b,
              )
              .map(
                ([dx, dy]) => `${b.getAttribute("aria-label")} at ${dx},${dy}`,
              );
          }),
        );
      softly(missed, "a stepper's target is under 24px").toEqual([]);

      // #8766: at both sizes "+ Promise" covers no label of the board under it.
      for (const size of [UPRIGHT, LANDSCAPE]) {
        await page.setViewportSize(size);
        await settled(page);
        const overlaps = () =>
          page.locator(".panel.opponent").evaluateAll((panels) =>
            panels.flatMap((p) => {
              const chip = p
                .querySelector(".promises .add")!
                .getBoundingClientRect();
              return [
                ...p.querySelectorAll(
                  ".grid-middle .row-label, .identity .avatar-wrap, .command-strip .card, .pile-bar .thumb",
                ),
              ]
                .filter((l) => {
                  const r = l.getBoundingClientRect();
                  return (
                    r.left < chip.right &&
                    chip.left < r.right &&
                    r.top < chip.bottom &&
                    chip.top < r.bottom
                  );
                })
                .map((l) => (l.textContent ?? "").trim().slice(0, 20));
            }),
          );
        await softly
          .poll(overlaps, {
            message: `+ Promise covers something at ${size.width}px`,
          })
          .toEqual([]);
      }

      // #8764: more than seven cards at your cleanup, and each name under its card.
      for (const name of SPELLS) await seedHandWithCard(admins[me], mine, name);
    } finally {
      admins.forEach((a) => a.close());
    }
    // Your turn runs out: you end it and the others pass, until the
    // cleanup step asks for the discard.
    const tiles = page.locator("button.card-pick");
    const press = (p: Page, name: RegExp) =>
      p
        .locator(".action-dock")
        .getByRole("button", { name })
        .first()
        .click({ timeout: 300 })
        .catch(() => {});
    await expect(async () => {
      if (!(await tiles.first().isVisible())) {
        // Pressed again while it runs, End turn stops (#9316).
        if ((await page.locator("button.end-turn[aria-pressed=false]").count()) > 0)
          await press(page, /^End turn/);
        for (const [i, p] of players.entries())
          if (i !== me) await press(p.page, /^(Pass|Next)/);
      }
      expect(await tiles.count()).toBeGreaterThan(7);
    }).toPass({ timeout: 60_000 });
    await expect(tiles.first()).toBeVisible();
    const names = await tiles.evaluateAll((els) =>
      els.map((el) => {
        const card = el.querySelector(".card")!.getBoundingClientRect();
        const name = el.querySelector<HTMLElement>(".pick-name")!;
        return {
          name: name.textContent,
          under: name.getBoundingClientRect().top >= card.bottom - 1,
          cut: name.scrollWidth > name.clientWidth + 1,
        };
      }),
    );
    softly(names.filter((n) => !n.under || n.cut)).toEqual([]);
  } finally {
    await closeAll(...players);
  }
});
