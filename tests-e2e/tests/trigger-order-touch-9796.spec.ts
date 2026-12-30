import { expect, test, type Page } from "@playwright/test";
import { buildDeck } from "./s19-deck-fixture";
import {
  adminMoveByName,
  findCardOnBattlefield,
  setupS19Game,
  type S19Setup,
} from "./s19-helpers";

// The trigger-order prompt on a touch tablet held landscape (trig131).
//
// #9796: on a short screen the sheet opened above the dock, in the 270px
// or less a landscape tablet leaves there, and showed one row (1024x600)
// or none (844x390). It now opens beside the dock, as tall as the play
// area. #9797: under a coarse pointer the reuse toggle (and a grouped
// row's To front) is a 44px target. #9798: the rows' position badges make
// one column, left-aligned.

const SHEET = ".dock-sheet:not([hidden])";
const PRIMARY = "Resolve in this order";
const NON_BASICS = [
  "Soul Warden",
  "Essence Warden",
  "Impact Tremors",
  "Elvish Visionary",
];
const dockOf = (page: Page) =>
  page.getByRole("region", { name: "actions", exact: true });

test.describe("trigger order on a short touch screen", () => {
  let setup: S19Setup | null = null;
  test.afterEach(async () => {
    await setup?.shutdown();
    setup = null;
  });

  for (const viewport of [
    { width: 1024, height: 600 },
    { width: 844, height: 390 },
  ]) {
    test(`${viewport.width}x${viewport.height}: every row can be seen and tapped, and the order is sent`, async ({
      browser,
      request,
    }) => {
      test.slow();
      setup = await setupS19Game(browser, request, {
        viewport,
        touch: true,
        casterGameplay: { passMode: "careful", triggerOrder: "always" },
        casterDeck: buildDeck(NON_BASICS, "Forest", 95),
      });
      const { admin, caster } = setup;
      const page = caster.page;
      expect(
        await page.evaluate(() => matchMedia("(pointer: coarse)").matches),
      ).toBe(true);

      // Soul Warden, Essence Warden and Impact Tremors, then Elvish
      // Visionary: four triggers at once. Essence Warden's entry asks
      // nothing (Soul Warden's one trigger has no order).
      for (const name of NON_BASICS.slice(0, 3)) {
        await adminMoveByName(
          admin,
          caster.playerID,
          name,
          "library",
          "battlefield",
        );
        await admin.waitFor(
          (v) =>
            findCardOnBattlefield(v, name) !== null &&
            (v.pending_choices ?? []).length === 0,
          `${name} in play, nothing asked`,
        );
        await setup.admin.waitFor(
          (v) => (v.stack_items ?? []).length <= 1,
          "stack settled",
        );
      }
      const before = (admin.snapshot().stack_items ?? []).length;
      await adminMoveByName(
        admin,
        caster.playerID,
        "Elvish Visionary",
        "library",
        "battlefield",
      );
      await admin.waitFor(
        (v) =>
          (v.pending_choices ?? []).some((c) => c.kind === "trigger_order"),
        "the four triggers ask for an order",
      );
      const dock = dockOf(page);
      const sheet = page.locator(SHEET);
      await expect(sheet.getByText(/triggered at the same time/)).toBeVisible({
        timeout: 20_000,
      });
      const rows = sheet.locator("button.prompt-opt");
      await expect(rows).toHaveCount(4);

      // #9796: beside the dock, not above it.
      const sheetBox = (await sheet.boundingBox())!;
      const dockBox = (await dock.locator(".dock-bar").last().boundingBox())!;
      expect(sheetBox.x + sheetBox.width).toBeLessThanOrEqual(dockBox.x);
      expect(sheetBox.y + sheetBox.height).toBeGreaterThan(dockBox.y);

      // Every row comes into view in the sheet and takes a tap at its
      // centre; #9798: their badges share one left edge.
      const badgeX: number[] = [];
      for (let i = 0; i < 4; i++) {
        const row = rows.nth(i);
        await row.scrollIntoViewIfNeeded();
        const hit = await row.evaluate((b) => {
          const r = b.getBoundingClientRect();
          const at = document.elementFromPoint(
            r.x + r.width / 2,
            r.y + r.height / 2,
          );
          return !!at && b.contains(at);
        });
        expect(hit, `row ${i + 1} takes a tap at its centre`).toBe(true);
        badgeX.push((await row.locator(".prompt-num").boundingBox())!.x);
      }
      for (const x of badgeX)
        expect(Math.abs(x - badgeX[0])).toBeLessThanOrEqual(1);

      // #9797: a finger-sized reuse toggle.
      const toggle = sheet.locator(".remember-toggle");
      await expect(toggle).toHaveCount(1);
      await toggle.scrollIntoViewIfNeeded();
      expect((await toggle.boundingBox())!.height).toBeGreaterThanOrEqual(44);

      // Reorder by touch: clear the suggestion, place the rows last to
      // first, confirm from the dock.
      await dock.getByRole("button", { name: "Clear order" }).tap();
      const labels: string[] = [];
      for (let i = 3; i >= 0; i--) {
        const row = rows.nth(i);
        await row.scrollIntoViewIfNeeded();
        labels.push(((await row.locator("strong").textContent()) ?? "").trim());
        await row.tap();
      }
      await expect(sheet.getByText("4 / 4 ordered")).toBeVisible();
      await dock.getByRole("button", { name: PRIMARY }).tap();
      const after = await admin.waitFor(
        (v) =>
          !(v.pending_choices ?? []).some((c) => c.kind === "trigger_order") &&
          (v.stack_items ?? []).length >= before + 4,
        "the four triggers go on the stack",
      );
      expect((after.stack_items ?? []).length).toBeGreaterThanOrEqual(
        before + 4,
      );
      expect(labels).toHaveLength(4);
    });
  }
});
