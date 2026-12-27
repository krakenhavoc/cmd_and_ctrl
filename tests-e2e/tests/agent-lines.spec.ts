import { expect, test, type Browser, type Locator } from "@playwright/test";
import { adminLogin, createGame } from "./lobby-api";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import { SERVER_WS_ORIGIN } from "./env";

// Lines an AI agent's seat sends to the table. A program writes them, so
// they can be 1000 characters without a space, come many at once, or
// share a frame id. None of that may break the board or cover it.
//
// The table is not started, so this needs no deck and no card data.

/** Seats an agent through the API and returns a way to send its lines. */
async function seatAgent(
  gameID: string,
  invite: string,
): Promise<{ say: (text: string, id?: string) => void; close: () => void }> {
  const res = await fetch(`${SERVER_WS_ORIGIN.replace("ws", "http")}/games/${gameID}/join`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ invite_token: invite, name: "Robo", agent: { client: "claude-code" } }),
  });
  expect(res.ok).toBeTruthy();
  const { token, player_id } = (await res.json()) as { token: string; player_id: string };
  const ws = new WebSocket(
    `${SERVER_WS_ORIGIN}/ws?game=${gameID}&token=${encodeURIComponent(token)}&player=${player_id}`,
  );
  await new Promise<void>((resolve, reject) => {
    ws.onopen = () => resolve();
    ws.onerror = () => reject(new Error("the agent's socket did not open"));
  });
  return {
    say: (text, id = "") => ws.send(JSON.stringify({ v: 0, kind: "chat", id, payload: { text } })),
    close: () => ws.close(),
  };
}

const box = async (l: Locator) => (await l.boundingBox())!;

for (const [name, viewport] of [
  ["a laptop", { width: 1440, height: 900 }],
  ["a phone", { width: 390, height: 844 }],
] as const) {
  test(`an agent's lines stay in their boxes and off most of the board on ${name}`, async ({
    browser,
    request,
  }: {
    browser: Browser;
    request: Parameters<typeof adminLogin>[0];
  }) => {
    const game = await createGame(request, await adminLogin(request), `Lines ${Date.now()}`);
    let ann: JoinedPlayer | undefined;
    let agent: Awaited<ReturnType<typeof seatAgent>> | undefined;
    try {
      ann = await joinAsPlayer(browser, game.id, game.invite_token!, "Ann", undefined, {
        viewport,
      });
      agent = await seatAgent(game.id, game.invite_token!);
      const lines = ann.page.locator(".agent-line");
      // A line sent before this page is connected would never reach it.
      await expect(ann.page.locator(".board").getByText("Robo").first()).toBeVisible();

      // The second line reuses the first one's id.
      agent.say("x".repeat(1000), "1");
      agent.say("lorem ipsum dolor ".repeat(55), "1");
      agent.say("sit amet consectetur ".repeat(45));
      await expect(lines).toHaveCount(3);
      await expect(ann.page.getByText("The board stopped drawing")).toHaveCount(0);

      let total = 0;
      for (const line of await lines.all()) {
        const outer = await box(line);
        const text = await box(line.locator(".text"));
        total += outer.height;
        expect(text.y).toBeGreaterThanOrEqual(outer.y);
        expect(text.y + text.height).toBeLessThanOrEqual(outer.y + outer.height);
        expect(await line.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0);
        // The rest of a long line is reached by scrolling it.
        expect(
          await line.locator(".text").evaluate((el) => el.scrollHeight - el.clientHeight),
        ).toBeGreaterThan(0);
      }
      expect(total).toBeLessThan(viewport.height * 0.45);
    } finally {
      agent?.close();
      await closeAll(ann);
    }
  });
}
