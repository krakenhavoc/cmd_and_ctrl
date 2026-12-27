import { expect, test, type Page } from "@playwright/test";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { COMMANDER_NAME } from "./deck-fixture";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  openAdminClient,
  type AdminClient,
} from "./s19-helpers";

// A fight played with only the keyboard, found by the names a screen reader
// says: pick an attacker, block it, then cast a spell with a target.

const DECK =
  [
    "Commander:",
    `1 ${COMMANDER_NAME}`,
    "",
    "Mainboard:",
    "1 Grizzly Bears",
    "1 Runeclaw Bear",
    "1 Giant Growth",
    "96 Forest",
  ].join("\n") + "\n";

/** Tab until the focus is on a control whose name and state match. */
async function tabTo(page: Page, want: RegExp): Promise<void> {
  const seen: string[] = [];
  for (let i = 0; i < 140; i++) {
    const at = await page.evaluate(() => {
      const e = document.activeElement;
      if (!e || e === document.body) return "";
      const name = e.getAttribute("aria-label") || e.textContent || "";
      return `${name.trim()} | ${e.getAttribute("aria-description") ?? ""}`;
    });
    if (want.test(at)) return;
    seen.push(at);
    await page.keyboard.press("Tab");
  }
  throw new Error(
    `Tab never reached ${want}; it went through:\n${seen.join("\n")}`,
  );
}

test("attack, block and cast at a target with only the keyboard", async ({
  browser,
  request,
}) => {
  test.setTimeout(180_000);
  const players: JoinedPlayer[] = [];
  let admins: AdminClient[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(
      request,
      adminToken,
      `Keyboard combat ${Date.now()}`,
    );
    if (!game.invite_token) throw new Error("invite token missing");
    const settings = { __version: 27, gameplay: { passMode: "manual" } };
    for (const name of ["Alexandra", "Bo"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, name, settings),
      );
    }
    for (const p of players)
      await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    const me =
      (await startGameAs(request, adminToken, game.id)).starting_seat ?? 0;
    admins = await Promise.all(
      players.map((p) =>
        openAdminClient(adminToken, game.id, p.playerID, p.playerID),
      ),
    );
    const a = admins[me];
    const as = (id: string, type: string) =>
      admins[players.findIndex((p) => p.playerID === id)].sendActionAsPlayer(
        id,
        type,
        {},
      );
    for (let kept = 0; kept < players.length; kept++) {
      const v = await a.waitFor(
        (s) =>
          s.mulligans_open !== true ||
          s.seats.some((q) => q.mulligan_turn === true),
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
    const mine = players[me].playerID;
    const theirs = players[1 - me].playerID;
    const put = async (
      id: string,
      name: string,
      to: "battlefield" | "hand",
    ) => {
      const own = admins[players.findIndex((p) => p.playerID === id)];
      const hand = own.snapshot().seats.find((s) => s.id === id)!.hand.cards;
      const inHand = hand.some((c) => c.name === name);
      if (inHand && to === "hand") return;
      await adminMoveByName(own, id, name, inHand ? "hand" : "library", to);
    };
    await put(mine, "Grizzly Bears", "battlefield");
    await put(mine, "Forest", "battlefield");
    await put(mine, "Giant Growth", "hand");
    await put(theirs, "Runeclaw Bear", "battlefield");
    await as(mine, "untap_all");
    await passTo("declare_attackers");

    // Attack.
    const page = players[me].page;
    await expect(
      page.locator('.panel.self .card[aria-label*="can attack"]').first(),
    ).toBeVisible({ timeout: 15_000 });
    await tabTo(page, /^Grizzly Bears, .*can attack/);
    // Z reads the card out (#9076).
    const zoom = page.locator("[data-zoom-announcer]");
    await page.keyboard.press("z");
    await expect(zoom).toContainText("Grizzly Bears");
    await page.keyboard.press("Escape");
    await expect(zoom).toHaveText("");
    await page.keyboard.press("Enter");
    await tabTo(page, /^Attack with 1/);
    await page.keyboard.press("Enter");
    await a.waitFor(
      (v) =>
        v.battlefield.cards.some(
          (c) => c.name === "Grizzly Bears" && !!c.attacking_target,
        ),
      "the attack",
    );
    await passTo("declare_blockers");

    // Block it, on the board.
    const other = players[1 - me].page;
    await expect(other.getByRole("button", { name: /^No blocks/ })).toBeVisible(
      {
        timeout: 15_000,
      },
    );
    await tabTo(other, /^Runeclaw Bear, .*can block/);
    await other.keyboard.press("Enter");
    await tabTo(other, /^Grizzly Bears, .*can be blocked/);
    await other.keyboard.press("Enter");
    await tabTo(other, /^Done blocking/);
    await other.keyboard.press("Enter");
    await expect(
      page.locator(
        '.card[aria-label^="Runeclaw Bear"][aria-description*="blocking Grizzly Bears"]',
      ),
    ).toHaveCount(1, { timeout: 15_000 });

    // Giant Growth on the attacker.
    await expect(
      page.locator('.card[aria-label*="Giant Growth, castable"]').first(),
    ).toBeVisible({
      timeout: 15_000,
    });
    await tabTo(page, /^Giant Growth, castable/);
    await page.keyboard.press("Enter");
    await tabTo(page, /^Grizzly Bears.*legal target/);
    await page.keyboard.press("Enter");
    await expect(page.locator("[data-stack-lane-announcer]")).toContainText(
      "Giant Growth",
      {
        timeout: 15_000,
      },
    );
  } finally {
    for (const c of admins) c.close();
    await closeAll(...players);
  }
});
