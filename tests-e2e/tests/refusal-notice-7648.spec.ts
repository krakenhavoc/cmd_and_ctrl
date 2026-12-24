import { expect, test, type WebSocketRoute } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { setupS19Game } from "./s19-helpers";

// #7648: the attention strip's "rejected" notice.
//
//   - A pass the client sent by itself can be refused when the table moved
//     first. The player did nothing, so they are told nothing.
//   - Any other refusal is shown, in words for a player, and stays readable
//     when the strip is narrower than the notice.
//
// The refusals are the server's own message, answered from a socket route:
// the race that causes them can't be staged on demand.

const REFUSAL =
  "waiting on an unanswered prompt — Invasion of Ikoria — choose an opponent to protect it" +
  " (choose_protector) [af9a3658-efd6-453d-829c-27ab81441f38]";

function refuse(ws: WebSocketRoute, id: string): void {
  ws.send(
    JSON.stringify({ v: 0, id, kind: "error", payload: { code: "bad_request", message: REFUSAL } }),
  );
}

test("a refused automatic pass is silent, and any other refusal is readable", async ({
  browser,
  request,
}) => {
  test.slow();
  // Default gameplay, so the seat without the turn passes by itself.
  const game = await setupS19Game(browser, request, {
    casterGameplay: {},
    opponentGameplay: {},
    viewport: { width: 820, height: 1180 },
  });
  try {
    const { admin, caster, opponent } = game;
    const view = admin.snapshot();
    const activeID = view.seats[view.turn!.active_seat].id;
    const waiting = [caster, opponent].find((p) => p.playerID !== activeID)!;
    const { page } = waiting;

    let socket: WebSocketRoute | null = null;
    let refused = 0;
    await page.routeWebSocket(/\/ws/, (ws) => {
      const server = ws.connectToServer();
      if (ws.url().includes("game")) socket = ws;
      server.onMessage((m) => ws.send(m));
      ws.onMessage((m) => {
        if (typeof m === "string") {
          const frame = JSON.parse(m) as { id: string; payload?: { type?: string } };
          if (frame.payload?.type === "pass_priority") {
            refused += 1;
            refuse(ws, frame.id);
            return;
          }
        }
        server.send(m);
      });
    });
    await page.reload();
    const strip = page.getByRole("region", { name: L.attention, exact: true });
    await expect(strip).toBeAttached({ timeout: 30_000 });

    // The active seat passes, and the waiting seat's client answers alone.
    await admin.sendActionAsPlayer(activeID, "pass_priority", {});
    await expect.poll(() => refused, { timeout: 15_000 }).toBeGreaterThanOrEqual(1);
    const notice = strip.getByRole("alert").filter({ hasText: "rejected" });
    await page.waitForTimeout(500);
    // Counted once: a retrying assertion would wait for the notice to time out.
    expect(await notice.count(), "a refused automatic pass says nothing").toBe(0);

    // The same message for a frame the client did not pass with.
    refuse(socket!, "some-other-frame");
    await expect(notice).toContainText(
      "The table is waiting on a choice first: Invasion of Ikoria — choose an opponent to protect it",
    );
    await expect(notice).not.toContainText("choose_protector");
    const box = (await notice.boundingBox())!;
    expect(box.width, "the notice keeps a readable width").toBeGreaterThanOrEqual(279);
    expect(box.x + box.width, "and stays on the page").toBeLessThanOrEqual(820);
  } finally {
    await game.shutdown();
  }
});
