import { expect, test, type Locator } from "@playwright/test";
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
  } finally {
    admins.forEach((c) => c.close());
    await closeAll(...players);
  }
});
