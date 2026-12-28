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
  openAdminClient,
  type AdminClient,
  type SnapshotView,
} from "./s19-helpers";

// #9339, ADR 0248 §7: one shared team turn played from both teammates'
// browsers (CR 805.4a, 805.10b). Each has a creature. The page sends a
// player's whole attack in one declare_attackers, which used to end the
// team's declaration, so once the first player had attacked their teammate
// was offered no attack.
//
// Ann and Ben are a team, each in a browser on default settings. Cara and
// Dan pass everything over the admin socket.

const BEAR = "Grizzly Bears";
const LAND = "Forest";

type Turn = SnapshotView["turn"] & { active_team?: number };
type Attacker = SnapshotView["battlefield"]["cards"][number] & {
  attacking_target?: string;
};
type Logged = SnapshotView & { log?: { kind: string; text: string }[] };

test.describe("a shared team turn from both seats (#9339)", () => {
  test.setTimeout(180_000);

  test("both teammates attack in one combat", async ({ browser, request }) => {
    const config = (await (await request.get("/config")).json()) as {
      features?: { two_headed_giant?: boolean };
    };
    test.skip(
      config.features?.two_headed_giant !== true,
      "this server does not offer Two-Headed Giant",
    );

    const adminToken = await adminLogin(request);
    const res = await request.post("/games", {
      data: { name: "Team turn 9339", two_headed_giant: true },
      headers: { Authorization: `Bearer ${adminToken}` },
    });
    expect(res.ok(), await res.text()).toBe(true);
    const meta = (await res.json()) as GameMeta;
    const invite = meta.invite_token!;

    let ann: JoinedPlayer | null = null;
    let ben: JoinedPlayer | null = null;
    let team1: AdminClient | null = null;
    let team2: AdminClient | null = null;
    try {
      ann = await joinAsPlayer(browser, meta.id, invite, "Ann");
      ben = await joinAsPlayer(browser, meta.id, invite, "Ben");
      const [annID, benID] = [ann.playerID, ben.playerID];
      const cara = (await joinViaAPI(meta.id, invite, "Cara")).player_id;
      const dan = (await joinViaAPI(meta.id, invite, "Dan")).player_id;
      const deck = `Commander:\n1 ${COMMANDER_NAME}\n\nMainboard:\n1 ${BEAR}\n98 ${LAND}\n`;
      for (const id of [annID, benID, cara, dan]) {
        await uploadDeckAs(request, adminToken, meta.id, id, deck);
      }
      await startGameAs(request, adminToken, meta.id);
      const t1 = (team1 = await openAdminClient(
        adminToken,
        meta.id,
        annID,
        benID,
      ));
      const t2 = (team2 = await openAdminClient(
        adminToken,
        meta.id,
        cara,
        dan,
      ));
      const act = (id: string, type: string) =>
        (id === annID || id === benID ? t1 : t2).sendActionAsPlayer(
          id,
          type,
          {},
        );
      const key = (v: SnapshotView) =>
        JSON.stringify([
          v.turn?.step,
          v.turn?.priority_holder,
          v.turn?.active_seat,
          v.seats.find((s) => s.mulligan_turn === true)?.id,
        ]);
      const holds = (seat: number, step: string) => (v: SnapshotView) =>
        v.mulligans_open !== true &&
        (v.turn as Turn)?.active_team === 1 &&
        v.turn?.step === step &&
        v.turn?.priority_holder === seat;

      // passUntil passes for every seat, except in the windows `done` names;
      // a refusal is a stale read.
      const passUntil = async (
        done: (v: SnapshotView) => boolean,
        what: string,
      ) => {
        for (let i = 0; i < 160; i++) {
          const v = t1.snapshot();
          if (done(v)) return;
          const who = v.mulligans_open
            ? v.seats.find((s) => s.mulligan_turn === true)
            : v.seats.find((s) => s.seat === v.turn?.priority_holder);
          const before = key(v);
          if (who) {
            await act(
              who.id,
              v.mulligans_open ? "keep_hand" : "pass_priority",
            ).catch(() => undefined);
          }
          await t1
            .waitFor(
              (n) => done(n) || key(n) !== before,
              "the table moves on",
              3_000,
            )
            .catch(() => undefined);
        }
        throw new Error(`never reached: ${what}`);
      };
      const attackers = (v: SnapshotView) =>
        (v.battlefield.cards as Attacker[]).filter((c) => c.attacking_target);
      const attackLines = (v: SnapshotView) =>
        ((v as Logged).log ?? []).filter((e) => e.kind === "attack").length;

      await passUntil(holds(0, "precombat_main"), "Ann's main phase");
      for (const id of [annID, benID]) {
        await adminMoveByName(t1, id, BEAR, "library", "battlefield");
        await act(id, "untap_all"); // clears summoning sickness
      }
      await passUntil(holds(0, "declare_attackers"), "Ann's attack");

      // --- Ann attacks, and her pass hands the attack to Ben ----------
      const attackWith = async (p: JoinedPlayer, target: RegExp) => {
        const dock = p.page.getByRole("region", {
          name: L.actions,
          exact: true,
        });
        const row = dock.getByRole("group", { name: "declare attackers" });
        await expect(row).toBeVisible();
        await row.getByRole("button", { name: target }).click();
        return dock;
      };
      const annsDock = await attackWith(ann, /Cara/);
      await t1.waitFor((v) => attackers(v).length === 1, "Ann's bear attacks");
      if (holds(0, "declare_attackers")(t1.snapshot())) {
        await annsDock
          .getByRole("button", { name: /^(Next|Done|Attack|Pass)/ })
          .first()
          .click();
      }
      await t1.waitFor(holds(1, "declare_attackers"), "Ben's turn to declare");
      // One combined attack: nothing is announced while Ben may still join.
      expect(attackLines(t1.snapshot())).toBe(0);

      // --- Ben joins it ----------------------------------------------
      await attackWith(ben, /Dan/);
      const both = await t1.waitFor(
        (v) => attackers(v).length === 2 && attackLines(v) > 0,
        "both bears attacking, and announced",
      );
      expect(
        attackers(both)
          .map((c) => c.attacking_target)
          .sort(),
      ).toEqual([cara, dan].sort());

      // --- and both hits land on the other team's shared life ----------
      const life = (v: SnapshotView) =>
        (v.seats.find((s) => s.id === cara) as { life?: number }).life ?? NaN;
      const before = life(both);
      await passUntil(
        (v) => v.turn?.step === "postcombat_main",
        "the second main phase",
      );
      expect(life(t1.snapshot())).toBe(before - 4);
    } finally {
      team1?.close();
      team2?.close();
      await closeAll(ann, ben);
    }
  });
});
