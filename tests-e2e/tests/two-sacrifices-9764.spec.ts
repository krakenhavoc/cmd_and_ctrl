import { expect, test } from "@playwright/test";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { COMMANDER_NAME } from "./deck-fixture";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  findCardOnBattlefield,
  keepAllHands,
  openAdminClient,
  playerByID,
  seedHandWithCard,
} from "./s19-helpers";

// #9764: a cast that owes two sacrifices asks for each in its own prompt.
// Deadly Dispute costs "sacrifice an artifact or creature", and Silverquill,
// the Disputant gives it casualty 1 (CR 702.153a). The first prompt takes the
// spell's own cost, the second takes casualty's and no longer offers the
// creature already picked, and both are in the graveyard with the spell and
// casualty's trigger on the stack.

const DISPUTE = "Deadly Dispute";
const SILVERQUILL = "Silverquill, the Disputant";
const BEARS = "Grizzly Bears";
const ELVES = "Llanowar Elves";

function makeDeck(): string {
  return (
    [
      "Commander:",
      `1 ${COMMANDER_NAME}`,
      "",
      "Mainboard:",
      `1 ${DISPUTE}`,
      `1 ${SILVERQUILL}`,
      `1 ${BEARS}`,
      `1 ${ELVES}`,
      "95 Swamp",
    ].join("\n") + "\n"
  );
}

test("#9764: a mandatory sacrifice and a granted casualty are asked for one after the other", async ({
  browser,
  request,
}) => {
  test.setTimeout(180_000);
  const players: JoinedPlayer[] = [];
  let admin: Awaited<ReturnType<typeof openAdminClient>> | null = null;
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(request, adminToken, `Two sacrifices 9764 ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing");
    for (const name of ["Player One", "Player Two"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, name, {
          help: { tipsOff: true },
          gameplay: { passMode: "careful" },
        }),
      );
    }
    for (const p of players) {
      await uploadDeckAs(request, adminToken, game.id, p.playerID, makeDeck());
    }
    await startGameAs(request, adminToken, game.id);
    admin = await openAdminClient(adminToken, game.id, players[0].playerID, players[1].playerID);
    await keepAllHands(admin);
    const main = await admin.waitFor(
      (v) =>
        v.turn?.step === "precombat_main" && v.turn?.priority_holder === v.turn?.active_seat,
      "the active seat's precombat main",
      20_000,
    );
    const casterID = main.seats[main.turn?.active_seat ?? 0]!.id;
    const page = players.find((p) => p.playerID === casterID)!.page;

    for (const name of [SILVERQUILL, BEARS, ELVES, "Swamp", "Swamp"]) {
      await adminMoveByName(admin, casterID, name, "library", "battlefield");
    }
    await admin.sendActionAsPlayer(casterID, "untap_all", {});
    const dispute = await seedHandWithCard(admin, casterID, DISPUTE);
    await admin.waitFor(
      (v) => [SILVERQUILL, BEARS, ELVES].every((n) => findCardOnBattlefield(v, n)),
      "the three creatures on the battlefield",
    );

    await page.setViewportSize({ width: 1366, height: 768 });
    const card = page.locator(`[data-instance-id="${dispute.instance_id}"]`).first();
    await expect(card).toBeVisible({ timeout: 15_000 });
    await card.focus();
    await page.keyboard.press("Enter");

    // Claim casualty beside the spell's own cost.
    await page.getByRole("button", { name: "Casualty 1" }).click();
    await page.getByRole("button", { name: "Cast", exact: true }).click();

    // First the spell's own sacrifice: any of the three creatures.
    const options = page.locator("button.prompt-opt");
    const sacrifice = page.getByRole("button", { name: "Sacrifice", exact: true });
    await expect(options.filter({ hasText: SILVERQUILL })).toBeVisible({ timeout: 10_000 });
    await expect(options).toHaveCount(3);
    await options.filter({ hasText: BEARS }).click();
    await sacrifice.click();

    // Then casualty's, with nothing picked yet and the Bears no longer on offer.
    await expect(options).toHaveCount(2);
    await expect(options.filter({ hasText: BEARS })).toHaveCount(0);
    await expect(sacrifice).toBeDisabled();
    await options.filter({ hasText: ELVES }).click();
    await sacrifice.click();

    const cast = await admin.waitFor(
      (v) =>
        (v.stack_items ?? []).some((s) => s.source_card_id === dispute.instance_id) &&
        playerByID(v, casterID).graveyard.cards.length === 2,
      "Deadly Dispute on the stack and both creatures in the graveyard",
      15_000,
    );
    expect(
      playerByID(cast, casterID)
        .graveyard.cards.map((c) => c.name)
        .sort(),
    ).toEqual([BEARS, ELVES]);
    // The spell and casualty's copy trigger.
    expect(cast.stack_items ?? []).toHaveLength(2);
  } finally {
    admin?.close();
    await closeAll(...players);
  }
});
