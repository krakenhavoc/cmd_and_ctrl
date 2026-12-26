import { expect, test, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { makeCommanderDeck } from "./deck-fixture";
import { ADMIN_TOKEN } from "./env";
import { adminLogin, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  keepAllHands,
  openAdminClient,
  playerByID,
  type AdminClient,
  type SnapshotView,
} from "./s19-helpers";

// #8522, ADR 0249: an Oathbreaker table, end to end. The create form's
// format picker makes the table. A player pastes an Oathbreaker list in
// the lobby's deck picker; a Commander list is refused there with the
// one "isn't an Oathbreaker deck" message. Once the game starts and the
// player's Oathbreaker is on the battlefield, the signature spell is cast
// from the castable strip beside the hand. It resolves, goes back to the
// command zone, and its own "+2" tax chip shows beside it
// (L.signatureSpellTax).
//
// The format is offered in every deployment, as Casual is, so this runs
// against a prod-env server too. It needs the Scryfall index, like every
// deck import.

const OATHBREAKER = "Chandra, Torch of Defiance";
const SIGNATURE = "Lightning Bolt";

function oathbreakerDeck(): string {
  return (
    [
      "Oathbreaker:",
      `1 ${OATHBREAKER}`,
      "",
      "Signature Spell:",
      `1 ${SIGNATURE}`,
      "",
      "Deck:",
      "58 Mountain",
    ].join("\n") + "\n"
  );
}

// Tips off, as in lobby.spec: a tip's card can sit over a control.
const TIPS_OFF = { help: { tipsOff: true } };

async function createOathbreakerTable(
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
    .getByRole("radio", { name: new RegExp(`^${L.formatOathbreaker}`) })
    .check();
  const created = page.waitForResponse(
    (r) => r.url().endsWith("/games") && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "create", exact: true }).click();
  const res = await created;
  expect(res.ok(), await res.text()).toBe(true);
  expect(res.request().postDataJSON()).toMatchObject({ format: "oathbreaker" });
  const meta = (await res.json()) as { id: string; invite_token?: string };
  if (!meta.invite_token) throw new Error("invite token missing");
  return { id: meta.id, invite_token: meta.invite_token };
}

// pasteInLobby pastes `source` into the lobby deck picker of the table
// called `name` and presses the footer's Upload deck.
async function pasteInLobby(
  page: Page,
  name: string,
  source: string,
): Promise<void> {
  const card = page.locator("ul.games > li").filter({ hasText: name });
  const picker = card.getByRole("region", { name: "choose your deck" });
  await picker.getByRole("tab", { name: "Paste a list" }).click();
  await picker.getByRole("textbox", { name: "decklist source" }).fill(source);
  await card.locator(".tfoot .btn.primary").click();
}

test("#8522: an Oathbreaker table, a pasted deck and its signature spell cast from the command zone", async ({
  browser,
  request,
}) => {
  test.setTimeout(240_000);
  const players: JoinedPlayer[] = [];
  let admin: AdminClient | null = null;
  const hostContext = await browser.newContext();
  try {
    const name = `Oathbreaker 8522 ${Date.now()}`;
    const game = await createOathbreakerTable(
      await hostContext.newPage(),
      name,
    );
    const adminToken = await adminLogin(request);

    // Manual passing (ADR 0143 §2.1): neither page passes on its own,
    // so the turn moves only when the test passes for a seat.
    for (const who of ["Nissa", "Jace"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, who, {
          ...TIPS_OFF,
          gameplay: { passMode: "manual" },
        }),
      );
    }
    const [first, second] = players;

    // The deck picker, in the lobby: a Commander list gets one clear
    // message, and the Oathbreaker list seats.
    await first.page.goto("/#/lobby");
    const card = first.page.locator("ul.games > li").filter({ hasText: name });
    await pasteInLobby(first.page, name, makeCommanderDeck());
    await expect(card.getByText(/isn't an Oathbreaker deck/)).toBeVisible({
      timeout: 45_000,
    });
    await pasteInLobby(first.page, name, oathbreakerDeck());
    await expect(
      card
        .getByRole("list", { name: "seats" })
        .getByRole("listitem", { name: "seat 1: Nissa" }),
    ).toContainText("Ready", { timeout: 45_000 });
    await uploadDeckAs(
      request,
      adminToken,
      game.id,
      second.playerID,
      oathbreakerDeck(),
    );
    await first.page.goto(`/#/games/${game.id}`);

    await startGameAs(request, adminToken, game.id);
    admin = await openAdminClient(
      adminToken,
      game.id,
      first.playerID,
      second.playerID,
    );
    await keepAllHands(admin);
    // Walk the first turn to its main phase: whoever holds priority
    // passes (a page's own stop, such as a held signature spell, would
    // otherwise wait for a click).
    const inMain = (v: SnapshotView) =>
      v.turn?.step === "precombat_main" &&
      v.turn?.priority_holder === v.turn?.active_seat;
    for (let i = 0; i < 20 && !inMain(admin.snapshot()); i++) {
      const v = admin.snapshot();
      const holder = v.seats.find(
        (q) => q.seat === v.turn?.priority_holder,
      )?.id;
      if (holder) await admin.sendActionAsPlayer(holder, "pass_priority", {});
      await admin
        .waitFor(
          (s) =>
            inMain(s) ||
            s.turn?.priority_holder !== v.turn?.priority_holder ||
            s.turn?.step !== v.turn?.step,
          "priority to move",
          5_000,
        )
        .catch(() => undefined);
    }
    const main = await admin.waitFor(
      inMain,
      "the active seat's precombat main",
      20_000,
    );
    // The seat whose turn it is, by its seat number (the merged view's
    // seat list is not in seat order).
    const casterID = main.seats.find(
      (q) => q.seat === main.turn!.active_seat,
    )!.id;
    const caster = players.find((p) => p.playerID === casterID)!;
    const target = players.find((p) => p.playerID !== casterID)!;
    const command = (v: SnapshotView) => playerByID(v, casterID).command.cards;

    // Both command-zone cards start there; the Oathbreaker goes onto the
    // battlefield (a sandbox move), and a Mountain pays for the spell.
    const bolt = command(main).find((c) => c.name === SIGNATURE);
    const chandra = command(main).find((c) => c.name === OATHBREAKER);
    expect(bolt, "the signature spell starts in the command zone").toBeTruthy();
    expect(chandra, "the Oathbreaker starts in the command zone").toBeTruthy();
    await admin.sendActionAsPlayer(casterID, "move_card", {
      src: { kind: "command", owner: casterID },
      dst: { kind: "battlefield" },
      instance_id: chandra!.instance_id,
    });
    await admin.waitFor(
      (v) =>
        v.battlefield.cards.some((c) => c.instance_id === chandra!.instance_id),
      "the Oathbreaker on the battlefield",
    );
    await adminMoveByName(
      admin,
      casterID,
      "Mountain",
      "library",
      "battlefield",
    );
    await admin.sendActionAsPlayer(casterID, "untap_all", {});
    // The caster's own page may have passed on through the turn while the
    // board was set up (its auto-pass saw nothing castable then); the
    // signature spell is an instant, so any window where the caster holds
    // priority will do.
    const casterSeat = playerByID(main, casterID).seat;
    await admin.waitFor(
      (v) => v.turn?.priority_holder === casterSeat,
      "the caster to hold priority",
      20_000,
    );

    // Cast it from the strip beside the hand, at the other player.
    const page = caster.page;
    // The castable strip beside the hand (ExileStrip): a click casts.
    const strip = page
      .getByRole("group", { name: new RegExp(`^${caster.name} command zone`) })
      .getByRole("button", { name: `${SIGNATURE}, castable` });
    await expect(strip).toBeVisible({ timeout: 15_000 });
    await strip.click({ timeout: 10_000 });
    // Targeting starts; the other player's avatar is a legal pick.
    const avatar = page.locator(
      `.identity.cast-targetable[data-seat-identity="${target.playerID}"] .avatar-wrap`,
    );
    await expect(avatar).toBeVisible({ timeout: 10_000 });
    await avatar.click({ timeout: 10_000 });
    await admin.waitFor(
      (v) =>
        (v.stack_items ?? []).some(
          (it) => it.source_card_id === bolt!.instance_id,
        ),
      "the signature spell on the stack",
    );

    // Both pass; it resolves and goes home, with its own tax.
    for (let i = 0; i < 6; i++) {
      const v = admin.snapshot();
      if (
        !(v.stack_items ?? []).some(
          (it) => it.source_card_id === bolt!.instance_id,
        )
      )
        break;
      const holder = v.seats.find(
        (q) => q.seat === v.turn?.priority_holder,
      )?.id;
      if (holder) await admin.sendActionAsPlayer(holder, "pass_priority", {});
      await page.waitForTimeout(300);
    }
    await admin.waitFor(
      (v) => command(v).some((c) => c.instance_id === bolt!.instance_id),
      "the signature spell back in the command zone",
      20_000,
    );
    const chip = page.locator(".tax-chip");
    await expect(chip).toHaveText("+2", { timeout: 10_000 });
    await expect(chip).toHaveAttribute(
      "aria-label",
      `${L.signatureSpellTax} · +2 mana`,
    );
  } finally {
    admin?.close();
    await closeAll(...players);
    await hostContext.close();
  }
});
