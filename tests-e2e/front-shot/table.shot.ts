import { expect, test, type APIRequestContext } from "@playwright/test";
import {
  adminLogin,
  createGame,
  startGameAs,
  uploadDeckAs,
  type GameMeta,
} from "../tests/lobby-api";
import { CLIENT_ORIGIN, SERVER_ORIGIN } from "../tests/env";
import { openAdminClient } from "../tests/s19-helpers";

// The front page's screenshot, taken from a real table: four seats, real
// cards, the real board. Run it again whenever the board's look changes:
//
//   npx playwright test -c front-shot.config.ts
//
// It writes test-results/front-table.png; client/tools/front-table.py turns
// that into the WebP files the page loads. It needs a server with the
// Scryfall index and access to cards.scryfall.io for the images.
//
// The host's spawner (ADR 0075) lays the board out, so the picture is the
// same table every time and no card has to be drawn or cast to get there. A
// spawned permanent does enter, so nothing here has an enters trigger.

interface Joined {
  token: string;
  player_id: string;
  expires_at: string;
  // Card images are plain <img> requests, so the browser needs the cookie.
  cookies: { name: string; value: string }[];
}

interface Seat {
  name: string;
  commander: string;
  basics: string[];
  life: number;
  board: string[];
}

const SEATS: Seat[] = [
  {
    name: "Rowan",
    commander: "Miirym, Sentinel Wyrm",
    basics: ["Island", "Mountain", "Forest"],
    life: 37,
    board: [
      "Goldspan Dragon",
      "Old Gnawbone",
      "Dragonlord's Servant",
      "Utvara Hellkite",
      "Command Tower",
      "Breeding Pool",
      "Steam Vents",
      "Stomping Ground",
      "Island",
      "Mountain",
      "Forest",
      "Sol Ring",
      "Arcane Signet",
      "Rhystic Study",
    ],
  },
  {
    name: "Mara",
    commander: "Teysa Karlov",
    basics: ["Plains", "Swamp"],
    life: 33,
    board: [
      "Sheoldred, the Apocalypse",
      "Blood Artist",
      "Zulaport Cutthroat",
      "Godless Shrine",
      "Plains",
      "Swamp",
      "Swamp",
      "Command Tower",
      "Orzhov Signet",
    ],
  },
  {
    name: "Theo",
    commander: "Krenko, Mob Boss",
    basics: ["Mountain"],
    life: 28,
    board: [
      "Goblin Chieftain",
      "Goblin Warchief",
      "Skirk Prospector",
      "Mountain",
      "Mountain",
      "Mountain",
      "Mountain",
      "Sol Ring",
      "Impact Tremors",
    ],
  },
  {
    name: "Dev",
    commander: "Tatyova, Benthic Druid",
    basics: ["Island", "Forest"],
    life: 40,
    board: [
      "Seedborn Muse",
      "Azusa, Lost but Seeking",
      "Consecrated Sphinx",
      "Breeding Pool",
      "Island",
      "Forest",
      "Forest",
      "Command Tower",
      "Lightning Greaves",
    ],
  },
];

const HAND = [
  "Terror of the Peaks",
  "Lathliss, Dragon Queen",
  "Cultivate",
  "Counterspell",
  "Beast Within",
  "Ancient Copper Dragon",
  "Lightning Bolt",
];

function decklist(s: Seat): string {
  const each = Math.floor(99 / s.basics.length);
  const lines = s.basics.map(
    (b, i) => `${i ? each : 99 - each * (s.basics.length - 1)} ${b}`,
  );
  return `Commander\n1 ${s.commander}\n\nDeck\n${lines.join("\n")}\n`;
}

async function post(
  req: APIRequestContext,
  token: string,
  url: string,
  data: unknown,
) {
  const res = await req.post(url, {
    data,
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!res.ok()) throw new Error(`${url}: ${res.status()} ${await res.text()}`);
  return res.json();
}

test("the front page's table", async ({ browser, request }) => {
  const token = await adminLogin(request);

  // The opening roll is random; start tables until Rowan goes first.
  let game!: GameMeta;
  let sessions: Joined[] = [];
  for (let i = 0; ; i++) {
    if (i === 30) throw new Error("Rowan never won the opening roll");
    game = await createGame(request, token, "Thursday pod");
    sessions = [];
    for (const s of SEATS) {
      const joined = await join(game, s.name);
      sessions.push(joined);
      await uploadDeckAs(
        request,
        token,
        game.id,
        joined.player_id,
        decklist(s),
      );
    }
    const { starting_seat } = await startGameAs(request, token, game.id);
    if (starting_seat === 0) break;
  }

  const admin = await openAdminClient(
    token,
    game.id,
    sessions[0].player_id,
    sessions[1].player_id,
  );
  // An admin socket acts for the two seats it is bound to.
  const admin2 = await openAdminClient(
    token,
    game.id,
    sessions[2].player_id,
    sessions[3].player_id,
  );
  // Rowan starts, so the hands are kept in seat order (CR 103.5).
  for (const [i, { player_id }] of sessions.entries()) {
    await admin.waitFor(
      (v) => v.seats.find((p) => p.mulligan_turn === true)?.id === player_id,
      `${SEATS[i].name} to decide on an opening hand`,
    );
    await (i < 2 ? admin : admin2).sendActionAsPlayer(
      player_id,
      "keep_hand",
      {},
    );
  }
  await admin.waitFor((v) => v.mulligans_open !== true, "the hands to be kept");

  // Everyone is at the table, so no seat reads as away. Rowan's browser
  // is the camera.
  const open = async (i: number) => {
    const context = await browser.newContext({
      viewport: { width: 1440, height: 900 },
      deviceScaleFactor: 2,
      reducedMotion: "reduce",
    });
    await context.addCookies(
      sessions[i].cookies.map((c) => ({ ...c, url: CLIENT_ORIGIN })),
    );
    await context.addInitScript(
      ([session, settings]) => {
        localStorage.setItem("cmdctrl.session", session);
        localStorage.setItem("cmdctrl.settings.v1", settings);
      },
      [
        JSON.stringify(clientSession(sessions[i], SEATS[i].name, game.id)),
        JSON.stringify({
          gameplay: { passMode: "careful" },
          help: { seen: {}, tipsOff: true },
        }),
      ],
    );
    const page = await context.newPage();
    await page.goto(`/#/games/${game.id}`);
    return page;
  };
  const [camera] = await Promise.all(SEATS.map((_, i) => open(i)));
  await admin.waitFor(
    (v) => v.turn?.step === "precombat_main" && v.turn?.active_seat === 0,
    "Rowan's main phase",
    30_000,
  );
  const allowSpawn = async (on: boolean) => {
    const res = await request.patch(`/games/${game.id}/settings`, {
      data: { allow_spawn: on },
      headers: { Authorization: `Bearer ${token}` },
    });
    expect(res.ok(), await res.text()).toBe(true);
  };
  await allowSpawn(true);
  const me = sessions[0].player_id;
  const spawn = (player_id: string, name: string, zone: string) =>
    post(request, token, `/games/${game.id}/spawn`, { player_id, name, zone });

  // Rowan's opening basics go back, and a hand worth showing comes in.
  const hand = admin.snapshot().seats.find((s) => s.id === me)!.hand.cards;
  for (const c of hand) {
    await admin.sendActionAsPlayer(me, "move_card", {
      instance_id: c.instance_id,
      src: { kind: "hand", owner: me },
      dst: { kind: "library", owner: me },
    });
  }
  for (const name of HAND) await spawn(me, name, "hand");
  for (const [i, s] of SEATS.entries()) {
    for (const name of s.board)
      await spawn(sessions[i].player_id, name, "battlefield");
    if (s.life !== 40) {
      await (i < 2 ? admin : admin2).sendActionAsPlayer(
        sessions[i].player_id,
        "change_life",
        {
          delta: s.life - 40,
        },
      );
    }
  }
  await allowSpawn(false);

  // Rowan's browser passes to combat: the shot is the attack decision.
  await admin.waitFor(
    (v) => v.turn?.step === "declare_attackers" && v.turn?.active_seat === 0,
    "Rowan's declare attackers step",
    30_000,
  );
  await expect(
    camera.getByRole("region", { name: "your board" }),
  ).toBeVisible();
  await camera.mouse.move(720, 2);
  await camera.waitForTimeout(6000);
  // The board without the command bar, which shows the game's random id.
  await camera.screenshot({
    path: "test-results/front-table.png",
    clip: { x: 0, y: 46, width: 1440, height: 854 },
  });
  admin.close();
  admin2.close();
});

// join seats a guest without the test's request context, whose cookie jar
// would keep the guest's session and send it in place of the admin's.
async function join(game: GameMeta, name: string): Promise<Joined> {
  const res = await fetch(`${SERVER_ORIGIN}/games/${game.id}/join`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ invite_token: game.invite_token, name }),
  });
  if (!res.ok)
    throw new Error(`join failed: ${res.status} ${await res.text()}`);
  const cookies = res.headers.getSetCookie().map((c) => {
    const pair = c.split(";", 1)[0];
    const eq = pair.indexOf("=");
    return { name: pair.slice(0, eq), value: pair.slice(eq + 1) };
  });
  return { ...((await res.json()) as Omit<Joined, "cookies">), cookies };
}

// clientSession is what the join page stores (client/src/lib/session.ts).
function clientSession(s: Joined, name: string, gameID: string) {
  return {
    token: s.token,
    expiresAt: s.expires_at,
    playerID: s.player_id,
    gameID,
    principal: {
      role: "player",
      game_id: gameID,
      player_id: s.player_id,
      name,
      issued_at: new Date().toISOString(),
      expires_at: s.expires_at,
    },
  };
}
