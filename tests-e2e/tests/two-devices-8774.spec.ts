import { expect, test, type Page } from "@playwright/test";
import { setupS19Game } from "./s19-helpers";

// One seat open on two devices.
//
// #8774: both pass by themselves. The slower one's pass used to land in
// whatever window its seat held next, and a whole turn went by.
// #8775: with different trigger-order settings, each kept answering the
// other's change without end.
// #9317: each passed through the other's pins.
//
// The second device is the same session in its own context, with a delay
// on every game frame it sends and receives.

const DELAY_MS = 150;

test("a slower second device neither skips the turn nor fights over settings", async ({
  browser,
  request,
}) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  const now = s.admin.snapshot();
  const active = now.seats.find((p) => p.seat === now.turn?.active_seat)!;
  const next = [s.caster, s.opponent].find((p) => p.playerID !== active.id)!;
  const nextSeat = now.seats.find((p) => p.id === next.playerID)!.seat;

  const state = await next.page.context().storageState();
  for (const origin of state.origins) {
    for (const item of origin.localStorage) {
      if (item.name !== "cmdctrl.settings.v1") continue;
      const settings = JSON.parse(item.value);
      settings.gameplay = { ...settings.gameplay, triggerOrder: "always" };
      item.value = JSON.stringify(settings);
    }
  }
  const context = await browser.newContext({ storageState: state });
  try {
    const page = await context.newPage();
    const sentPrefs: number[] = [];
    await page.routeWebSocket(/\/ws\?.*game=/, (ws) => {
      const server = ws.connectToServer();
      ws.onMessage((m) => {
        if (String(m).includes("set_trigger_order_preference"))
          sentPrefs.push(Date.now());
        setTimeout(() => server.send(m), DELAY_MS);
      });
      server.onMessage((m) => setTimeout(() => ws.send(m), DELAY_MS));
    });
    await page.goto(next.page.url());
    await expect(
      page.getByRole("region", { name: "actions", exact: true }),
    ).toBeVisible({
      timeout: 20_000,
    });
    // Its own setting goes out once, and the first device leaves it be.
    await expect.poll(() => sentPrefs.length).toBe(1);
    await page.waitForTimeout(3_000);
    expect(sentPrefs).toHaveLength(1);

    // The other player ends their turn: this seat stops in its own main.
    await s.admin.sendActionAsPlayer(active.id, "end_turn", {});
    await s.admin.waitFor(
      (v) =>
        v.turn?.active_seat === nextSeat && v.turn?.step === "precombat_main",
      "the next player's main phase",
      20_000,
    );
    // Longer than the late passes need to arrive.
    await page.waitForTimeout(5_000);
    const turn = s.admin.snapshot().turn;
    expect([turn?.active_seat, turn?.step, turn?.priority_holder]).toEqual([
      nextSeat,
      "precombat_main",
      nextSeat,
    ]);
  } finally {
    await context.close();
    await s.shutdown();
  }
});

test("a step pinned on the device in use is not passed by the other", async ({
  browser,
  request,
}) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  const now = s.admin.snapshot();
  const active = now.seats.find((p) => p.seat === now.turn?.active_seat)!;
  const mine = [s.caster, s.opponent].find((p) => p.playerID === active.id)!;
  const dock = (page: Page) =>
    page.getByRole("region", { name: "actions", exact: true });
  const elsewhere = "auto-pass runs in your other tab or device";
  const heldAtCombat = async () => {
    const turn = s.admin.snapshot().turn;
    expect([turn?.active_seat, turn?.step, turn?.priority_holder]).toEqual([
      active.seat,
      "begin_combat",
      active.seat,
    ]);
  };

  const context = await browser.newContext({
    storageState: await mine.page.context().storageState(),
  });
  try {
    const page = await context.newPage();
    await page.goto(mine.page.url());
    await expect(dock(page)).toContainText(elsewhere, { timeout: 20_000 });

    await dock(mine.page)
      .locator('[data-phase] button[data-step="begin_combat"]')
      .click();
    await dock(mine.page).locator("button.next").click();
    await s.admin.waitFor(
      (v) =>
        v.turn?.step === "begin_combat" &&
        v.turn?.priority_holder === active.seat,
      "the pinned step",
      20_000,
    );
    await page.waitForTimeout(2_000);
    await heldAtCombat();

    // Used, the other device takes over, and leaves this window alone.
    await page.keyboard.press("Shift");
    await expect(dock(mine.page)).toContainText(elsewhere);
    await expect(dock(page)).not.toContainText(elsewhere);
    await page.waitForTimeout(1_000);
    await heldAtCombat();
  } finally {
    await context.close();
    await s.shutdown();
  }
});
