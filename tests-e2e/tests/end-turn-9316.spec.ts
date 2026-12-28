import { expect, test, type Locator } from "@playwright/test";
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

// End turn and Skip to my turn in the real app (ADR 0143 §4.2, the owner's
// two decisions of 2026-12-27).
//
// #9316: End turn passes to the end of your turn, but stops for an
// opponent's spell you can answer and at a step you pinned.
// #9321: Skip to my turn pressed in your own first main phase runs to your
// next turn's. It used to switch straight back off.
//
// autopassDecision.test.ts holds the rules; this holds the wiring.

const deck = () => buildDeck(["Counterspell", "Think Twice"], "Island", 97);

const dock = (p: JoinedPlayer) =>
  p.page.getByRole("region", { name: "actions", exact: true });
const endTurn = (p: JoinedPlayer) =>
  dock(p).getByRole("button", { name: "End turn" });
const skip = (p: JoinedPlayer) =>
  dock(p).getByRole("button", { name: "Skip to my turn" });
const pin = (p: JoinedPlayer, step: string): Locator =>
  dock(p).locator(`[data-phase] button[data-step="${step}"]`);

const activeID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.active_seat)?.id;
const holderID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.priority_holder)?.id;

test.describe("End turn and Skip to my turn on your own turn", () => {
  let s: S19Setup;
  let me: JoinedPlayer;
  let them: JoinedPlayer;

  async function start() {
    me = activeID(s.admin.snapshot()) === s.caster.playerID ? s.caster : s.opponent;
    them = me === s.caster ? s.opponent : s.caster;
    await s.admin.waitFor(
      (v) => v.turn?.step === "precombat_main" && holderID(v) === me.playerID,
      "the first player's main phase",
      20_000,
    );
  }

  test.afterEach(async () => {
    await s?.shutdown();
  });

  test("#9316: End turn stops for a spell you can counter, then runs on", async ({
    browser,
    request,
  }) => {
    test.slow();
    s = await setupS19Game(browser, request, {
      casterGameplay: {},
      opponentGameplay: {},
      casterDeck: deck(),
      opponentDeck: deck(),
    });
    await start();
    for (const p of [me, them])
      for (let i = 0; i < 2; i++)
        await adminMoveByName(s.admin, p.playerID, "Island", "library", "battlefield");
    await seedHandWithCard(s.admin, me.playerID, "Counterspell");
    const spell = await seedHandWithCard(s.admin, them.playerID, "Think Twice");

    await pin(them, "begin_combat").click();
    await expect(endTurn(me)).toHaveAttribute("aria-pressed", "false");
    await endTurn(me).click();
    await s.admin.waitFor(
      (v) => v.turn?.step === "begin_combat" && holderID(v) === them.playerID,
      "the opponent's pinned stop",
    );
    await expect(endTurn(me)).toHaveAttribute("aria-pressed", "true");

    await s.admin.sendActionAsPlayer(them.playerID, "cast_spell", {
      instance_id: spell.instance_id,
      from_zone: "hand",
      auto_tap: true,
      strict: true,
    });
    await dock(them).getByRole("button", { name: "Pass", exact: true }).click();
    await s.admin.waitFor((v) => holderID(v) === me.playerID, "priority over the spell");
    // Longer than the table's stack hold, which only delays a pass.
    await me.page.waitForTimeout(4_000);
    const stopped = s.admin.snapshot();
    expect(stopped.stack_items).toHaveLength(1);
    expect(holderID(stopped)).toBe(me.playerID);
    expect(findCardInPlayerHand(stopped, me.playerID, "Counterspell")).not.toBeNull();

    // Declined, it goes on: past main 2, where the opponent is no longer pinned.
    await dock(me).getByRole("button", { name: "Pass", exact: true }).click();
    await s.admin.waitFor(
      (v) => (v.stack_items ?? []).length === 0 && holderID(v) === them.playerID,
      "the spell resolved and End turn passed again",
    );
    await dock(them).getByRole("button", { name: "Next", exact: true }).click();
    await s.admin.waitFor(
      (v) => activeID(v) === them.playerID || v.turn?.step === "cleanup",
      "the turn runs out",
    );
  });

  test("#9316: End turn stops at your pin, and stops when pressed again", async ({
    browser,
    request,
  }) => {
    test.slow();
    s = await setupS19Game(browser, request, {
      casterGameplay: {},
      opponentGameplay: {},
      casterDeck: deck(),
      opponentDeck: deck(),
    });
    await start();
    await pin(me, "end").click();
    await endTurn(me).click();
    await s.admin.waitFor(
      (v) => v.turn?.step === "end" && holderID(v) === me.playerID,
      "End turn walked to the pinned end step",
    );
    await me.page.waitForTimeout(1_500);
    expect(s.admin.snapshot().turn?.step).toBe("end");
    expect(holderID(s.admin.snapshot())).toBe(me.playerID);
    await expect(endTurn(me)).toHaveAttribute("aria-pressed", "true");
    await endTurn(me).click();
    await expect(endTurn(me)).toHaveAttribute("aria-pressed", "false");
  });

  test("#9321: Skip to my turn in your own first main phase runs to your next one", async ({
    browser,
    request,
  }) => {
    test.slow();
    s = await setupS19Game(browser, request, {
      casterGameplay: {},
      opponentGameplay: {},
      casterDeck: deck(),
      opponentDeck: deck(),
    });
    await start();
    await skip(me).click();
    const discard = (p: JoinedPlayer) => dock(p).getByRole("dialog", { name: /discard \d+ card/i });
    const answerDiscard = async (p: JoinedPlayer) => {
      if (!(await discard(p).isVisible())) return;
      await discard(p).locator("button.card-pick:not([disabled])").first().click();
      await discard(p).getByRole("button", { name: "Discard", exact: true }).click();
    };
    await expect
      .poll(
        async () => {
          await answerDiscard(me);
          return activeID(s.admin.snapshot());
        },
        { timeout: 20_000 },
      )
      .toBe(them.playerID);
    await expect(skip(me)).toHaveAttribute("aria-pressed", "true");

    await s.admin.waitFor(
      (v) => v.turn?.step === "precombat_main" && holderID(v) === them.playerID,
      "the opponent's main phase",
      20_000,
    );
    await endTurn(them).click();
    await expect
      .poll(
        async () => {
          await answerDiscard(them);
          const v = s.admin.snapshot();
          return `${v.turn?.step} ${activeID(v) === me.playerID}`;
        },
        { timeout: 20_000 },
      )
      .toBe("precombat_main true");
    // The toggle left on from the turns before switches off here.
    await expect(skip(me)).toHaveAttribute("aria-pressed", "false");
    await me.page.waitForTimeout(1_500);
    expect(s.admin.snapshot().turn?.step).toBe("precombat_main");
  });
});
