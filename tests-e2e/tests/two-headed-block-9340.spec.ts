import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { COMMANDER_NAME } from "./deck-fixture";
import {
  adminLogin,
  joinViaAPI,
  startGameAs,
  uploadDeckAs,
  type GameMeta,
} from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  findCardOnBattlefield,
  openAdminClient,
  type AdminClient,
  type SnapshotCard,
  type SnapshotView,
} from "./s19-helpers";

// #9340, CR 805.10d: at a Two-Headed Giant table either defending player's
// creatures may block a creature attacking either of them. The server took
// the block, but Dan's browser offered him only attackers aimed at himself.
//
// Ann attacks Cara with one creature. Dan, Cara's teammate, blocks it from
// his page: one creature by clicking the board, a second from the list. The
// other seats play over the admin socket.

const BEARS = ["Grizzly Bears", "Runeclaw Bear"] as const;
const DECK = `Commander:\n1 ${COMMANDER_NAME}\n\nMainboard:\n1 ${BEARS[0]}\n1 ${BEARS[1]}\n97 Forest\n`;

type Blocking = SnapshotCard & {
  blocking_target?: string;
  attacking_target?: string;
};

test("a defender blocks a creature attacking their teammate, by click and from the list (#9340)", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const config = (await (await request.get("/config")).json()) as {
    features?: { two_headed_giant?: boolean };
  };
  test.skip(
    config.features?.two_headed_giant !== true,
    "this server does not offer Two-Headed Giant",
  );

  const adminToken = await adminLogin(request);
  const res = await request.post("/games", {
    data: { name: "Teammate block 9340", two_headed_giant: true },
    headers: { Authorization: `Bearer ${adminToken}` },
  });
  expect(res.ok(), await res.text()).toBe(true);
  const meta = (await res.json()) as GameMeta;
  const invite = meta.invite_token!;

  let dan: JoinedPlayer | null = null;
  let team1: AdminClient | null = null;
  let team2: AdminClient | null = null;
  try {
    const ann = (await joinViaAPI(meta.id, invite, "Ann")).player_id;
    const ben = (await joinViaAPI(meta.id, invite, "Ben")).player_id;
    const cara = (await joinViaAPI(meta.id, invite, "Cara")).player_id;
    dan = await joinAsPlayer(browser, meta.id, invite, "Dan");
    const danID = dan.playerID;
    for (const id of [ann, ben, cara, danID]) {
      await uploadDeckAs(request, adminToken, meta.id, id, DECK);
    }
    await startGameAs(request, adminToken, meta.id);
    const t1 = (team1 = await openAdminClient(adminToken, meta.id, ann, ben));
    const t2 = (team2 = await openAdminClient(
      adminToken,
      meta.id,
      cara,
      danID,
    ));

    // Everyone keeps, then passes, until Ann may attack. A refusal is a
    // stale read (Dan's browser passes for him too), so read again.
    const key = (v: SnapshotView) =>
      JSON.stringify([
        v.turn?.step,
        v.turn?.priority_holder,
        v.turn?.active_seat,
        v.seats.find((s) => s.mulligan_turn === true)?.id,
      ]);
    const annAttacks = (v: SnapshotView) =>
      v.mulligans_open !== true &&
      v.turn?.active_seat === 0 &&
      v.turn?.step === "declare_attackers" &&
      v.turn?.priority_holder === 0;
    for (let i = 0; i < 120 && !annAttacks(t1.snapshot()); i++) {
      const v = t1.snapshot();
      const who = v.mulligans_open
        ? v.seats.find((s) => s.mulligan_turn === true)
        : v.seats.find((s) => s.seat === v.turn?.priority_holder);
      if (who) {
        await (who.seat < 2 ? t1 : t2)
          .sendActionAsPlayer(
            who.id,
            v.mulligans_open ? "keep_hand" : "pass_priority",
            {},
          )
          .catch(() => undefined);
      }
      await t1
        .waitFor((n) => key(n) !== key(v), "the table moves on", 3_000)
        .catch(() => undefined);
    }
    expect(annAttacks(t1.snapshot())).toBe(true);

    await adminMoveByName(t1, ann, BEARS[0], "library", "battlefield");
    await t1.sendActionAsPlayer(ann, "untap_all", {}); // clears summoning sickness
    const attacker = findCardOnBattlefield(t1.snapshot(), BEARS[0])!;
    for (const bear of BEARS) {
      await adminMoveByName(t2, danID, bear, "library", "battlefield");
    }
    await t1.sendActionAsPlayer(ann, "declare_attacker", {
      attacker: attacker.instance_id,
      target: cara,
    });
    // The other seats pass on to blocks. Cara, with no creature, owes none.
    for (let i = 0; i < 12; i++) {
      const v = t1.snapshot();
      if (v.turn?.step !== "declare_attackers") break;
      const who = v.seats.find((s) => s.seat === v.turn?.priority_holder);
      if (who) {
        await (who.seat < 2 ? t1 : t2)
          .sendActionAsPlayer(who.id, "pass_priority", {})
          .catch(() => undefined);
      }
      await t1
        .waitFor((n) => key(n) !== key(v), "the attack moves on", 3_000)
        .catch(() => undefined);
    }

    const page = dan.page;
    const blocks = (v: SnapshotView, name: string) =>
      (v.battlefield.cards as Blocking[]).some(
        (c) =>
          c.name === name &&
          c.controller === danID &&
          c.blocking_target === attacker.instance_id,
      );
    const request9340 = page
      .getByRole("region", { name: L.actions, exact: true })
      .getByRole("dialog", { name: "declare blockers" });
    await expect(request9340).toBeVisible();

    // --- by click: your creature, then the attacker ------------------
    const danBear = (name: string) =>
      (t2.snapshot().battlefield.cards as Blocking[]).find(
        (c) => c.name === name && c.controller === danID,
      )!.instance_id;
    const card = (id: string) =>
      page.locator(`.card[data-instance-id="${id}"]`).first();
    await card(danBear(BEARS[1])).click();
    await card(attacker.instance_id).click();
    await t2.waitFor((v) => blocks(v, BEARS[1]), "the clicked block");

    // --- from the list -----------------------------------------------
    await request9340.getByRole("button", { name: L.showAsList }).click();
    await page
      .getByRole("group", { name: new RegExp(`^${BEARS[0]}.* blocks$`) })
      .getByRole("button", { name: new RegExp(`^${BEARS[0]}`) })
      .click();
    await t2.waitFor((v) => blocks(v, BEARS[0]), "the block from the list");

    await page.getByRole("button", { name: /^Done blocking/ }).click();
    await t1.waitFor(
      (v) => (v.turn?.priority_holder ?? -1) >= 0,
      "the declaration to finish",
    );
    expect(blocks(t1.snapshot(), BEARS[0])).toBe(true);
    expect(blocks(t1.snapshot(), BEARS[1])).toBe(true);
  } finally {
    team1?.close();
    team2?.close();
    await closeAll(dan);
  }
});
