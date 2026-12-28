import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { COMMANDER_NAME, makeCommanderDeck } from "./deck-fixture";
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
  openAdminClient,
  type AdminClient,
  type SnapshotView,
} from "./s19-helpers";

// #9322, ADR 0248 §7: at a Two-Headed Giant table the team's second player
// takes the turn too (CR 805.4a), and priority reaches them in each step
// after the first player passes. The browser read "my turn" as holding
// `active_seat`, which names the first player, so on default settings it
// passed the second player's main phases and attack for them.
//
// Ben is the second seat of the first team, in a browser with untouched
// settings. The other three seats pass everything over the admin socket.

const BEAR = "Grizzly Bears";
const LAND = "Forest";

type TeamTurn = SnapshotView["turn"] & { active_team?: number };
const turnOf = (v: SnapshotView) => v.turn as TeamTurn;
const lifeOf = (v: SnapshotView, id: string) =>
  (v.seats.find((s) => s.id === id) as { life?: number } | undefined)?.life ??
  NaN;

test.describe("a team's second player (#9322)", () => {
  test.setTimeout(180_000);

  test("plays a land and attacks on default settings", async ({
    browser,
    request,
  }) => {
    const config = (await (await request.get("/config")).json()) as {
      features?: { two_headed_giant?: boolean };
    };
    test.skip(
      config.features?.two_headed_giant !== true,
      "this server does not offer Two-Headed Giant",
    );

    const adminToken = await adminLogin(request);
    const res = await request.post("/games", {
      data: { name: "Second seat 9322", two_headed_giant: true },
      headers: { Authorization: `Bearer ${adminToken}` },
    });
    expect(res.ok(), await res.text()).toBe(true);
    const meta = (await res.json()) as GameMeta;
    const invite = meta.invite_token!;

    let ben: JoinedPlayer | null = null;
    let team1: AdminClient | null = null;
    let team2: AdminClient | null = null;
    try {
      const ann = (await joinViaAPI(meta.id, invite, "Ann")).player_id;
      ben = await joinAsPlayer(browser, meta.id, invite, "Ben");
      const cara = (await joinViaAPI(meta.id, invite, "Cara")).player_id;
      const dan = (await joinViaAPI(meta.id, invite, "Dan")).player_id;
      for (const id of [ann, cara, dan]) {
        await uploadDeckAs(
          request,
          adminToken,
          meta.id,
          id,
          makeCommanderDeck(),
        );
      }
      const bears = `Commander:\n1 ${COMMANDER_NAME}\n\nMainboard:\n1 ${BEAR}\n98 ${LAND}\n`;
      await uploadDeckAs(request, adminToken, meta.id, ben.playerID, bears);
      await startGameAs(request, adminToken, meta.id);

      const benID = ben.playerID;
      const t1 = (team1 = await openAdminClient(
        adminToken,
        meta.id,
        ann,
        benID,
      ));
      const t2 = (team2 = await openAdminClient(
        adminToken,
        meta.id,
        cara,
        dan,
      ));
      const act = (id: string, type: string) =>
        (id === ann || id === benID ? t1 : t2).sendActionAsPlayer(id, type, {});
      const key = (v: SnapshotView) =>
        JSON.stringify([
          v.turn?.step,
          v.turn?.priority_holder,
          v.turn?.active_seat,
        ]);

      // passOthers plays the other three seats' passes until `done`. Ben's
      // own windows are left to his browser; a refusal is a stale read.
      const passOthers = async (
        done: (v: SnapshotView) => boolean,
        what: string,
      ) => {
        for (let i = 0; i < 160; i++) {
          const v = t1.snapshot();
          if (done(v)) return;
          const deciding = v.mulligans_open
            ? v.seats.find((s) => s.mulligan_turn === true)
            : v.seats.find(
                (s) => s.seat === v.turn?.priority_holder && s.id !== benID,
              );
          const before = key(v) + (deciding?.mulligan_turn ? deciding.id : "");
          if (deciding) {
            await act(
              deciding.id,
              v.mulligans_open ? "keep_hand" : "pass_priority",
            ).catch(() => undefined);
          }
          await t1
            .waitFor(
              (n) =>
                done(n) ||
                key(n) +
                  (n.seats.find((s) => s.mulligan_turn === true)?.id ?? "") !==
                  before,
              "the table moves on",
              3_000,
            )
            .catch(() => undefined);
        }
        throw new Error(`never reached: ${what}`);
      };
      const benHolds = (step: string) => (v: SnapshotView) =>
        v.mulligans_open !== true &&
        turnOf(v)?.active_team === 1 &&
        v.turn?.step === step &&
        v.turn?.priority_holder === 1;

      await passOthers(benHolds("precombat_main"), "Ben's main phase");

      // --- the main phase waits for him ------------------------------
      const page = ben.page;
      const dock = page.getByRole("region", { name: L.actions, exact: true });
      await expect(
        dock.getByRole("button", { name: /^End turn/ }),
      ).toBeVisible();
      // Both teammates' boards carry the turn bar.
      await expect(page.locator(".seat-turn")).toHaveCount(2);
      // Longer than the passes this is about, which took under half a second.
      await page.waitForTimeout(2_000);
      expect(benHolds("precombat_main")(t1.snapshot())).toBe(true);

      await adminMoveByName(t1, benID, BEAR, "library", "battlefield");
      await act(benID, "untap_all"); // clears summoning sickness
      const forests = (v: SnapshotView) =>
        v.battlefield.cards.filter(
          (c) => c.name === LAND && c.controller === benID,
        ).length;
      const hand = page.locator(`[aria-label="${L.yourHand}"]`);
      // The fan's last card is on top; its foot is under the window's edge.
      // The fan moves as it is hovered, so a click can miss: click again
      // until the land is down.
      await expect(async () => {
        if (forests(t1.snapshot()) === 0) {
          await hand
            .getByLabel(`${LAND}, playable land`)
            .last()
            .click({ position: { x: 40, y: 20 }, timeout: 2_000 });
        }
        await t1.waitFor(
          (v) => forests(v) === 1,
          "Ben's land on the battlefield",
          2_000,
        );
      }).toPass({ timeout: 20_000 });

      // --- and so does the attack ------------------------------------
      // With the land played he has nothing left to do here, so his browser
      // may pass for him before the click.
      await dock
        .getByRole("button", { name: /^Next/ })
        .click({ timeout: 2_000 })
        .catch(() => undefined);
      await passOthers(benHolds("declare_attackers"), "Ben's attack");
      const attack = dock.getByRole("group", { name: "declare attackers" });
      await expect(attack).toBeVisible();
      await attack.getByRole("button", { name: /Cara/ }).click();
      await t1.waitFor(
        (v) =>
          v.battlefield.cards.some(
            (c) =>
              c.name === BEAR &&
              (c as { attacking_target?: string }).attacking_target === cara,
          ),
        "Ben's bear attacking Cara",
      );

      // --- the hit lands on the other team -----------------------------
      const life = lifeOf(t1.snapshot(), cara);
      // Once the team's attack is declared, the active seat (Ann) gets
      // priority (ADR 0248 §7, #9438), so Ben's Next is disabled until she
      // passes. An untimed click waited on it for the whole test (#9962).
      // passOthers passes for Ann, and Ben's browser carries on from there.
      await dock
        .getByRole("button", { name: /^(Next|Done|Attack|Pass)/ })
        .first()
        .click({ timeout: 2_000 })
        .catch(() => undefined);
      await passOthers(benHolds("postcombat_main"), "Ben's second main phase");
      expect(lifeOf(t1.snapshot(), cara)).toBe(life - 2);

      // The log names the team's two players on the turn's lines.
      const heads = (
        t1.snapshot() as { log?: { kind: string; text: string }[] }
      ).log;
      expect(heads?.filter((e) => e.kind === "step").at(-1)?.text).toContain(
        "— Ann & Ben · ",
      );
    } finally {
      team1?.close();
      team2?.close();
      await closeAll(ben);
    }
  });
});
