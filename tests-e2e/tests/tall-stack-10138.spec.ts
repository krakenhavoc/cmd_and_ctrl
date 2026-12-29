import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { buildDeck } from "./s19-deck-fixture";
import {
  adminMoveByName,
  findCardInPlayerHand,
  findCardOnBattlefield,
  seedHandWithCard,
  setupS19Game,
  type JoinedPlayer,
  type S19Setup,
  type SnapshotView,
} from "./s19-helpers";

// #10138: the tall-stack controls in the real app (ADR 0143 §4.2's second
// amendment of 2026-12-29). Ten activations of Shivan Dragon's {R}: +1/+0
// make a 10-item stack. Resolve all, pressed by both players, clears it with
// no prompt, although the opponent holds a Lightning Bolt that would stop
// Smart at each one. Then, on a second stack of ten, a Stop here on the 4th
// item from the top lets the three above it resolve and stops there.
//
// autopassDecision.test.ts and stackRun.test.ts hold the rules; this holds
// the wiring.

const STACK = 10;
const MOUNTAINS = 2 * STACK;

// Both decks hold both cards: whoever goes first plays the dragon, and the
// other holds the Bolt.
const deck = () =>
  buildDeck(["Shivan Dragon", "Lightning Bolt"], "Mountain", 97);

const lane = (p: JoinedPlayer) =>
  p.page.getByRole("region", { name: L.stackPile.any.stem });
const resolveAll = (p: JoinedPlayer) =>
  lane(p).getByRole("button", { name: L.resolveAll, exact: true });

const activeID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.active_seat)?.id;
const holderID = (v: SnapshotView) =>
  v.seats.find((s) => s.seat === v.turn?.priority_holder)?.id;
const stackSize = (v: SnapshotView) => (v.stack_items ?? []).length;

test.describe("#10138 tall stacks", () => {
  let s: S19Setup;

  test.afterEach(async () => {
    await s?.shutdown();
  });

  test("Resolve all clears ten items with no prompt, and a Stop here on item 4 stops there", async ({
    browser,
    request,
  }) => {
    test.slow();
    // Neither player's client passes their own stack by itself, so the ten
    // activations all land before anyone passes.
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
    await adminMoveByName(
      s.admin,
      me.playerID,
      "Shivan Dragon",
      "library",
      "battlefield",
    );
    for (let i = 0; i < MOUNTAINS; i++) {
      await adminMoveByName(
        s.admin,
        me.playerID,
        "Mountain",
        "library",
        "battlefield",
      );
    }
    await adminMoveByName(
      s.admin,
      them.playerID,
      "Mountain",
      "library",
      "battlefield",
    );
    await seedHandWithCard(s.admin, them.playerID, "Lightning Bolt");
    const dragon = findCardOnBattlefield(s.admin.snapshot(), "Shivan Dragon");
    expect(dragon).not.toBeNull();

    const pump = async () => {
      for (let i = 0; i < STACK; i++) {
        await s.admin.sendActionAsPlayer(me.playerID, "activate_ability", {
          source_card_id: dragon!.instance_id,
          ability_index: 0,
          auto_tap: true,
        });
      }
      await s.admin.waitFor(
        (v) => stackSize(v) === STACK,
        "ten pumps on the stack",
        20_000,
      );
    };

    // 1. Resolve all, pressed by both players, clears the stack.
    await pump();
    await expect(resolveAll(me)).toBeVisible();
    await resolveAll(me).click();
    await expect(resolveAll(me)).toHaveAttribute("aria-pressed", "true");
    await resolveAll(them).click();
    await s.admin.waitFor(
      (v) => stackSize(v) === 0,
      "the stack resolved under Resolve all",
      30_000,
    );
    // Nobody was asked anything: the Bolt is still in hand.
    expect(
      findCardInPlayerHand(s.admin.snapshot(), them.playerID, "Lightning Bolt"),
    ).not.toBeNull();
    // It turned itself off with the stack.
    await expect(resolveAll(me)).toBeHidden();

    // 2. A Stop here on the 4th item from the top stops there.
    await s.admin.waitFor(
      (v) => holderID(v) === me.playerID,
      "priority back",
      10_000,
    );
    await pump();
    const items = s.admin.snapshot().stack_items ?? [];
    const fourth = items[items.length - 4]!;
    // Ten items are more than the pile shows: its "+N more" opens the
    // whole stack as rows, each with its own Stop here.
    await lane(them).locator("button[aria-expanded]").first().click();
    const mark = lane(them)
      .getByRole("list", { name: "the stack, top first" })
      .locator(`[data-stack-stop="${fourth.id}"]`);
    await mark.click();
    await expect(mark).toHaveAttribute("aria-pressed", "true");
    await resolveAll(me).click();
    await s.admin.waitFor(
      (v) => stackSize(v) === STACK - 3 && holderID(v) === them.playerID,
      "the three above the mark resolved, and the mark's player holds priority",
      30_000,
    );
    // It stays there: the marked item is on top, waiting for them.
    await them.page.waitForTimeout(1_500);
    const after = s.admin.snapshot();
    expect(stackSize(after)).toBe(STACK - 3);
    expect(after.stack_items![after.stack_items!.length - 1]!.id).toBe(
      fourth.id,
    );
    expect(holderID(after)).toBe(them.playerID);
  });
});
