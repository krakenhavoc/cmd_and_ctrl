import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { buildDeck } from "./s19-deck-fixture";
import {
  adminMoveByName,
  findCardInPlayerHand,
  seedHandWithCard,
  setupS19Game,
  type JoinedPlayer,
  type S19Setup,
  type SnapshotView,
} from "./s19-helpers";

// #10109: the dock's No interaction toggle in the real app (ADR 0143 §4.2's
// amendment of 2026-12-29). Pressed, the client passes through an opponent's
// spell although its player holds a Counterspell for it, and the toggle
// stays on across turns until pressed again, here by its key.
//
// autopassDecision.test.ts holds the rules; this holds the wiring.

const deck = () => buildDeck(["Counterspell", "Think Twice"], "Island", 97);

const dock = (p: JoinedPlayer) =>
  p.page.getByRole("region", { name: "actions", exact: true });
const noInteraction = (p: JoinedPlayer) =>
  dock(p).getByRole("button", { name: L.noInteraction, exact: true });

const activeID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.active_seat)?.id;
const holderID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.priority_holder)?.id;

test.describe("#10109 No interaction", () => {
  let s: S19Setup;

  test.afterEach(async () => {
    await s?.shutdown();
  });

  test("passes through a spell you could counter, and stays on until pressed again", async ({
    browser,
    request,
  }) => {
    test.slow();
    // Whoever goes first casts and then presses Pass, so neither seat's
    // client may pass its own spell for it: with autoPassOwnStack on (the
    // default) it sometimes did before the click, and the click then
    // waited on a Pass that never came (#9962, 1 run in 5).
    s = await setupS19Game(browser, request, {
      casterGameplay: { autoPassOwnStack: false },
      opponentGameplay: { autoPassOwnStack: false },
      casterDeck: deck(),
      opponentDeck: deck(),
    });
    const me =
      activeID(s.admin.snapshot()) === s.caster.playerID
        ? s.caster
        : s.opponent;
    const them = me === s.caster ? s.opponent : s.caster;
    await s.admin.waitFor(
      (v) => v.turn?.step === "precombat_main" && holderID(v) === me.playerID,
      "the first player's main phase",
      20_000,
    );
    for (const p of [me, them])
      for (let i = 0; i < 2; i++)
        await adminMoveByName(
          s.admin,
          p.playerID,
          "Island",
          "library",
          "battlefield",
        );
    await seedHandWithCard(s.admin, them.playerID, "Counterspell");
    const spell = await seedHandWithCard(s.admin, me.playerID, "Think Twice");

    await expect(noInteraction(them)).toHaveAttribute("aria-pressed", "false");
    await noInteraction(them).click();
    await expect(noInteraction(them)).toHaveAttribute("aria-pressed", "true");

    await s.admin.sendActionAsPlayer(me.playerID, "cast_spell", {
      instance_id: spell.instance_id,
      from_zone: "hand",
      auto_tap: true,
      strict: true,
    });
    await dock(me).getByRole("button", { name: "Pass", exact: true }).click();
    // The opponent's client passes for them, Counterspell in hand, so the
    // spell resolves with nobody pressing anything on their side.
    await s.admin.waitFor(
      (v) => (v.stack_items ?? []).length === 0 && holderID(v) === me.playerID,
      "Think Twice resolved under No interaction",
      20_000,
    );
    expect(
      findCardInPlayerHand(s.admin.snapshot(), them.playerID, "Counterspell"),
    ).not.toBeNull();

    // On across the turn: still pressed once the opponent's turn begins.
    await dock(me)
      .getByRole("button", { name: "End turn", exact: true })
      .click();
    const discard = dock(me).getByRole("dialog", { name: /discard \d+ card/i });
    await expect
      .poll(
        async () => {
          if (await discard.isVisible()) {
            await discard
              .locator("button.card-pick:not([disabled])")
              .first()
              .click();
            await discard
              .getByRole("button", { name: "Discard", exact: true })
              .click();
          }
          return activeID(s.admin.snapshot());
        },
        { timeout: 20_000 },
      )
      .toBe(them.playerID);
    await expect(noInteraction(them)).toHaveAttribute("aria-pressed", "true");

    // One key turns it off.
    await them.page.keyboard.press("n");
    await expect(noInteraction(them)).toHaveAttribute("aria-pressed", "false");
  });
});
