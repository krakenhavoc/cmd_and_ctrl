import { expect, test } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import {
  adminLogin,
  getGameAs,
  joinViaAPI,
  startGameAs,
  uploadDeckAs,
  type GameMeta,
} from "./lobby-api";
import { makeCommanderDeck } from "./deck-fixture";
import { CLIENT_ORIGIN } from "./env";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  openAdminClient,
  type AdminClient,
  type SnapshotView,
} from "./s19-helpers";

// #8521, ADR 0248: a Two-Headed Giant table, end to end. A table made
// with the option on, four seats, the host swapping two of them so a
// different pair are teammates, then a game whose command bar shows
// each team's shared life once (CR 810.4), where a life change to one
// teammate is the whole team's (CR 810.9a), and whose turn rotates by
// team (CR 805.4a), the readout and the turn line marking the active
// team.
//
// The option is offered only where the server offers it
// (`twoHeadedGiantOffered`, GET /config `features.two_headed_giant`):
// against a server that does not, the spec skips rather than fails.

// The view fields the walk reads that SnapshotView does not declare.
interface TeamView extends SnapshotView {
  teams?: { team: number; players: string[]; life: number; poison?: number }[];
  turn?: SnapshotView["turn"] & { active_team?: number };
}
const teamed = (v: SnapshotView): TeamView => v as TeamView;

interface Seats {
  view: AdminClient;
  act: (
    playerID: string,
    type: string,
    params?: Record<string, unknown>,
  ) => Promise<unknown>;
}

async function keepAll(t: Seats): Promise<void> {
  for (let i = 0; i < 16; i++) {
    const v = await t.view.waitFor(
      (s) =>
        s.mulligans_open !== true ||
        s.seats.some((p) => p.mulligan_turn === true),
      "a seat to decide on its opening hand",
      10_000,
    );
    if (v.mulligans_open !== true) return;
    const who = v.seats.find((p) => p.mulligan_turn === true)!;
    await t.act(who.id, "keep_hand");
    await t.view.waitFor(
      (s) =>
        s.mulligans_open !== true ||
        s.seats.find((p) => p.mulligan_turn === true)?.id !== who.id,
      "the next seat to decide",
      10_000,
    );
  }
  throw new Error("the opening hands were not all kept");
}

// passToTeam passes every priority window, and ends each main phase of
// the other team, until `team` is the active team. The admin may act
// for any seat; a refusal is a stale read, so read again.
async function passToTeam(seats: Seats, team: number): Promise<TeamView> {
  for (let i = 0; i < 120; i++) {
    const v = teamed(seats.view.snapshot());
    const t = v.turn;
    if (t?.active_team === team) return v;
    const holder = v.seats.find((s) => s.seat === t?.priority_holder);
    const before = JSON.stringify([
      t?.active_seat,
      t?.step,
      t?.priority_holder,
    ]);
    if (holder) {
      const type =
        holder.seat === t?.active_seat &&
        t?.step === "precombat_main" &&
        (v.stack_items ?? []).length === 0
          ? "pass_turn"
          : "pass_priority";
      await seats.act(holder.id, type).catch(() => undefined);
    }
    await seats.view
      .waitFor(
        (nv) =>
          JSON.stringify([
            nv.turn?.active_seat,
            nv.turn?.step,
            nv.turn?.priority_holder,
          ]) !== before,
        "the turn moves on",
        5_000,
      )
      .catch(() => undefined);
  }
  throw new Error(`team ${team} never became the active team`);
}

test.describe("Two-Headed Giant table (#8521)", () => {
  test.setTimeout(180_000);

  test("create a Two-Headed Giant table, arrange the teams and play it", async ({
    browser,
    request,
    playwright,
  }) => {
    const config = await request.get("/config");
    const offered =
      ((await config.json()) as { features?: { two_headed_giant?: boolean } })
        .features?.two_headed_giant === true;
    test.skip(!offered, "this server does not offer Two-Headed Giant");

    const adminToken = await adminLogin(request);
    const auth = { Authorization: `Bearer ${adminToken}` };
    const res = await request.post("/games", {
      data: { name: "Two-Headed Giant 8521", two_headed_giant: true },
      headers: auth,
    });
    expect(res.ok(), await res.text()).toBe(true);
    const meta = (await res.json()) as GameMeta;
    const invite = meta.invite_token!;

    let alice: JoinedPlayer | null = null;
    let admin: AdminClient | null = null;
    let admin2: AdminClient | null = null;
    try {
      alice = await joinAsPlayer(browser, meta.id, invite, "Alice");
      const others: { player_id: string }[] = [];
      for (const name of ["Bob", "Carol", "Dave"]) {
        // A context of its own: the join's session cookie would
        // otherwise outrank the admin's bearer token on `request`.
        const ctx = await playwright.request.newContext({
          baseURL: CLIENT_ORIGIN,
        });
        others.push(await joinViaAPI(meta.id, invite, name));
        await ctx.dispose();
      }
      const [bob, carol, dave] = others.map((o) => o.player_id);
      const deck = makeCommanderDeck();
      for (const id of [alice.playerID, bob, carol, dave]) {
        await uploadDeckAs(request, adminToken, meta.id, id, deck);
      }
      const settings = await request.get(`/games/${meta.id}/settings`, {
        headers: auth,
      });
      expect(
        (
          (await settings.json()) as {
            settings: { two_headed_giant?: boolean };
          }
        ).settings.two_headed_giant,
      ).toBe(true);

      // The host swaps Bob (seat 2) and Carol (seat 3): the first two
      // seats are team 1, so Alice and Carol are now teammates.
      const swap = await request.post(`/games/${meta.id}/seats/swap`, {
        data: { a: bob, b: carol },
        headers: auth,
      });
      expect(swap.ok(), await swap.text()).toBe(true);
      const arranged = await getGameAs(request, adminToken, meta.id);
      const seatOf = (id: string) =>
        arranged.players.find((p) => p.player_id === id)!.seat;
      expect([
        seatOf(alice.playerID),
        seatOf(carol),
        seatOf(bob),
        seatOf(dave),
      ]).toEqual([0, 1, 2, 3]);

      await startGameAs(request, adminToken, meta.id);
      admin = await openAdminClient(adminToken, meta.id, alice.playerID, carol);
      admin2 = await openAdminClient(adminToken, meta.id, bob, dave);
      const first2 = new Set([alice.playerID, carol]);
      const a1 = admin;
      const a2 = admin2;
      const seats: Seats = {
        view: a1,
        act: (id, type, params = {}) =>
          (first2.has(id) ? a1 : a2).sendActionAsPlayer(id, type, params),
      };
      await keepAll(seats);
      const page = alice.page;

      // One shared life per team in the command bar (CR 810.4).
      const started = teamed(
        await admin.waitFor(
          (v) => (teamed(v).teams?.length ?? 0) === 2,
          "the two teams on the view",
          15_000,
        ),
      );
      const team1 = started.teams!.find((t) => t.team === 1)!;
      expect(team1.players).toEqual([alice.playerID, carol]);
      const readout = page.getByRole("group", {
        name: L.teamLife,
        exact: true,
      });
      await expect(readout).toBeVisible();
      const entry = (n: number) => readout.locator(`[data-team="${n}"]`);
      // #10194: Alice's own team reads "Your team" and comes first, as
      // on the board's plates.
      await expect(entry(1)).toContainText(L.yourTeam);
      await expect(entry(1)).toContainText(String(team1.life));
      await expect(entry(2)).toContainText(L.teamName(2));
      await expect(readout.locator("[data-team]").first()).toHaveAttribute(
        "data-team",
        "1",
      );

      // #9950: each team sits together (CR 810.3): Carol, Alice's
      // teammate, beside her in the bottom row, Bob and Dave across.
      const slot = (pos: string) =>
        page.locator(`.board .slot[data-pos="${pos}"]`);
      await expect(slot("next")).toHaveAttribute("data-team", "1");
      await expect(slot("across")).toHaveAttribute("data-team", "2");
      await expect(slot("across_next")).toHaveAttribute("data-team", "2");
      // One plate per team on the board: "Your team" for Alice's, each
      // with its shared life said once, and no seat repeating it.
      const plate = (n: number) =>
        page.getByRole("group", { name: L.teamPlate(n), exact: true });
      await expect(plate(1)).toContainText(L.yourTeam);
      await expect(plate(1)).toContainText(String(team1.life));
      await expect(plate(2)).toContainText(L.teamName(2));
      await expect(page.locator(".board .life-chip")).toHaveCount(0);
      await expect(
        slot("next").locator(".tag.team", { hasText: L.yourTeam }),
      ).toBeVisible();

      // A life change to Carol is her team's (CR 810.9a): Alice's life
      // and the team's readout both move with it.
      await seats.act(carol, "change_life", { delta: -5 });
      const hurt = teamed(
        await admin.waitFor(
          (v) =>
            teamed(v).teams?.find((t) => t.team === 1)?.life === team1.life - 5,
          "team 1's shared life to drop",
          10_000,
        ),
      );
      const aliceSeat = hurt.seats.find((s) => s.id === alice!.playerID) as
        | { life?: number }
        | undefined;
      expect(aliceSeat?.life).toBe(team1.life - 5);
      await expect(entry(1)).toContainText(String(team1.life - 5));
      await expect(plate(1)).toContainText(String(team1.life - 5));

      // The turn is the active team's (CR 805.4a): the readout and the
      // turn line mark it, and passing hands it to the other team.
      const firstTeam = started.turn!.active_team!;
      expect([1, 2]).toContain(firstTeam);
      await expect(entry(firstTeam)).toHaveAttribute("aria-current", "true");
      const turnLine = page.locator(".phase-display .active-team").first();
      await expect(turnLine).toHaveText(L.teamName(firstTeam));
      const otherTeam = firstTeam === 1 ? 2 : 1;
      await passToTeam(seats, otherTeam);
      await expect(entry(otherTeam)).toHaveAttribute("aria-current", "true");
      await expect(entry(firstTeam)).not.toHaveAttribute(
        "aria-current",
        "true",
      );
      await expect(turnLine).toHaveText(L.teamName(otherTeam));
      // And back: turns alternate by team, not by seat.
      await passToTeam(seats, firstTeam);
      await expect(entry(firstTeam)).toHaveAttribute("aria-current", "true");
    } finally {
      admin?.close();
      admin2?.close();
      await closeAll(alice);
    }
  });
});
