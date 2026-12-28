import { expect, test, type Page } from "@playwright/test";
import { adminLogin, createGame, joinViaAPI, startGameAs, uploadDeckAs } from "./lobby-api";
import { COMMANDER_NAME } from "./deck-fixture";
import { joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  findCardOnBattlefield,
  keepAllHands,
  openAdminClient,
  type AdminClient,
} from "./s19-helpers";

// A turned card is wider than an upright one, so a creature row that just
// fits has to be fitted again when its creatures tap, as on any big attack.
// The turn's extra room is padding, which no resize observer reports, so
// the row kept its upright size and its ends ran off the board until
// something else resized it.

// Vanilla creatures: nothing here triggers when they arrive.
const CREATURES = [
  "Grizzly Bears",
  "Runeclaw Bear",
  "Balduvian Bears",
  "Alpine Grizzly",
  "Bear Cub",
  "Forest Bear",
  "Barbary Apes",
  "Centaur Courser",
  "Trained Armodon",
  "Nessian Courser",
  "Gorilla Warrior",
  "Elvish Warrior",
  "Kalonian Tusker",
  "Spined Wurm",
] as const;

const DECK =
  [
    "Commander:",
    `1 ${COMMANDER_NAME}`,
    "",
    "Mainboard:",
    ...CREATURES.map((c) => `1 ${c}`),
    `${99 - CREATURES.length} Forest`,
  ].join("\n") + "\n";

/** How many of the viewer's creatures reach past their row's edges. */
function outside(page: Page): Promise<number> {
  return page.evaluate(() => {
    const row = [...document.querySelectorAll<HTMLElement>('.slot[data-pos="self"] .row')].find(
      (r) => r.querySelector(".row-name")?.textContent === "creatures",
    );
    if (!row) return -1;
    const edge = row.getBoundingClientRect();
    return [...row.querySelectorAll(".host .card")].filter((c) => {
      const r = c.getBoundingClientRect();
      return r.left < edge.left - 1 || r.right > edge.right + 1;
    }).length;
  });
}

test("a full creature row still fits its board when every creature taps", async ({
  browser,
  request,
}) => {
  test.slow();
  let me: JoinedPlayer | null = null;
  let admin: AdminClient | null = null;
  try {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Tapped row ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing on fresh game");
    me = await joinAsPlayer(browser, game.id, game.invite_token, "Ana", undefined, {
      viewport: { width: 1440, height: 900 },
    });
    const other = await joinViaAPI(game.id, game.invite_token, "Bo");
    await uploadDeckAs(request, token, game.id, me.playerID, DECK);
    await uploadDeckAs(request, token, game.id, other.player_id, DECK);
    await startGameAs(request, token, game.id);
    admin = await openAdminClient(token, game.id, me.playerID, other.player_id);
    await keepAllHands(admin);

    for (const name of CREATURES) {
      await adminMoveByName(admin, me.playerID, name, "library", "battlefield");
    }
    const { page } = me;
    const cards = page.locator('.slot[data-pos="self"] .row .host .card');
    await expect(cards).toHaveCount(CREATURES.length);
    await expect.poll(() => outside(page)).toBe(0);

    for (const name of CREATURES) {
      const card = findCardOnBattlefield(admin.snapshot(), name);
      if (!card) throw new Error(`${name} missing from the battlefield`);
      await admin.sendActionAsPlayer(me.playerID, "tap", { instance_id: card.instance_id });
    }
    await expect(page.locator('.slot[data-pos="self"] .row .host .card.tapped')).toHaveCount(
      CREATURES.length,
    );
    await expect.poll(() => outside(page)).toBe(0);
  } finally {
    admin?.close();
    await me?.context.close();
  }
});
