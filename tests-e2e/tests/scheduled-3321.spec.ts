import { expect, test, type Page, type Route } from "@playwright/test";
import { L } from "../../client/src/lib/labels";

// ADR 0215 slice 3 (#3321): scheduled tables on the site.
//
// The e2e stack has no Discord sign-in, so a signed-in person is a
// session in localStorage and the /scheduled routes answer from this
// file, the way pods-4880 does it. What is under test is the client:
// Tables' Scheduled section and its Schedule a table link, the form,
// and a plan's page (Reserve, Leave, the host's list and Remove, Take
// your seat, and the signed-out view), with screenshots at 1440 and
// 820 px and no sideways scroll.

const ME = "11111111-1111-4111-8111-111111111111";
const PLAN = "5c111111-1111-4111-8111-111111111111";
const GAME = "6d111111-1111-4111-8111-111111111111";
const WIDTHS = [1440, 820];

function json(route: Route, status: number, body: unknown): Promise<void> {
  return route.fulfill({
    status,
    contentType: "application/json",
    body: JSON.stringify(body),
  });
}

async function noPageScroll(page: Page): Promise<void> {
  const [scroll, client] = await page.evaluate(() => [
    document.documentElement.scrollWidth,
    document.documentElement.clientWidth,
  ]);
  expect(scroll, "the page scrolls sideways").toBeLessThanOrEqual(client);
}

async function shoot(
  page: Page,
  info: import("@playwright/test").TestInfo,
  name: string,
) {
  for (const width of WIDTHS) {
    await page.setViewportSize({ width, height: 900 });
    await noPageScroll(page);
    await info.attach(`${name}-${width}.png`, {
      body: await page.screenshot({ fullPage: true }),
      contentType: "image/png",
    });
  }
  await page.setViewportSize({ width: 1440, height: 900 });
}

interface Seen {
  method: string;
  path: string;
  body: unknown;
}

type Who = "stranger" | "host" | "held";

function plan(who: Who, start: number, reserved = false) {
  const base = {
    id: PLAN,
    name: "Friday night pod",
    host: "Ann",
    host_zone: "America/Los_Angeles",
    starts_at: start,
    ends_at: start + 3 * 3_600_000,
    doors_open_at: start - 15 * 60_000,
    held_until: start + 10 * 60_000,
    length_minutes: 180,
    players: 4,
    status: "scheduled",
    open_seats: 1,
    waitlist: 1,
    options: { voice_room: true, fill_bots: true },
  };
  if (who === "host")
    return {
      ...base,
      host: "Alice",
      is_host: true,
      moves_left: 3,
      you: { state: "seat", position: 1 },
      list: [
        {
          display_name: "Alice",
          state: "seat",
          host: true,
          you: true,
          discord_id: "1",
        },
        { display_name: "Bea", state: "seat", discord_id: "2" },
        { display_name: "Cal", state: "seat", discord_id: "3" },
        { display_name: "Dee", state: "waiting", discord_id: "4" },
      ],
    };
  if (who === "held")
    return {
      ...base,
      status: "open",
      game_id: GAME,
      you: { state: "held", position: 2, held_until: start + 10 * 60_000 },
      list: [
        { display_name: "Ann", state: "held", host: true },
        {
          display_name: "Alice",
          state: "held",
          you: true,
          held_until: start + 10 * 60_000,
        },
      ],
    };
  if (reserved)
    return {
      ...base,
      open_seats: 0,
      you: { state: "seat", position: 4 },
      list: [
        { display_name: "Ann", state: "seat", host: true },
        { display_name: "Bea", state: "seat" },
        { display_name: "Cal", state: "seat" },
        { display_name: "Alice", state: "seat", you: true },
        { display_name: "Dee", state: "waiting" },
      ],
    };
  return base;
}

// Every route Tables asks for on load. One left out reaches the real
// server, whose 401 for the fake token signs the page out: GET
// /bot/options (the Add-bot picker's catalog) did, and the lobby test
// landed on the front page every night from the start (#3615).
const API = /^\/(me|scheduled|games|community|config|decks|auth|bot)(\/|$)/;

async function stub(
  page: Page,
  who: Who,
  opts: { signedIn?: boolean } = {},
): Promise<Seen[]> {
  const seen: Seen[] = [];
  const start = Date.now() + 2 * 86_400_000;
  let reserved = false;
  await page.route(
    (url) => API.test(url.pathname),
    async (route) => {
      const req = route.request();
      const url = new URL(req.url());
      const p = url.pathname;
      const method = req.method();
      const body = req.postData()
        ? JSON.parse(req.postData() ?? "{}")
        : undefined;
      if (p.startsWith("/scheduled")) seen.push({ method, path: p, body });
      if (p === "/me")
        return json(route, 200, {
          role: "identified",
          user_id: ME,
          display_name: "Alice",
        });
      if (p === "/games" && method === "GET")
        return json(route, 200, { games: [] });
      if (p === "/bot/options")
        return json(route, 200, { tiers: [], decks: [], enabled: false });
      if (p === "/scheduled" && method === "GET")
        return json(route, 200, {
          plans: [
            plan("host", start),
            {
              ...plan("stranger", start + 86_400_000),
              id: "other",
              name: "Sunday cEDH",
              host: "Bea",
            },
          ],
          max_upcoming_per_host: 3,
        });
      if (p === "/scheduled" && method === "POST")
        return json(route, 201, {
          ...plan("host", body.starts_at),
          name: body.name || "Quiet Thunder",
        });
      if (p === `/scheduled/${PLAN}/rsvp` && method === "PUT") {
        reserved = true;
        return json(route, 200, plan(who, start, true));
      }
      if (p === `/scheduled/${PLAN}/rsvp` && method === "DELETE") {
        reserved = false;
        return json(route, 200, plan(who, start));
      }
      if (p === `/scheduled/${PLAN}/claim`)
        return json(route, 200, {
          token: "seat-tok",
          expires_at: "2999-01-01T00:00:00Z",
          principal: { role: "player", user_id: ME, name: "Alice" },
          game: { id: GAME },
          player_id: "p2",
        });
      if (p.startsWith(`/scheduled/${PLAN}/rsvps/`))
        return json(route, 200, plan(who, start));
      if (p === `/scheduled/${PLAN}`) {
        if (method === "DELETE")
          return json(route, 200, { ...plan(who, start), status: "cancelled" });
        return json(
          route,
          200,
          opts.signedIn === false
            ? plan("stranger", start)
            : plan(who, start, reserved),
        );
      }
      return json(route, 200, {});
    },
  );
  if (opts.signedIn !== false)
    await page.addInitScript((user) => {
      localStorage.setItem(
        "cmdctrl.session",
        JSON.stringify({
          token: "e2e-fake",
          expiresAt: "2999-01-01T00:00:00Z",
          principal: {
            role: "identified",
            user_id: user,
            display_name: "Alice",
          },
        }),
      );
    }, ME);
  return seen;
}

test.describe("scheduled tables (ADR 0215 slice 3)", () => {
  test("Tables lists scheduled tables above Now, with Schedule a table in the head", async ({
    page,
  }, info) => {
    await stub(page, "host");
    await page.goto("/#/lobby");
    const list = page.getByRole("list", { name: L.scheduledList });
    await expect(list).toBeVisible();
    await expect(list.getByRole("link")).toHaveCount(2);
    await expect(list.getByRole("link").first()).toContainText("Host");
    await expect(
      page.getByRole("heading", { name: L.scheduledHeading }),
    ).toBeVisible();
    await shoot(page, info, "tables");

    await page.getByRole("link", { name: L.scheduleTable }).click();
    await expect(page).toHaveURL(/#\/scheduled\/new$/);
  });

  test("the form sends the start in the chosen zone and opens the plan", async ({
    page,
  }, info) => {
    const seen = await stub(page, "host");
    await page.goto("/#/scheduled/new");
    const form = page.getByRole("form", { name: L.scheduleTableForm });
    await expect(form).toBeVisible();
    await form.getByLabel("Name").fill("Friday night pod");
    await form.getByLabel(L.scheduleZone).selectOption("America/New_York");
    const day = new Date(Date.now() + 3 * 86_400_000)
      .toISOString()
      .slice(0, 10);
    await form.getByLabel(L.scheduleDate).fill(day);
    await form.getByLabel(L.scheduleTime).fill("19:30");
    await form
      .getByRole("radiogroup", { name: L.schedulePlayers })
      .getByRole("radio", { name: "3", exact: true })
      .check();
    await form.getByLabel(L.scheduleFillBots).check();
    await expect(form).toContainText("Starts ");
    await shoot(page, info, "form");

    await form.getByRole("button", { name: L.scheduleSubmit }).click();
    await expect(page).toHaveURL(new RegExp(`#/scheduled/${PLAN}$`));
    const post = seen.find(
      (s) => s.method === "POST" && s.path === "/scheduled",
    );
    expect(post?.body).toMatchObject({
      name: "Friday night pod",
      zone: "America/New_York",
      players: 3,
      length_minutes: 180,
      fill_bots: true,
    });
    // 19:30 in New York is 23:30 or 00:30 UTC, by the season.
    const at = new Date((post?.body as { starts_at: number }).starts_at);
    expect([23, 0]).toContain(at.getUTCHours());
    expect(at.getUTCMinutes()).toBe(30);
  });

  test("a stranger reserves a seat, sees the list, and leaves", async ({
    page,
  }, info) => {
    const seen = await stub(page, "stranger");
    await page.goto(`/#/scheduled/${PLAN}`);
    await expect(
      page.getByRole("heading", { level: 1, name: "Friday night pod" }),
    ).toBeVisible();
    await expect(
      page.getByText("1 of 4 seats open · 1 on the waitlist"),
    ).toBeVisible();
    await expect(
      page.getByRole("list", { name: L.scheduledPeople }),
    ).toHaveCount(0);

    await page.getByRole("button", { name: L.reserveSeat }).click();
    await expect(page.getByText("You have a seat (4 of 4).")).toBeVisible();
    const names = page.getByRole("list", { name: L.scheduledPeople });
    await expect(names).toContainText("Alice (you)");
    await expect(
      page.getByRole("button", { name: L.removeReservation }),
    ).toHaveCount(0);
    await shoot(page, info, "plan-reserved");

    await page.getByRole("button", { name: L.leaveScheduled }).click();
    await page.getByRole("button", { name: L.leaveScheduled }).click();
    await expect
      .poll(() =>
        seen.some(
          (s) => s.method === "DELETE" && s.path === `/scheduled/${PLAN}/rsvp`,
        ),
      )
      .toBe(true);
    await expect(
      page.getByRole("button", { name: L.reserveSeat }),
    ).toBeVisible();
  });

  test("the host sees who's coming, removes a reservation and can cancel", async ({
    page,
  }, info) => {
    const seen = await stub(page, "host");
    await page.goto(`/#/scheduled/${PLAN}`);
    const names = page.getByRole("list", { name: L.scheduledPeople });
    await expect(names).toContainText("Bea");
    await expect(page.getByText("Dee")).toBeVisible();
    await expect(
      page.getByRole("button", { name: L.removeReservation }),
    ).toHaveCount(3);
    await expect(
      page.getByRole("button", { name: L.cancelScheduled }),
    ).toBeVisible();
    await shoot(page, info, "plan-host");

    await page
      .getByRole("button", { name: L.removeReservation })
      .nth(1)
      .click();
    await expect(page.getByText("Remove Cal?")).toBeVisible();
    await page
      .getByRole("group", { name: "confirm" })
      .getByRole("button", { name: L.removeReservation })
      .click();
    await expect
      .poll(() =>
        seen.some(
          (s) =>
            s.method === "DELETE" && s.path === `/scheduled/${PLAN}/rsvps/3`,
        ),
      )
      .toBe(true);
  });

  test("a held seat is taken once the doors open", async ({ page }) => {
    const seen = await stub(page, "held");
    await page.goto(`/#/scheduled/${PLAN}`);
    await expect(page.getByText(/Your seat is held until/)).toBeVisible();
    await page.getByRole("button", { name: L.takeYourSeat }).click();
    await expect
      .poll(() =>
        seen.some(
          (s) => s.method === "POST" && s.path === `/scheduled/${PLAN}/claim`,
        ),
      )
      .toBe(true);
    await expect(page).toHaveURL(new RegExp(`#/games/${GAME}$`));
  });

  test("a signed-out visitor sees the counts and one Sign in, never the names", async ({
    page,
  }, info) => {
    await stub(page, "stranger", { signedIn: false });
    await page.goto(`/#/scheduled/${PLAN}`);
    await expect(
      page.getByRole("heading", { level: 1, name: "Friday night pod" }),
    ).toBeVisible();
    await expect(page.getByText("Hosted by Ann")).toBeVisible();
    await expect(
      page.getByRole("link", { name: L.scheduledSignIn }),
    ).toBeVisible();
    await expect(page.getByRole("button", { name: L.reserveSeat })).toHaveCount(
      0,
    );
    await shoot(page, info, "plan-signed-out");
  });
});
