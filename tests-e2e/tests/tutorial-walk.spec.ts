import { expect, test, type Locator, type Page } from "@playwright/test";
import { L } from "../../client/src/lib/labels";
import { ADMIN_TOKEN } from "./env";
import { unreachableHandCards } from "./hand-reach";
import { DOCK_PRIMARY } from "./dock-primary";

// tutorial-walk: the practice tutorial, walked end to end (ADR 0125 §8,
// ADR 0076 sub-PR 6, #1085).
//
// Signs in with the admin token, opens #/practice, and walks all
// fourteen steps by doing each step's gesture: Start, Roll (and "I go
// first" when this page wins), Keep hand, rest on the hand, play a
// Forest, rest on the lands, tap one, cast a lit one-drop, press next,
// rest on the command zone, cast Memnite and press next, Skip to my turn
// on, watch the bot's turn, then on turn two right-click the one-drop
// and choose its Add row, spend the mana, click Memnite and press Attack
// with 1, Finish.
// Each step's own title is asserted as it comes up.
//
// It is the regression test for the tutorial's anchors: the coach logs
// `tutorial: step <id> has no anchor on the page; advancing` when a step
// points at something the page does not render, and this spec fails on
// any such line. The labels it selects on come from the contract-label
// registry (client/src/lib/labels.ts), so a rename follows on its own.
//
// The practice table deals a scripted opening seven (ADR 0076 §2.2 as
// amended 2026-10-11, #2992, #3012): three Forests, Llanowar Elves,
// Elvish Mystic, Memnite and a two-drop. The walk checks it was dealt and
// keeps it, so every step runs: none may give up (`cannot happen`), and
// none may move on any other way (a timeout, a hover it could not see).
// Steps 7, 8, 12 and 13 wait rather than give up when a hand cannot do
// them yet, and the walk answers their detours too, so a regression in
// the deal shows as a step that never ran rather than a hang.
//
// A second walk takes a mulligan (#8917): the coach follows the player
// to the card they put back, lights the sheet and its Choose, and then
// goes on with the hand.
//
// #3012 pins three more things: the one-drop's Add row is live when
// step 12 asks for it (a disabled row fails the click), step 13's attack
// sends Memnite, and the player is never asked to order their triggers,
// which the practice deck no longer raises.
//
// The bot's pace is not ours: every wait is on what the page shows (the
// coach's step counter and title, the dock's buttons), never a sleep. A
// coach card the walk cannot move within a budget fails it, naming the
// card and the walk's last attempt. `WALK_DEBUG=1` prints each card and
// every retry.

/** Each step's own title, as the coach shows it (tutorialSteps.ts). */
const STEPS: { n: number; id: string; title: string }[] = [
  { n: 1, id: "welcome", title: "A five-minute practice game" },
  { n: 2, id: "opening-roll", title: "Roll for the first turn" },
  { n: 3, id: "read-hand", title: "Read your hand" },
  { n: 4, id: "play-land", title: "Play a land" },
  { n: 5, id: "land-piles", title: "Lands stack into piles" },
  { n: 6, id: "tap-land", title: "Tap a land for mana" },
  { n: 7, id: "cast-creature", title: "Cast a creature" },
  { n: 8, id: "on-the-stack", title: "Your spell is on the stack" },
  { n: 9, id: "commander", title: "Your commander" },
  { n: 10, id: "move-along", title: "Move the turn along" },
  { n: 11, id: "watch-bot", title: "Let the bot play" },
  { n: 12, id: "right-click", title: "Abilities live on right-click" },
  { n: 13, id: "attack", title: "Attack" },
  { n: 14, id: "handoff", title: "That is the whole interface" },
];
const TOTAL = STEPS.length;

/** A hand card's accessible name ends in what makes it ready (legalActions.ts). */
const PLAYABLE_FOREST = /^Forest, .*playable land/;
const CASTABLE = /, castable/;
/**
 * The scripted opening seven's fixed part (decks.TutorialOpeningHand,
 * tutorial.go): what every lesson of the first two turns needs.
 */
const SCRIPTED = [
  "Forest",
  "Forest",
  "Forest",
  "Llanowar Elves",
  "Elvish Mystic",
  "Memnite",
];
/** The scripted one-drops: cast first, so step 12 has a mana creature to tap. */
const MANA_ONE_DROP = /^(Llanowar Elves|Elvish Mystic)\b/;
/** The CR 603.3b prompt's confirm (ChoicePromptModal), which the walk must never meet. */
const TRIGGER_ORDER = "Resolve in this order";
/** Defenders cannot attack, so step 13 would have nothing to send. */
const DEFENDER = /^(Wall of |Crashing Drawbridge)/;

test("the practice tutorial walks all fourteen steps", async ({ browser }) => {
  // The bot plays a whole turn in the middle of this, at the table's
  // normal pace.
  test.setTimeout(300_000);
  const context = await browser.newContext({
    viewport: { width: 1440, height: 900 },
  });
  // No single gesture waits long; the bot's turn has its own budget.
  context.setDefaultTimeout(20_000);
  const page = await context.newPage();

  const noAnchor: string[] = [];
  const triggerOrder: string[] = [];
  const gaveUp: string[] = [];
  const otherwise: string[] = [];
  page.on("console", (msg) => {
    const text = msg.text();
    if (text.includes("has no anchor")) noAnchor.push(text);
    const m = /^tutorial: step (\S+) cannot happen/.exec(text);
    if (m) gaveUp.push(m[1]);
    // A step that timed out, or could not be rested on, moved on without
    // the gesture the walk made for it.
    else if (
      /^tutorial: step .*; advancing$/.test(text) &&
      !text.includes("has no anchor")
    ) {
      otherwise.push(text);
    }
    if (process.env.WALK_DEBUG && /^(tutorial|hint):/.test(text))
      console.log(`[console] ${text}`);
  });

  try {
    await openPractice(page);
    const walk = new Walk(page, triggerOrder);
    await walk.run();

    expect(noAnchor, "a tutorial step or a hint pointed at nothing").toEqual(
      [],
    );
    expect(otherwise, "a step moved on without its gesture").toEqual([]);
    expect(
      triggerOrder,
      "the practice deck asked the player to order triggers (#3012)",
    ).toEqual([]);
    expect(walk.attackedWith, "step 13 attacks with Memnite").toContain(
      "Memnite",
    );
    // The scripted hand makes every step happen: none gives up, and
    // every one shows its own title.
    expect(gaveUp, "a step gave up on the scripted hand").toEqual([]);
    for (const s of STEPS) {
      expect(walk.shown.has(s.n), `step ${s.n} (${s.id}) never showed`).toBe(
        true,
      );
    }
  } finally {
    await context.close();
  }
});

test("the coach follows a mulligan to the card that goes back", async ({
  browser,
}) => {
  test.setTimeout(120_000);
  const context = await browser.newContext({
    viewport: { width: 1366, height: 768 },
  });
  context.setDefaultTimeout(20_000);
  const page = await context.newPage();
  try {
    await openPractice(page);
    const walk = new Walk(page, [], { mulligan: true });
    // Through "Read your hand", which only completes on the board's own
    // hand, once the sheet is gone.
    await walk.run(4);
    expect(walk.putBack, "the coach asked for the card to put back").toBe(true);
  } finally {
    await context.close();
  }
});

/** Sign in with the admin token and open the practice table. */
async function openPractice(page: Page): Promise<void> {
  await page.goto("/");
  await page.evaluate(() => localStorage.removeItem("cmdctrl.session"));
  // The token form lives on #/admin only (ADR 0112 §2 item 8).
  await page.goto("/#/admin");
  await page.getByPlaceholder("admin token").fill(ADMIN_TOKEN);
  await page.getByRole("button", { name: "log in" }).click();
  await expect(page).toHaveURL(/#\/lobby$/);

  await page.goto("/#/practice");
  await expect(page).toHaveURL(/#\/games\//, { timeout: 20_000 });
}

/** How long the walk lets one coach card stand before it calls the walk stuck. */
function budgetFor(c: Coach): number {
  // The bot's turn, and a turn pressed through, run at the bot's pace.
  if (/bot|turn|Attack/.test(c.title)) return 150_000;
  return 60_000;
}

/** Where visiblePoint looks first, as fractions of what shows: the middle, then outwards. */
const MIDDLE_FIRST = [0.5, 0.35, 0.65, 0.2, 0.8, 0.1, 0.9];
/** Where restOn looks first: the bottom of what shows, then upwards. */
const BOTTOM_FIRST = [
  0.95, 0.9, 0.85, 0.8, 0.75, 0.7, 0.6, 0.5, 0.4, 0.3, 0.2, 0.1,
];

/**
 * visiblePoint finds a point of `el`, relative to its box, where the
 * page shows `el` itself (or a child of it) rather than something laid
 * over it, trying the rows of its on-screen part in `rows` order and
 * each row from the middle outwards. Null when none of it shows. Runs
 * in the page.
 *
 * The point must show `el` with a few pixels to spare on every side
 * (#3241). The resting hand cuts its cards off along its bottom edge,
 * and a point a fraction of a pixel inside that edge passes this page's
 * hit test and then fails the pointer action's own.
 */
function visiblePoint(
  el: Element,
  rows: number[],
): { x: number; y: number } | null {
  const r = el.getBoundingClientRect();
  const top = Math.max(r.top, 0);
  const bottom = Math.min(r.bottom, window.innerHeight);
  const left = Math.max(r.left, 0);
  const right = Math.min(r.right, window.innerWidth);
  if (bottom - top < 4 || right - left < 4) return null;
  const steps = [0.5, 0.35, 0.65, 0.2, 0.8, 0.1, 0.9];
  const MARGIN = 3;
  const shows = (x: number, y: number): boolean => {
    const hit = document.elementFromPoint(x, y);
    return !!hit && el.contains(hit);
  };
  for (const fy of rows) {
    for (const fx of steps) {
      const x = left + (right - left) * fx;
      const y = top + (bottom - top) * fy;
      if (
        shows(x, y) &&
        shows(x - MARGIN, y) &&
        shows(x + MARGIN, y) &&
        shows(x, y - MARGIN) &&
        shows(x, y + MARGIN)
      ) {
        return { x: x - r.left, y: y - r.top };
      }
    }
  }
  return null;
}

/**
 * A hand card the pointer cannot reach (#2395). Not a race with the
 * game for the walk to retry: it fails the walk where it happens.
 */
class HiddenCard extends Error {}

function escapeRegExp(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/** What the coach says right now. */
interface Coach {
  /** The step number, or 0 while the card is not up. */
  n: number;
  title: string;
}

class Walk {
  readonly shown = new Set<number>();
  /** The names of the creatures attacking once step 13 completed. */
  attackedWith: string[] = [];
  /** The walk took a mulligan and put its card back. */
  putBack = false;
  private readonly coach: Locator;
  private readonly dock: Locator;
  private readonly me: Locator;
  private readonly hand: Locator;

  constructor(
    private readonly page: Page,
    private readonly triggerOrder: string[],
    private readonly opts: { mulligan?: boolean } = {},
  ) {
    this.coach = page.getByRole("complementary", { name: "tutorial coach" });
    this.dock = page.getByRole("region", { name: L.actions, exact: true });
    this.me = page.getByRole("region", { name: L.yourBoard, exact: true });
    // The hand is a labelled generic element, not a landmark.
    this.hand = page.getByLabel(L.yourHand, { exact: true });
  }

  private async read(): Promise<Coach> {
    const count =
      (await this.coach.locator(".coach-count").textContent()) ?? "";
    const m = /^(\d+) \/ (\d+)$/.exec(count.trim());
    if (!m) return { n: 0, title: "" };
    expect(Number(m[2]), "the coach counts fourteen steps").toBe(TOTAL);
    const title =
      (await this.coach.getByRole("heading", { level: 2 }).textContent()) ?? "";
    return { n: Number(m[1]), title: title.trim() };
  }

  /** Wait until the coach says something other than `c`. */
  private async moved(c: Coach, timeout = 15_000): Promise<void> {
    await expect
      .poll(
        async () => {
          const now = await this.read();
          return now.n !== c.n || now.title !== c.title;
        },
        { timeout },
      )
      .toBe(true);
  }

  private lands(): Locator {
    return this.me.getByRole("list", { name: L.lands, exact: true });
  }

  /**
   * Move the pointer off the board. A card in the hand lifts while the
   * pointer rests on it and covers the rows above, as it would for a
   * player, who also moves the pointer away first.
   *
   * Then wait for the hand to come to rest (#3241): the browser drops
   * its hover a frame later, the cards sink back on a transition, and a
   * hand just dealt or kept is still sliding in. A point picked from a
   * card in motion is a point on where it was, which the pointer then
   * misses. A looping animation never ends, so it does not count.
   */
  private async park(): Promise<void> {
    const size = this.page.viewportSize();
    await this.page.mouse.move((size?.width ?? 1280) / 2, 4);
    await expect
      .poll(() =>
        this.hand.evaluate(
          (hand) =>
            !hand.matches(":hover") &&
            hand
              .getAnimations({ subtree: true })
              .every((a) => a.effect?.getComputedTiming().endTime === Infinity),
        ),
      )
      .toBe(true);
  }

  /**
   * Play a ready card from the hand: the first of `names`, in order of
   * preference. The hand is a fan that overlaps itself and peeks above
   * the bottom edge, so a card's centre is often not on the card: click
   * a point of it that is.
   *
   * Every card of the hand must show such a point, coach card up or not
   * (#2395: the fan fits its row, so none runs under the coach card, the
   * piles or the commander). One that shows none fails the walk outright,
   * naming it; there is no keyboard fallback to hide it behind.
   */
  private async clickInHand(names: RegExp[]): Promise<void> {
    await this.park();
    const any = this.hand.getByRole("button", { name: names[0] });
    // A card is a button only while this page may play it: wait for one.
    await expect(any.first()).toBeVisible({ timeout: 10_000 });
    // A card dealt a moment ago may still be sliding in: give the fan a
    // moment to settle before calling a card hidden.
    let hidden: string[] = [];
    await expect
      .poll(async () => (hidden = await unreachableHandCards(this.page)), {
        timeout: 5_000,
      })
      .toEqual([])
      .catch(() => {
        throw new HiddenCard(
          `hand cards the pointer cannot reach (#2395): ${hidden.join("; ")}`,
        );
      });
    for (const name of names) {
      const cards = this.hand.getByRole("button", { name });
      for (let i = 0; i < (await cards.count()); i++) {
        const card = cards.nth(i);
        const at = await card.evaluate(visiblePoint, MIDDLE_FIRST);
        if (at) {
          await card.click({ position: at });
          return;
        }
      }
    }
    throw new HiddenCard(
      `no ready card in the hand shows a point to click (#2395): ${names.join(", ")}`,
    );
  }

  /**
   * Rest the pointer on a card of `zone`, the one nearest the middle,
   * on the lowest part of it that shows. A card lifts while the pointer
   * is on it, and its hover holds wherever the pointer rests (#2396):
   * the slot it rose out of keeps the pointer. Near the bottom edge is
   * where it used to lift away from under the pointer, drop back and
   * never be hovered long, so that is where the walk rests.
   */
  private async restOn(zone: Locator): Promise<void> {
    await this.park();
    const cards = zone.locator("[data-instance-id]");
    await expect(cards.first()).toBeVisible();
    const n = await cards.count();
    const order = Array.from({ length: n }, (_, i) => i).sort(
      (a, b) => Math.abs(a - (n - 1) / 2) - Math.abs(b - (n - 1) / 2),
    );
    for (const i of order) {
      const card = cards.nth(i);
      const at = await card.evaluate(visiblePoint, BOTTOM_FIRST);
      if (at) {
        await card.hover({ position: at });
        return;
      }
    }
    throw new Error("no card there shows a point to rest on");
  }

  private next(): Locator {
    return this.dock.getByRole("button", { name: DOCK_PRIMARY });
  }

  /** Press next once, when this page holds priority, and wait for the game to move. */
  private async pressNext(c: Coach): Promise<void> {
    const phase = this.page.getByLabel(L.turnPhase, { exact: true });
    const before = (await phase.textContent()) ?? "";
    const next = this.next();
    await next.click();
    // Done when the coach moves, or when the game has moved on and come
    // back to this page: a changed step label alone can be read before
    // the coach has caught up with it, and a second press then passes a
    // main phase the coach was about to say was here.
    await expect
      .poll(
        async () => {
          const now = await this.read();
          if (now.n !== c.n || now.title !== c.title) return true;
          return (
            ((await phase.textContent()) ?? "") !== before &&
            (await next.isEnabled())
          );
        },
        { timeout: 30_000 },
      )
      .toBe(true);
  }

  /** Walk to the end, or until the coach reaches step `until`. */
  async run(until = Infinity): Promise<void> {
    await expect(this.coach).toBeVisible({ timeout: 20_000 });
    let key = "";
    let since = Date.now();
    let lastError = "";
    for (;;) {
      const c = await this.read();
      // The trigger-order prompt, wherever the walk is (#3012).
      const prompt = this.page.getByRole("button", { name: TRIGGER_ORDER });
      if ((await prompt.count()) > 0) {
        this.triggerOrder.push(`${c.n} / ${TOTAL}: ${c.title}`);
        throw new Error(`asked to order triggers at ${c.n} / ${TOTAL}`);
      }
      if (c.n >= until) return;
      const step = STEPS.find((s) => s.n === c.n);
      if (step && c.title === step.title && !this.shown.has(c.n)) {
        this.shown.add(c.n);
        test
          .info()
          .annotations.push({ type: "step", description: `${c.n} ${c.title}` });
      }
      if (c.n === TOTAL) {
        await expect(this.coach.getByRole("heading", { level: 2 })).toHaveText(
          STEPS[TOTAL - 1].title,
        );
        await this.coach.getByRole("button", { name: "Finish" }).click();
        await expect(this.coach).toHaveCount(0);
        return;
      }
      // One card that the walk's gestures cannot move is a failure, with
      // what the last attempt said. The bot's turn gets longer.
      const now = `${c.n} / ${TOTAL}: ${c.title}`;
      if (now !== key) {
        key = now;
        since = Date.now();
      } else if (Date.now() - since > budgetFor(c)) {
        throw new Error(
          `the tutorial stayed on "${now}"; last attempt: ${lastError || "none"}`,
        );
      }
      // A gesture can lose a race with the game (a card that moved, a
      // button the bot's pass disabled): the loop reads the coach again
      // and tries what it says then.
      try {
        await this.act(c);
      } catch (err) {
        if (err instanceof HiddenCard) throw err;
        lastError = String(err).split("\n")[0];
        if (process.env.WALK_DEBUG) await this.debugRetry(err);
      }
    }
  }

  /** WALK_DEBUG: what a failed gesture met, the dock and the hand. */
  private async debugRetry(err: unknown): Promise<void> {
    console.log(`[walk]   retry: ${String(err).slice(0, 1500)}`);
    const dock = (await this.dock.innerText().catch(() => "")) ?? "";
    console.log("[dbg] dock:", dock.replace(/\s+/g, " ").slice(0, 300));
    const hand = await this.hand
      .locator("[data-instance-id]")
      .evaluateAll((els) =>
        els.map((e) => {
          const r = e.getBoundingClientRect();
          const hit = document.elementFromPoint(
            r.left + r.width / 2,
            Math.min(r.bottom, innerHeight) - 30,
          );
          const over = hit?.closest("[aria-label]")?.getAttribute("aria-label");
          return `${e.getAttribute("role")}:${e.getAttribute("aria-label")} at ${Math.round(r.left)},${Math.round(r.top)} under ${over ?? "nothing"}`;
        }),
      )
      .catch(() => []);
    console.log("[dbg] hand:", hand);
  }

  /** Do what the coach asks for, once, and wait for the page to move. */
  private async act(c: Coach): Promise<void> {
    if (process.env.WALK_DEBUG)
      console.log(`[walk] ${c.n} / ${TOTAL}: ${c.title}`);
    switch (c.title) {
      case "A five-minute practice game":
        await this.coach.getByRole("button", { name: "Start" }).click();
        return this.moved(c);

      case "Roll for the first turn":
        return this.roll(c);
      case "You won the roll":
        await this.page
          .getByRole("dialog", { name: L.chooseFirstTurn, exact: true })
          .getByRole("button", { name: L.iGoFirst, exact: true })
          .click();
        return this.moved(c);

      case "First, keep your hand":
        return this.opts.mulligan ? this.mulligan(c) : this.keep(c);
      case "First, put a card back":
        return this.putCardBack(c);

      case "Read your hand":
        // Rest on a card in the middle of the hand (only the cards take
        // the pointer, not the strip's empty ends); it lifts, and the
        // coach reads the hand's hover.
        await this.restOn(this.hand);
        return this.moved(c);

      case "Play a land":
        await this.clickInHand([PLAYABLE_FOREST]);
        return this.moved(c);

      case "Lands stack into piles":
        await this.restOn(this.lands());
        return this.moved(c);

      case "Tap a land for mana":
        await this.park();
        await this.lands()
          .getByRole("button", { name: /^Forest/ })
          .first()
          .click();
        return this.moved(c);

      case "Cast a creature":
        // A mana one-drop first: step 12 taps it on turn two.
        return this.cast(c, [MANA_ONE_DROP]);
      // Step 8's and 13's waits (#2992): a creature to show on the
      // stack, or one to attack with. Step 10's Memnite, and step 13's
      // spend of step 12's mana (#3012).
      case "Cast another creature":
      case "First, a creature to attack with":
      case "One more creature":
      case "First, spend your mana":
        return this.cast(c);

      // Step 12 on turn two: Skip to my turn, still on, passes the upkeep
      // and draw and stops at Main by itself (#3012).
      case "Your main phase is next":
        return this.moved(c, 30_000);
      case "First, your main phase":
        // Skip to my turn still on (step 13's detour, say): it stops at
        // Main by itself, and a press of next as it gets there would
        // pass the main phase away.
        if (
          (await this.dock
            .getByRole("button", { name: L.skipToMyTurn, exact: true })
            .getAttribute("aria-pressed")) === "true"
        ) {
          return this.moved(c, 30_000);
        }
        return this.pressNext(c);
      case "Your spell is on the stack":
      case "Let it resolve":
      case "Move the turn along":
      case "First, your turn":
      case "First, leave your main phase":
      case "First, go to combat":
      // Step 7's and 8's wait for a turn that can cast one (#2992).
      case "Nothing to cast yet":
        return this.pressNext(c);

      case "Abilities live on right-click":
        return this.rightClick(c);

      case "Your commander":
        // "<name> command zone, N cards": the stem is the fixed part.
        await this.restOn(this.me.getByLabel(L.commandZone.any.stem).first());
        return this.moved(c);

      case "Let the bot play":
        await this.dock
          .getByRole("button", { name: L.skipToMyTurn, exact: true })
          .click();
        return this.moved(c);
      case "First, turn off Skip to my turn":
        await this.dock
          .getByRole("button", { name: L.skipToMyTurn, exact: true })
          .click();
        return this.moved(c);

      // The bot's turn, and any turn this page must press through.
      case "Watch the bot play":
      case "Attacks wait for your turn":
      case "Attack next turn":
      // Step 12's waits for a ready mana ability (#3012).
      case "Wait for your turn":
      case "Ready next turn":
        return this.waitOut(c);

      case "Attack":
        return this.attack(c);

      default:
        // A card the walk does not know yet (or the step count with the
        // card between states): wait for it to move rather than guess.
        return this.moved(c);
    }
  }

  /** Step 2: Roll, again after a tie, until the roll is over or this page chooses. */
  private async roll(c: Coach): Promise<void> {
    const roll = this.page
      .getByRole("dialog", { name: L.rollForFirstTurn, exact: true })
      .getByRole("button", { name: L.roll, exact: true });
    await expect
      .poll(
        async () => {
          const now = await this.read();
          if (now.n !== c.n || now.title !== c.title) return true;
          if ((await roll.isVisible()) && (await roll.isEnabled())) {
            await roll.click().catch(() => undefined);
          }
          return false;
        },
        { timeout: 30_000 },
      )
      .toBe(true);
  }

  /**
   * The opening hand: the practice table's scripted seven (#2992). The
   * walk checks the fixed part was dealt, then keeps it; no mulligan is
   * needed for a hand that can do every step.
   */
  private async keep(c: Coach): Promise<void> {
    const dialog = this.page.getByRole("dialog", {
      name: L.mulligan,
      exact: true,
    });
    const cards = dialog
      .getByRole("list", { name: "your opening hand" })
      .getByRole("listitem");
    await expect(cards.first()).toBeVisible();
    const names = await cards.evaluateAll((els) =>
      els.map((e) => e.getAttribute("title") ?? ""),
    );
    expect(names, "the opening hand is seven cards").toHaveLength(7);
    const left = [...names];
    for (const want of SCRIPTED) {
      const at = left.findIndex((n) => n.startsWith(want));
      expect(
        at,
        `the scripted hand has ${want}: ${names.join(", ")}`,
      ).toBeGreaterThanOrEqual(0);
      left.splice(at, 1);
    }
    await dialog.getByRole("button", { name: L.keepHand, exact: true }).click();
    return this.moved(c);
  }

  /** One mulligan, then keep the new seven, whatever they are. */
  private async mulligan(c: Coach): Promise<void> {
    const dialog = this.page.getByRole("dialog", {
      name: L.mulligan,
      exact: true,
    });
    await dialog.getByRole("button", { name: "Mulligan", exact: true }).click();
    // The keep now says what it costs, once the new hand is dealt.
    await expect(dialog.locator(".keep-cost")).toBeVisible();
    await dialog.getByRole("button", { name: /^Keep/ }).click();
    return this.moved(c);
  }

  /**
   * #8917, #8919: the card the mulligan puts back is picked in the
   * dock's sheet, so the hole goes round the sheet and its button.
   */
  private async putCardBack(c: Coach): Promise<void> {
    const choose = this.dock.getByRole("button", {
      name: new RegExp(`^${L.chooseCards}$`),
    });
    const sheet = this.dock.locator(".dock-sheet");
    await expect(sheet).toBeVisible();
    for (const el of [sheet, choose]) {
      await expect
        .poll(() => this.lit(el), { message: "the coach lights the sheet" })
        .toBe(true);
    }
    await sheet.locator("button.card-pick").first().click();
    await choose.click();
    await this.moved(c);
    this.putBack = true;
  }

  /** Whether one of the scrim's holes covers all of `el`. */
  private async lit(el: Locator): Promise<boolean> {
    const box = await el.boundingBox();
    const holes = await this.page
      .locator(".tutorial-scrim")
      .evaluateAll((els) =>
        els.map((e) => {
          const r = e.getBoundingClientRect();
          return { l: r.left, t: r.top, r: r.right, b: r.bottom };
        }),
      );
    if (!box) return false;
    return holes.some(
      (h) =>
        h.l <= box.x &&
        h.t <= box.y &&
        h.r >= box.x + box.width &&
        h.b >= box.y + box.height,
    );
  }

  /**
   * Step 7, and the detours that ask for a creature: click a lit
   * creature in the hand, the first matching `prefer` if one does, else
   * one that can attack later if there is one.
   */
  private async cast(c: Coach, prefer: RegExp[] = []): Promise<void> {
    const lit = this.hand.getByRole("button", { name: CASTABLE });
    await expect
      .poll(async () => {
        const now = await this.read();
        if (now.n !== c.n || now.title !== c.title) return "moved";
        return (await lit.count()) > 0 ? "lit" : "none";
      })
      .not.toBe("none");
    const names = await lit.evaluateAll((els) =>
      els.map((e) => e.getAttribute("aria-label") ?? ""),
    );
    if (names.length === 0) return this.moved(c);
    // One that can attack first, so step 13 has an attacker.
    const order = [
      ...names.filter((n) => prefer.some((p) => p.test(n))),
      ...names.filter((n) => !DEFENDER.test(n)),
      ...names.filter((n) => DEFENDER.test(n)),
    ];
    await this.clickInHand(
      [...new Set(order)].map((n) => new RegExp(`^${escapeRegExp(n)}$`)),
    );
    return this.moved(c);
  }

  /**
   * Step 12, on turn two (#3012): right-click the untapped one-drop cast
   * on turn one and choose its Add row. The row must be live: a
   * summoning-sick creature's is disabled, which fails the walk here.
   * With no such creature (after a mulligan), a Forest has the same row.
   */
  private async rightClick(c: Coach): Promise<void> {
    await this.park();
    const elves = this.me
      .getByRole("list", { name: L.creatures, exact: true })
      .locator(
        '[data-instance-id][data-tapped="false"][aria-label^="Llanowar Elves"], ' +
          '[data-instance-id][data-tapped="false"][aria-label^="Elvish Mystic"]',
      );
    const target =
      (await elves.count()) > 0
        ? elves.first()
        : this.lands()
            .locator('[data-instance-id][data-tapped="false"]')
            .first();
    await target.click({ button: "right" });
    const row = this.page
      .getByRole("menu", { name: "abilities" })
      .getByRole("menuitem", { name: /^Add/ })
      .first();
    await expect(row, "the Add row is live on turn two").toBeEnabled();
    await row.click();
    await this.moved(c);
    // Close the menu if it is still up, so the next step starts with nothing up.
    await this.page.keyboard.press("Escape");
  }

  /**
   * The bot's turn, or a turn this page has to press through: answer
   * what the game asks of this page (no blocks; next when it holds
   * priority) until the coach moves.
   */
  private async waitOut(c: Coach): Promise<void> {
    const noBlocks = this.dock.getByRole("button", {
      name: "No blocks",
      exact: true,
    });
    const next = this.next();
    await expect
      .poll(
        async () => {
          const now = await this.read();
          if (now.n !== c.n || now.title !== c.title) return true;
          if (await noBlocks.isVisible()) {
            await noBlocks.click({ timeout: 2_000 }).catch(() => undefined);
          } else if ((await next.isVisible()) && (await next.isEnabled())) {
            await next.click({ timeout: 2_000 }).catch(() => undefined);
          }
          return false;
        },
        { timeout: 120_000 },
      )
      .toBe(true);
  }

  /**
   * Step 13, as its card says (#8916): click Memnite, which aims it at
   * the bot, then the dock's Attack with 1.
   */
  private async attack(c: Coach): Promise<void> {
    const send = this.dock.getByRole("button", {
      name: L.attackWith(1),
      exact: true,
    });
    // On a retry it may be aimed already, and a second click would take
    // it back out.
    if (!(await send.isVisible())) {
      await this.me
        .getByRole("list", { name: L.creatures, exact: true })
        .locator('[data-instance-id][aria-label^="Memnite"]')
        .first()
        .click();
    }
    await expect
      .poll(() => this.lit(send), { message: "the coach lights the button" })
      .toBe(true);
    await send.click();
    await this.moved(c);
    // Who went in: Memnite, while the one-drop that made step 12's mana
    // stays tapped (#3012).
    this.attackedWith = await this.me
      .getByRole("list", { name: L.creatures, exact: true })
      .locator("[data-instance-id].attacking")
      .evaluateAll((els) =>
        els.map((e) => (e.getAttribute("aria-label") ?? "").split(",")[0]),
      );
  }
}
