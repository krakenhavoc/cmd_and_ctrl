import { expect, test, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { DOCK_PRIMARY } from "./dock-primary";
import { CARDS } from "./s19-deck-fixture";
import { adminMoveByName, setupS19Game, type S19Setup } from "./s19-helpers";

// An action the connection drops with. The server never gets it, and the
// browser gets neither an ack nor an error.

// dropNext reloads the page behind a proxied game socket. The returned
// function swallows the next action frame of a type and drops the socket.
async function dropNext(page: Page): Promise<(type: string) => () => boolean> {
  let want = "";
  let hit = false;
  await page.routeWebSocket(/\/ws\?.*game=/, (ws) => {
    const server = ws.connectToServer();
    ws.onMessage((m) => {
      if (want && String(m).includes(`"type":"${want}"`)) {
        want = "";
        hit = true;
        void server.close();
        void ws.close({ code: 4500 }); // any code but 1000 is redialled
        return;
      }
      server.send(m);
    });
  });
  await page.reload();
  await expect(page.getByRole("region", { name: L.actions, exact: true })).toBeVisible({
    timeout: 20_000,
  });
  return (type) => {
    want = type;
    hit = false;
    return () => hit;
  };
}

function sides(s: S19Setup) {
  const v = s.admin.snapshot();
  const id = v.seats.find((p) => p.seat === v.turn?.active_seat)!.id;
  return id === s.caster.playerID
    ? { active: s.caster, other: s.opponent }
    : { active: s.opponent, other: s.caster };
}

test("an automatic pass lost with the connection is made again", async ({ browser, request }) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  try {
    const { active, other } = sides(s);
    const drop = await dropNext(other.page);
    const dropped = drop("pass_priority");
    // The other seat has no stop in this main phase, so it passes by itself.
    await active.page.getByRole("button", { name: DOCK_PRIMARY }).click();
    await expect.poll(dropped).toBe(true);
    await s.admin.waitFor(
      (v) => v.turn?.step !== "precombat_main",
      "the table to move on after the reconnect",
      15_000,
    );
  } finally {
    await s.shutdown();
  }
});

test("an attack lost with the connection says so and can be sent again", async ({
  browser,
  request,
}) => {
  test.slow();
  const s = await setupS19Game(browser, request);
  try {
    const { active } = sides(s);
    if (active === s.caster) {
      await adminMoveByName(s.admin, active.playerID, CARDS.AcidicSlime, "library", "battlefield");
    } else {
      const c = s.admin.snapshot().seats.find((p) => p.id === active.playerID)!.command.cards[0];
      await s.admin.sendActionAsPlayer(active.playerID, "move_card", {
        instance_id: c.instance_id,
        src: { kind: "command", owner: active.playerID },
        dst: { kind: "battlefield" },
      });
    }
    const drop = await dropNext(active.page);
    await s.admin.sendActionAsPlayer(active.playerID, "untap_all", {});
    await s.admin.sendAction("advance_step", {});
    await s.admin.waitFor(
      (v) => v.turn?.step === "declare_attackers",
      "declare attackers",
      15_000,
    );
    const creature = s.admin
      .snapshot()
      .battlefield.cards.find((c) => c.type_line?.includes("Creature"))!;
    await active.page.locator(`[data-instance-id="${creature.instance_id}"]`).first().click();
    const attack = active.page.getByRole("button", { name: L.attackWith(1), exact: true });
    const dropped = drop("declare_attackers");
    await attack.click();
    await expect.poll(dropped).toBe(true);
    await expect(
      active.page.getByText("The connection dropped before the table answered"),
    ).toBeVisible();
    expect(s.admin.snapshot().turn?.step).toBe("declare_attackers");
    await attack.click();
    await s.admin.waitFor(
      (v) => v.turn?.step !== "declare_attackers",
      "the second press to attack",
      15_000,
    );
  } finally {
    await s.shutdown();
  }
});
