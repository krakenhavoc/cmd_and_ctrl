import { expect, test, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { COMMANDER_NAME } from "./deck-fixture";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { adminMoveByName, openAdminClient, type AdminClient } from "./s19-helpers";

// Combat at a four-seat table on a touch tablet:
//
//   1. On its side, the dock's attack request is as tall as your half of
//      the table; it must not lie over a creature you could attack with.
//   2. Each opponent's "…" (choose attackers) stays on their name's line.
//   3. Turning the tablet mid-combat leaves every arrow on its creature.

const softly = expect.configure({ soft: true });
const LANDSCAPE = { width: 1024, height: 768 };
const UPRIGHT = { width: 820, height: 1180 };
const SETTINGS_VERSION = 27;
const CREATURES = [
  "Grizzly Bears",
  "Balduvian Bears",
  "Runeclaw Bear",
  "Llanowar Elves",
  "Colossal Dreadmaw",
  "Gigantosaurus",
  "Boggart Brute",
  "White Knight",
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

/** Your creatures a finger can't land on the middle of. */
function covered(page: Page): Promise<string[]> {
  return page.locator(".panel.self .grid-creatures .card[data-instance-id]").evaluateAll((els) =>
    els
      .filter((el) => {
        const r = el.getBoundingClientRect();
        const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
        return !hit || !el.contains(hit);
      })
      .map((el) => el.getAttribute("aria-label") ?? "?"),
  );
}

/** How far the worst attack arrow starts from the attacker nearest to it. */
function arrowMiss(page: Page, attackers: string[]): Promise<number> {
  return page.locator("svg.arrows .attack-line .seat-cap").evaluateAll((caps, ids) => {
    const boxes = ids.map((id) =>
      document.querySelector(`.panel .card[data-instance-id="${id}"]`)!.getBoundingClientRect(),
    );
    if (caps.length !== ids.length) return Infinity;
    return Math.max(
      ...caps.map((cap) => {
        const c = cap.getBoundingClientRect();
        const x = c.left + c.width / 2;
        const y = c.top + c.height / 2;
        return Math.min(
          ...boxes.map((b) =>
            Math.hypot(Math.max(b.left - x, 0, x - b.right), Math.max(b.top - y, 0, y - b.bottom)),
          ),
        );
      }),
    );
  }, attackers);
}

test("combat by touch on a tablet, turned half way through", async ({ browser, request }) => {
  test.setTimeout(240_000);
  const players: JoinedPlayer[] = [];
  let admins: AdminClient[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(request, adminToken, `Tablet combat ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing");
    // "manual": no browser passes while the board is staged.
    const settings = { __version: SETTINGS_VERSION, gameplay: { passMode: "manual" } };
    for (const name of ["Alexandra", "Bo", "Christopher W", "Dee"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, name, settings, {
          viewport: LANDSCAPE,
          hasTouch: true,
        }),
      );
    }
    for (const p of players) await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    const me = (await startGameAs(request, adminToken, game.id)).starting_seat ?? 0;
    admins = await Promise.all(
      players.map((p) => openAdminClient(adminToken, game.id, p.playerID, p.playerID)),
    );
    const a = admins[me];
    const mine = players[me].playerID;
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

    // Whoever holds priority passes, until the game is at `step`.
    const passTo = async (step: string) => {
      await expect(async () => {
        const v = a.snapshot();
        if (v.turn?.step === step) return;
        const holder = v.seats[v.turn?.priority_holder ?? -1]?.id;
        if (holder) await as(holder, "pass_priority");
        expect(a.snapshot().turn?.step).toBe(step);
      }).toPass({ timeout: 60_000, intervals: [100] });
    };
    await passTo("precombat_main");
    for (const name of CREATURES) {
      // One of them may be in the opening hand.
      const inHand = a
        .snapshot()
        .seats.find((s) => s.id === mine)!
        .hand.cards.some((c) => c.name === name);
      await adminMoveByName(a, mine, name, inHand ? "hand" : "library", "battlefield");
    }
    await as(mine, "untap_all");
    await passTo("declare_attackers");

    const page = players[me].page;
    const dock = page.getByRole("region", { name: L.actions, exact: true });
    const board = page.locator(".panel.self .grid-creatures .card[data-instance-id]");
    await expect(dock.getByRole("button", { name: L.noAttacks, exact: true })).toBeVisible({
      timeout: 15_000,
    });
    await expect(board).toHaveCount(CREATURES.length);
    // A tip can sit over the board; it is not what this looks at.
    await page.getByRole("button", { name: "Hide tips" }).tap({ timeout: 3_000 }).catch(() => {});

    // 1.
    await softly
      .poll(() => covered(page), { message: "the dock lies over a creature", timeout: 15_000 })
      .toEqual([]);

    // 2.
    for (const p of players) {
      if (p.playerID === mine) continue;
      const name = await dock.getByRole("button", { name: p.name, exact: true }).boundingBox();
      const more = await dock
        .getByRole("button", { name: `Choose attackers against ${p.name}`, exact: true })
        .boundingBox();
      softly(Math.abs(more!.y - name!.y), `${p.name}'s "…" is on another line`).toBeLessThan(5);
    }

    // 3. Every creature at the next player, then the tablet is turned.
    const target = players[(me + 1) % 4];
    await dock.getByRole("button", { name: target.name, exact: true }).tap();
    await a.waitFor(
      (v) => v.battlefield.cards.filter((c) => c.attacking_target).length === CREATURES.length,
      "all of them attack",
      15_000,
    );
    const attackers = a
      .snapshot()
      .battlefield.cards.filter((c) => c.attacking_target)
      .map((c) => c.instance_id);
    for (const size of [UPRIGHT, LANDSCAPE, UPRIGHT]) {
      await target.page.setViewportSize(size);
      await softly
        .poll(() => arrowMiss(target.page, attackers), {
          message: `an attack arrow is off its creature at ${size.width}px`,
          timeout: 15_000,
        })
        .toBeLessThan(16);
    }
  } finally {
    admins.forEach((c) => c.close());
    await closeAll(...players);
  }
});
