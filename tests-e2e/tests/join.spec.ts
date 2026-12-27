import { expect, test } from "@playwright/test";
import { adminLogin, createGame } from "./lobby-api";

test.describe("invite → join", () => {
  test("invalid invite token says so and offers no join", async ({
    page,
    request,
  }) => {
    // Create a real game so the URL's gameID is valid; only the
    // invite token is bogus. This catches the server's invite-token
    // validation path specifically (rather than a "game not found"
    // path we'd get with a random UUID).
    const token = await adminLogin(request);
    const game = await createGame(
      request,
      token,
      `Invalid Invite ${Date.now()}`,
    );

    await page.goto(`/#/games/${game.id}/join?t=not-a-real-invite-token`);
    await expect(
      page.getByRole("heading", { name: "join game" }),
    ).toBeVisible();
    // #8861: the page asked the server about the link and says so, rather
    // than taking a name for a join that would be refused.
    await expect(page.getByRole("alert")).toContainText(
      "This link doesn't work.",
    );
    await expect(page.getByPlaceholder("your name")).toHaveCount(0);
    // We stay on the join page — no redirect to the game view.
    await expect(page).toHaveURL(/\/join\?t=/);
  });

  test("missing invite token renders the 'token missing' warning", async ({
    page,
  }) => {
    await page.goto(`/#/games/00000000-0000-0000-0000-000000000000/join`);
    await expect(
      page.getByText(/invite token missing from URL/i),
    ).toBeVisible();
    // The form should not render when the token slot is empty.
    await expect(page.getByPlaceholder("your name")).toHaveCount(0);
  });

  test("valid invite link seats the player and lands them in the lobby", async ({
    page,
    request,
  }) => {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Join Flow ${Date.now()}`);
    expect(game.invite_token).toBeTruthy();

    // A brand-new browser context = no admin session. The invite
    // flow must be usable without one.
    await page.goto(
      `/#/games/${game.id}/join?t=${encodeURIComponent(game.invite_token!)}`,
    );
    await expect(
      page.getByRole("heading", { name: "join game" }),
    ).toBeVisible();
    await page.getByPlaceholder("your name").fill("E2E Player");
    await page.getByRole("button", { name: "join" }).click();

    // Players land in the lobby first (deck import, seat status)
    // rather than the game route — s085 (#43). Spectators skip this.
    await expect(page).toHaveURL(/#\/lobby$/);
    await expect(
      page.getByRole("list", { name: "seats" }).getByText("E2E Player"),
    ).toBeVisible();

    // We can't easily assert on the full Pixi canvas from here, but
    // the session store should now carry a player role tied to this
    // game. Reading it back through the DOM is flaky with async
    // mount; pull it from localStorage instead.
    const session = await page.evaluate(() =>
      JSON.parse(localStorage.getItem("cmdctrl.session") ?? "null"),
    );
    expect(session?.principal.role).toBe("player");
    expect(session?.gameID).toBe(game.id);
    expect(session?.playerID).toBeTruthy();
  });

  // #8869, #8870: a guest's seat lives in this browser's session only.
  test("a seated guest is sent back to their seat, and warned before losing it", async ({
    page,
    request,
  }) => {
    const token = await adminLogin(request);
    const mine = await createGame(request, token, `Held Seat ${Date.now()}`);
    const other = await createGame(request, token, `Other ${Date.now()}`);
    const invite = `/#/games/${mine.id}/join?t=${encodeURIComponent(mine.invite_token!)}`;
    const heldGame = () =>
      page.evaluate(
        () => JSON.parse(localStorage.getItem("cmdctrl.session") ?? "null")?.gameID,
      );

    await page.goto(invite);
    await page.getByPlaceholder("your name").fill("Held Guest");
    await page.getByRole("button", { name: "join" }).click();
    await expect(page).toHaveURL(/#\/lobby$/);

    await page.goBack();
    await expect(page.getByPlaceholder("your name")).toHaveCount(0);
    await page.getByRole("link", { name: "Back to your seat" }).click();
    await expect(page).toHaveURL(/#\/lobby$/);

    await page.goto(
      `/#/games/${other.id}/join?t=${encodeURIComponent(other.invite_token!)}`,
    );
    await expect(page.getByText(/You’re seated as Held Guest at/)).toBeVisible();
    await expect(page.getByPlaceholder("your name")).toHaveCount(0);
    expect(await heldGame()).toBe(mine.id);

    await page
      .getByRole("button", { name: "Give up that seat and join" })
      .click();
    await page.getByPlaceholder("your name").fill("Held Guest");
    await page.getByRole("button", { name: "join" }).click();
    await expect(page).toHaveURL(/#\/lobby$/);
    expect(await heldGame()).toBe(other.id);
  });

  test("a bare invite code joins from the login page", async ({
    page,
    request,
  }) => {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Code Join ${Date.now()}`);
    expect(game.invite_token).toBeTruthy();

    // No session and no link — just the code, which is what somebody
    // pastes out of a Discord message. The server resolves which table
    // it belongs to (POST /join). These stacks have no Discord
    // configured, so this exercises the manual half of that route: the
    // name field appears once the input is a bare code.
    await page.goto("/#/login");
    await page.getByLabel("invite code or link").fill(game.invite_token!);
    await page.getByLabel("your name").fill("E2E Code Player");
    await page.getByRole("button", { name: "join" }).click();

    // Same landing as the invite-link flow: lobby first, so the deck
    // import step is not skipped.
    await expect(page).toHaveURL(/#\/lobby$/);
    await expect(
      page.getByRole("list", { name: "seats" }).getByText("E2E Code Player"),
    ).toBeVisible();

    const session = await page.evaluate(() =>
      JSON.parse(localStorage.getItem("cmdctrl.session") ?? "null"),
    );
    expect(session?.principal.role).toBe("player");
    expect(session?.gameID).toBe(game.id);

    // ADR 0112 §1: Login is for signed-out visitors, so the seated guest
    // is sent back to the Lobby, whose join box takes a link only. A
    // bare code is answered there before anything is sent (the server
    // would refuse a guest's code with 409).
    await page.goto("/#/login");
    await expect(page).toHaveURL(/#\/lobby$/);
    await expect(page.getByLabel("invite code or link")).toHaveCount(0);
    await page.getByLabel("invite link").fill("some-other-code");
    await page.getByRole("button", { name: "Join", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "This browser is seated as a guest.",
    );
    await expect(page).toHaveURL(/#\/lobby$/);
  });

  test("empty player name keeps the join button disabled", async ({
    page,
    request,
  }) => {
    const token = await adminLogin(request);
    const game = await createGame(request, token, `Empty Name ${Date.now()}`);

    await page.goto(
      `/#/games/${game.id}/join?t=${encodeURIComponent(game.invite_token!)}`,
    );
    const joinBtn = page.getByRole("button", { name: "join" });
    await expect(joinBtn).toBeDisabled();
    await page.getByPlaceholder("your name").fill("   ");
    // Whitespace-only still counts as empty by the UI's trim check.
    await expect(joinBtn).toBeDisabled();
    await page.getByPlaceholder("your name").fill("OK");
    await expect(joinBtn).toBeEnabled();
  });
});
