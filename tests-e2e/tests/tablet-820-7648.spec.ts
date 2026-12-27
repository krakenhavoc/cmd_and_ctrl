import { expect, test, type WebSocketRoute } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { COMMANDER_NAME } from "./deck-fixture";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { adminMoveByName, findCardOnBattlefield, openAdminClient } from "./s19-helpers";

// #7648: the narrowest table we support, a tablet held upright (820px)
// with three opponents.
//
//   - The attention strip is narrower there than any message in it, so the
//     opening-hands roll-call spilled out of its box and over the board.
//   - An opponent with an enchantment, an artifact and lands had the first
//     one cut off at their panel's edge.
//   - The labels of those three groups sat at different heights.
//
// #8950: at every supported width, four seats leave the strip narrower than
// a "fetched" or "revealed" notice, which stood one word to a line.

const NAMED = ["Sol Ring", "Rhystic Study"];
const DECK =
  ["Commander:", `1 ${COMMANDER_NAME}`, "", "Mainboard:", ...NAMED.map((n) => `1 ${n}`), "97 Plains"].join(
    "\n",
  ) + "\n";

test("four seats, from 820px: messages keep their text, and no back-row card is cut off", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const players: JoinedPlayer[] = [];
  try {
    const adminToken = await adminLogin(request);
    const game = await createGame(request, adminToken, `Tablet 7648 ${Date.now()}`);
    if (!game.invite_token) throw new Error("invite token missing");
    for (let i = 0; i < 4; i++) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token, `Seat ${i + 1}`, undefined, {
          viewport: { width: 820, height: 1180 },
        }),
      );
    }
    for (const p of players) await uploadDeckAs(request, adminToken, game.id, p.playerID, DECK);
    await startGameAs(request, adminToken, game.id);

    const { page } = players[0];
    const banner = page.getByLabel(L.openingHandDecisions, { exact: true });
    await expect(banner).toBeVisible({ timeout: 30_000 });
    const spill = await banner.evaluate((el) => {
      const b = el.getBoundingClientRect();
      const kids = [...el.querySelectorAll("*")].map((k) => k.getBoundingClientRect());
      return {
        past: Math.max(...kids.map((k) => k.right - b.right)),
        page: b.right - document.documentElement.clientWidth,
        // #4537: it stays up, so it covers nobody's name.
        names: [...document.querySelectorAll(".panel .identity .name-line")]
          .filter((n) => {
            const r = n.getBoundingClientRect();
            return r.left < b.right && b.left < r.right && r.top < b.bottom && b.top < r.bottom;
          })
          .map((n) => (n.textContent ?? "").trim()),
      };
    });
    expect.soft(spill.past, "the roll-call stays inside its box").toBeLessThanOrEqual(1);
    expect.soft(spill.page, "and on the page").toBeLessThanOrEqual(0);
    expect.soft(spill.names, "and covers nobody's name").toEqual([]);

    const admins = await Promise.all(
      players.map((p) => openAdminClient(adminToken, game.id, p.playerID, p.playerID)),
    );
    try {
      // Hands are kept in turn order, each by its own seat.
      for (let kept = 0; kept < players.length; kept++) {
        const v = await admins[0].waitFor(
          (s) => s.mulligans_open !== true || s.seats.some((q) => q.mulligan_turn === true),
          "a seat to decide",
        );
        const who = v.seats.find((q) => q.mulligan_turn === true);
        if (!who) break;
        const seat = players.findIndex((p) => p.playerID === who.id);
        await admins[seat].sendActionAsPlayer(who.id, "keep_hand", {});
        await admins[0].waitFor(
          (s) => s.seats.find((q) => q.mulligan_turn === true)?.id !== who.id,
          "the next seat",
        );
      }
      await admins[0].waitFor((v) => v.state === "active", "game state active");
      for (const [i, p] of players.entries()) {
        for (const name of [...NAMED, "Plains"]) {
          await adminMoveByName(admins[i], p.playerID, name, "library", "battlefield");
        }
        await admins[i].waitFor(
          (v) => NAMED.every((n) => findCardOnBattlefield(v, n)),
          `seat ${i + 1}'s board is out`,
        );
      }
    } finally {
      admins.forEach((a) => a.close());
    }

    const cards = page.locator(".panel.opponent .grid-middle .card[data-instance-id]");
    await expect(cards).toHaveCount(9, { timeout: 30_000 });
    // Polled, because the rows settle a frame or two after the cards arrive.
    await expect
      .poll(
        () =>
          cards.evaluateAll((els) =>
            Math.max(
              ...els.map((el) => {
                const c = el.getBoundingClientRect();
                const m = el.closest(".grid-middle")!.getBoundingClientRect();
                return Math.max(m.left - c.left, c.right - m.right);
              }),
            ),
          ),
        { message: "a back-row card runs past its panel" },
      )
      .toBeLessThanOrEqual(1);

    // The lands' cards are smaller than their neighbours' here, but the
    // labels over them share a line, below the avatar and its life total.
    const labels = await page.locator(".panel.opponent").evaluateAll((panels) =>
      panels.map((p) => {
        const tops = [...p.querySelectorAll(".grid-middle .row-label")].map(
          (l) => l.getBoundingClientRect().top,
        );
        const seat = p.querySelector("[data-seat-identity]")!;
        const foot = Math.max(
          ...[seat, ...seat.querySelectorAll("*")].map((e) => e.getBoundingClientRect().bottom),
        );
        return {
          count: tops.length,
          spread: Math.max(...tops) - Math.min(...tops),
          clear: Math.min(...tops) - foot,
        };
      }),
    );
    for (const [i, l] of labels.entries()) {
      expect(l.count, `opponent ${i + 1}: labels in the back row`).toBe(3);
      expect.soft(l.spread, `opponent ${i + 1}: labels share a line`).toBeLessThanOrEqual(1);
      expect.soft(l.clear, `opponent ${i + 1}: labels are below the avatar`).toBeGreaterThanOrEqual(0);
    }

    // #8950. The notices are put into a copy of the server's last frame, so the
    // text and the number of cards are the same on every run.
    type Frame = { kind: string; payload?: { game?: { reveals?: unknown[] } } };
    let socket: WebSocketRoute | null = null;
    let latest: Frame | null = null;
    await page.routeWebSocket(/\/ws/, (ws) => {
      const server = ws.connectToServer();
      ws.onMessage((m) => server.send(m));
      server.onMessage((m) => {
        const frame = typeof m === "string" ? (JSON.parse(m) as Frame) : null;
        if (frame?.kind === "snapshot" && frame.payload?.game) {
          socket = ws;
          latest = frame;
        }
        ws.send(m);
      });
    });
    await page.reload();
    const strip = page.getByRole("region", { name: L.attention, exact: true });
    await expect(strip).toBeAttached({ timeout: 30_000 });
    await expect.poll(() => latest !== null).toBe(true);

    const notices = [
      {
        verb: "fetched",
        source: "Marsh Flats",
        reason: "Fetchland — choose a land to put onto the battlefield",
        to: "battlefield",
        count: 1,
      },
      {
        verb: "revealed",
        source: "Fact or Fiction",
        reason: "Fact or Fiction — the top five cards",
        to: undefined,
        count: 5,
      },
    ];
    let seq = 1_000_000;
    for (const size of [
      { width: 820, height: 1180 },
      { width: 1180, height: 820 },
      { width: 1366, height: 768 },
      { width: 1440, height: 900 },
    ]) {
      await page.setViewportSize(size);
      for (const n of notices) {
        const at = `${n.verb} at ${size.width}px`;
        const frame = structuredClone(latest!) as Frame;
        frame.payload!.game!.reveals = [
          {
            seq: ++seq,
            seat: 1,
            source: n.source,
            reason: n.reason,
            from: "library",
            to: n.to,
            cards: Array.from({ length: n.count }, () => ({ name: "Plains" })),
          },
        ];
        socket!.send(JSON.stringify(frame));
        const notice = strip.getByRole("status").filter({ hasText: n.reason });
        await expect(notice, at).toBeVisible();
        const got = await notice.evaluate((el) => {
          const box = el.getBoundingClientRect();
          const text = el.querySelector(".text")!.getBoundingClientRect();
          const close = el.querySelector("button")!.getBoundingClientRect();
          const cards = [...el.querySelectorAll(".reveal-card")].map((c) =>
            c.getBoundingClientRect(),
          );
          const parts = [text, close, ...cards];
          return {
            text: text.width,
            height: box.height,
            page: box.right - document.documentElement.clientWidth,
            past: Math.max(
              ...parts.map((r) => Math.max(r.right - box.right, r.bottom - box.bottom)),
            ),
            cards: cards.map((r) => Math.round(r.width)),
            under: [text, ...cards].filter(
              (r) =>
                r.left < close.right &&
                close.left < r.right &&
                r.top < close.bottom &&
                close.top < r.bottom,
            ).length,
          };
        });
        expect.soft(got.text, `${at}: the text has a readable width`).toBeGreaterThanOrEqual(139);
        expect.soft(got.height, `${at}: the notice is short`).toBeLessThanOrEqual(170);
        expect.soft(got.past, `${at}: everything is inside the box`).toBeLessThanOrEqual(0);
        expect.soft(got.page, `${at}: the box is on the page`).toBeLessThanOrEqual(0);
        expect.soft(got.cards, `${at}: the cards keep their size`).toEqual(Array(n.count).fill(34));
        expect.soft(got.under, `${at}: nothing is under the close button`).toBe(0);
        await notice.getByRole("button", { name: "dismiss", exact: true }).click();
        await expect(notice, `${at}: dismissed`).toHaveCount(0);
      }
    }
  } finally {
    await closeAll(...players);
  }
});
