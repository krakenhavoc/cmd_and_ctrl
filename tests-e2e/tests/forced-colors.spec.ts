import { expect, test, type Locator } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { adminLogin, createGame, startGameAs, uploadDeckAs } from "./lobby-api";
import { COMMANDER_NAME } from "./deck-fixture";
import { closeAll, joinAsPlayer, type JoinedPlayer } from "./players";
import {
  adminMoveByName,
  openAdminClient,
  seedHandWithCard,
  type AdminClient,
} from "./s19-helpers";

// Windows high contrast (forced colours) drops backgrounds and shadows, so
// a state drawn only with those vanishes (DESIGN.md §8). Chromium's
// emulation stands in for the real thing here.

const BEAR = "Grizzly Bears";
const BOLT = "Lightning Bolt";
const COUNTER = "Counterspell";
const DECK =
  ["Commander:", `1 ${COMMANDER_NAME}`, "", "Mainboard:"].join("\n") +
  `\n1 ${BEAR}\n1 Runeclaw Bear\n1 ${BOLT}\n1 ${COUNTER}\n2 Island\n93 Mountain\n`;
const SETTINGS = {
  __version: 27,
  gameplay: { passMode: "manual" },
  help: { tipsOff: true },
};

/** The line a card's state is drawn with inside its frame, or "none". */
const stateLine = (card: Locator) =>
  card.evaluate((el) => {
    const c = getComputedStyle(el, "::after");
    return c.content === "none" || c.borderTopWidth === "0px" ? "none" : c.borderTopStyle;
  });
/** Darkest to lightest inside a control, `x` and `y` pixels from its edge. */
const contrast = async (el: Locator, x: number, y: number) =>
  el.page().evaluate(
    async ([src, x, y]) => {
      const img = new Image();
      img.src = src as string;
      await img.decode();
      const g = document.createElement("canvas").getContext("2d")!;
      g.canvas.width = img.width;
      g.drawImage(img, 0, 0);
      const [dx, dy] = [x as number, y as number];
      const { data } = g.getImageData(dx, dy, img.width - 2 * dx, img.height - 2 * dy);
      const red = [...data].filter((_, i) => i % 4 === 0);
      return Math.max(...red) - Math.min(...red);
    },
    [`data:image/png;base64,${(await el.screenshot()).toString("base64")}`, x, y],
  );
const outline = (el: Locator) => el.evaluate((e) => getComputedStyle(e).outlineStyle);

test("a card's and a seat's state is a line of its own at the table", async ({
  browser,
  request,
}) => {
  test.setTimeout(120_000);
  const players: JoinedPlayer[] = [];
  let admins: AdminClient[] = [];
  try {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Forced colours ${Date.now()}`);
    for (const name of ["Ana", "Bo"]) {
      players.push(
        await joinAsPlayer(browser, game.id, game.invite_token!, name, SETTINGS, {
          viewport: { width: 1440, height: 900 },
          forcedColors: "active",
        }),
      );
    }
    for (const p of players) await uploadDeckAs(request, token, game.id, p.playerID, DECK);
    const me = (await startGameAs(request, token, game.id)).starting_seat ?? 0;
    admins = await Promise.all(
      players.map((p) => openAdminClient(token, game.id, p.playerID, p.playerID)),
    );
    const [a, b] = [admins[me], admins[1 - me]];
    const [mine, theirs] = [players[me], players[1 - me]];
    const passTo = (step: string) =>
      expect(async () => {
        const v = a.snapshot();
        if (v.turn?.step === step) return;
        const who = v.seats[v.turn?.priority_holder ?? -1]?.id;
        if (who) await (who === mine.playerID ? a : b).sendActionAsPlayer(who, "pass_priority", {});
        expect(a.snapshot().turn?.step).toBe(step);
      }).toPass({ timeout: 40_000, intervals: [100] });
    const toBoard = async (c: AdminClient, id: string, name: string) => {
      const hand = c.snapshot().seats.find((s) => s.id === id)!.hand.cards;
      const from = hand.some((x) => x.name === name) ? "hand" : "library";
      await adminMoveByName(c, id, name, from, "battlefield");
    };

    for (let kept = 0; kept < players.length; kept++) {
      const v = await a.waitFor((s) => s.seats.some((q) => q.mulligan_turn), "a seat to decide");
      const who = v.seats.find((q) => q.mulligan_turn)!.id;
      await (who === mine.playerID ? a : b).sendActionAsPlayer(who, "keep_hand", {});
      await a.waitFor((s) => s.seats.find((q) => q.mulligan_turn)?.id !== who, "the next seat");
    }
    await passTo("precombat_main");
    await toBoard(a, mine.playerID, "Mountain");
    await toBoard(a, mine.playerID, BEAR);
    await toBoard(a, mine.playerID, "Runeclaw Bear");
    await toBoard(b, theirs.playerID, BEAR);
    await toBoard(b, theirs.playerID, "Island");
    await toBoard(b, theirs.playerID, "Island");
    await a.sendActionAsPlayer(mine.playerID, "untap_all", {});
    const counter = await seedHandWithCard(b, theirs.playerID, COUNTER);
    const bolt = await seedHandWithCard(a, mine.playerID, BOLT);

    // Whose priority it is.
    const seat = (who: JoinedPlayer) =>
      mine.page.locator(`.identity .avatar-wrap[data-seat-id="${who.playerID}"]`).first();
    await expect.poll(() => outline(seat(mine))).toBe("double");
    expect(await outline(seat(theirs))).toBe("none");

    // What a spell can target.
    await mine.page.locator(`[data-instance-id="${bolt.instance_id}"]`).first().focus();
    await mine.page.keyboard.press("Enter");
    await expect(mine.page.getByRole("dialog", { name: /Select target for/ })).toBeVisible();
    await expect.poll(() => outline(seat(theirs))).toBe("dashed");
    const land = mine.page.locator(".panel.self .card[data-instance-id]", { hasText: "Mountain" });
    const bears = mine.page.locator(".panel.self .grid-creatures .card[data-instance-id]");
    await expect.poll(() => stateLine(bears.first())).toBe("dashed");
    expect(await stateLine(land.first())).toBe("none");

    // A spell on the stack that a Counterspell can target.
    await seat(theirs).click();
    await a.waitFor((v) => (v.stack_items?.length ?? 0) === 1, "the Bolt on the stack");
    await a.sendActionAsPlayer(mine.playerID, "pass_priority", {});
    await theirs.page.locator(`[data-instance-id="${counter.instance_id}"]`).first().focus();
    await theirs.page.keyboard.press("Enter");
    const spell = theirs.page.locator(":is(.top-card, .peek, .tile, .art).cast-targetable");
    await expect(spell.first()).toBeVisible();
    expect(await outline(spell.first())).toBe("dashed");
    await theirs.page.keyboard.press("Escape");
    await b.sendActionAsPlayer(theirs.playerID, "pass_priority", {});
    await a.waitFor((v) => (v.stack_items?.length ?? 0) === 0, "the Bolt resolved");

    // Attacking, picked to block, blocking.
    await passTo("declare_attackers");
    const dock = mine.page.getByRole("region", { name: L.actions, exact: true });
    await dock.getByRole("button", { name: `Attack ${theirs.name} with all` }).click();
    await a.waitFor(
      (v) => v.battlefield.cards.filter((c) => c.attacking_target).length === 2,
      "both bears attack",
    );
    await expect.poll(() => stateLine(bears.first())).toBe("double");
    await passTo("declare_blockers");
    const blocker = theirs.page.locator(".panel.self .grid-creatures .card[data-instance-id]");
    await blocker.click();
    await expect.poll(() => stateLine(blocker)).toBe("solid");
    await theirs.page.locator(".card.attacking").first().click();
    await expect.poll(() => stateLine(blocker)).toBe("dotted");
  } finally {
    admins.forEach((c) => c.close());
    await closeAll(...players);
  }
});

test("a chosen control and a focused menu row can be told apart", async ({ browser, request }) => {
  const token = await adminLogin(request);
  const game = await createGame(request, token, `Forced colours ${Date.now()}`);
  const p = await joinAsPlayer(browser, game.id, game.invite_token!, "Ana", SETTINGS, {
    forcedColors: "active",
  });
  try {
    await uploadDeckAs(request, token, game.id, p.playerID, DECK);
    await p.page.goto("/#/decks");
    const link = p.page.getByRole("tab", { name: "Link", exact: true });
    const paste = p.page.getByRole("tab", { name: "Paste a list", exact: true });
    await paste.click();
    await p.page.getByRole("textbox").first().focus();
    expect(await outline(paste)).toBe("solid");
    expect(await outline(link)).toBe("none");
    await paste.focus();
    await p.page.keyboard.press("Shift");
    expect(await outline(paste)).toBe("double");
    // The words on the chosen one stay readable.
    expect(await contrast(paste, 14, 12)).toBeGreaterThan(150);

    await p.page.goto(`/#/games/${game.id}`);
    const dock = p.page.getByRole("region", { name: L.actions, exact: true });
    await dock.getByRole("button", { name: "more actions" }).focus();
    await p.page.keyboard.press("Enter");
    const menu = dock.getByRole("menu", { name: "game actions" });
    await expect(menu).toBeVisible();
    await p.page.keyboard.press("ArrowDown");
    const row = menu.locator(":focus");
    await expect(row).toHaveRole("menuitem");
    expect(await outline(row)).toBe("solid");
    await p.page.keyboard.press("Escape");

    // A switch in the settings: the knob shows, on or off.
    await p.page.getByRole("button", { name: "open settings" }).click();
    const mute = p.page.getByRole("checkbox", { name: "Mute all sounds" });
    expect(await contrast(mute, 8, 4)).toBeGreaterThan(150);
    await mute.check();
    // It slides across first.
    await expect.poll(() => contrast(mute, 8, 4)).toBeGreaterThan(100);
  } finally {
    await p.context.close();
  }
});
