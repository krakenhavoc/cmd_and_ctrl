import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { DOCK_PRIMARY } from "./dock-primary";
import { CARDS } from "./s19-deck-fixture";
import { adminMoveByName, setupS19Game } from "./s19-helpers";

// Next pressed twice on a slow connection. The second press used to reach
// the server after the first had moved the table on, and pass a window the
// player had not seen: here, declare attackers, with a creature to attack.

const DELAY_MS = 300;

test("a second press on Next before the answer does not skip combat", async ({
  browser,
  request,
}) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  try {
    const v = s.admin.snapshot();
    const activeID = v.seats.find((p) => p.seat === v.turn?.active_seat)!.id;
    const active = activeID === s.caster.playerID ? s.caster : s.opponent;
    if (active === s.caster) {
      await adminMoveByName(s.admin, activeID, CARDS.AcidicSlime, "library", "battlefield");
    } else {
      const c = v.seats.find((p) => p.id === activeID)!.command.cards[0];
      await s.admin.sendActionAsPlayer(activeID, "move_card", {
        instance_id: c.instance_id,
        src: { kind: "command", owner: activeID },
        dst: { kind: "battlefield" },
      });
    }
    await s.admin.sendActionAsPlayer(activeID, "untap_all", {});

    const { page } = active;
    let passes = 0;
    await page.routeWebSocket(/\/ws\?.*game=/, (ws) => {
      const server = ws.connectToServer();
      ws.onMessage((m) => {
        if (String(m).includes('"type":"pass_priority"')) passes++;
        setTimeout(() => server.send(m), DELAY_MS);
      });
      server.onMessage((m) => setTimeout(() => ws.send(m), DELAY_MS));
    });
    await page.reload();
    const next = page
      .getByRole("region", { name: L.actions, exact: true })
      .getByRole("button", { name: DOCK_PRIMARY });
    await expect(next).toBeEnabled({ timeout: 20_000 });

    await next.click();
    await next.click();
    expect(passes).toBe(1);
    // The second impatient press, as the next window appears.
    await expect.poll(() => passes, { intervals: [20] }).toBe(2);
    await next.click();

    await s.admin.waitFor(
      (w) => w.turn?.step === "declare_attackers",
      "declare attackers",
      15_000,
    );
    await page.waitForTimeout(3_000); // longer than a late pass needs
    expect(s.admin.snapshot().turn?.step).toBe("declare_attackers");

    // Answered: a press passes again.
    await next.click();
    await s.admin.waitFor(
      (w) => w.turn?.step !== "declare_attackers",
      "the press after the answer to pass",
      15_000,
    );
  } finally {
    await s.shutdown();
  }
});
