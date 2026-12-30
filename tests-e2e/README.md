# tests-e2e — Playwright end-to-end tests

End-to-end tests for the cmd_and_ctrl sandbox client. Drives the real
Go server (`server/cmd/server`) and the real Vite dev server
(`client/`) through a headless Chromium.

## What's here

```
tests-e2e/
├── playwright.config.ts   # spawns server + client, shared fixtures
├── package.json
├── tsconfig.json
└── tests/
    ├── arrival-ring-4711.spec.ts # #4711: a "new" ring on an opponent's arrival frames what is on screen of its card, follows it when the back row moves with no frame or resize, and its tag meets no group label, at 1366x768, 1280x720 and 1920x1080
    ├── auth.spec.ts           # admin login, logout, invite-URL paste
    ├── away-seat-3337.spec.ts # ADR 0177: a closed page shows offline, the host is offered a way on after the away time (1 minute here): keep waiting, a bot, the player taking it back; and conceding for them
    ├── board-expand-2208.spec.ts # ADR 0120: a seat's board expanded over the table (peek, pin, pick, Escape)
    ├── board-layout.spec.ts   # HTML/CSS board: zones, pile buttons, draw-to-hand
    ├── board-pick-2880.spec.ts # #2880: a sacrifice picked by clicking the creature on the board, confirmed in the dock
├── bug-report-board-shot-4116.spec.ts # #4116, ADR 0017 §13: the report form's unticked "include a picture of the board" box takes a picture of the table in the browser, leaving the form out, and sends it as an ordinary attachment beside a picked image; unticked, no picture goes
    ├── cast-anyway-2188.spec.ts # ADR 0118 §2: Cast anyway (pay on paper) asks first, casts it paid on paper, logs it
    ├── combat-damage-2956.spec.ts # ADR 0147: a double-blocked trampler's sheet opens on lethal-each-and-the-rest-over, the blockers tick on the board; with Auto-assign on, nothing is asked
    ├── combat-strike-2614.spec.ts # ADR 0134: an attacker's copy lunges and is gone in 2 s, none with combat motion off; first strike before regular, a double block lunged at once, trample's streak, blockers crumbling
    ├── deck-fixture.ts        # minimal legal Commander deck (Kenrith + 99 Plains)
    ├── discard-x-6145.spec.ts # #6145: Channeled Force's "discard X cards": X is asked first although the mana cost has none, then the discard picker asks for exactly X cards; on the stack with X = 2 and two cards in the graveyard
    ├── dock-avatar-4069.spec.ts # #4069: at four seats the tall declare-attackers dock leaves your avatar and life visible at 1024x768, 1366x768 and 1920x1080; opening an opponent's expanded board logs no "ResizeObserver loop" error
    ├── emperor-8605.spec.ts   # #8605, ADR 0250 §7: an Emperor table made in the create form, six seats filled and started; on the row and quadrant layouts at 820 and 1440 px every one of the six avatars is on screen and clear of the dock and each other, and each opponent wears its range mark (Can attack, In range, Out of range) against the viewer (CR 801.2, 809.3c)
    ├── star-8524.spec.ts      # #8524, ADR 0252 §5: a Star table made in the create form, five seats filled and started; on the row and quadrant layouts at 820 and 1440 px every one of the five avatars is on screen and clear of the dock and each other, each seat's star_enemies are the two seats not beside it, and each opponent wears Enemy or Ally against the viewer
    ├── entry.spec.ts          # invite page: table preview, full table, spectator link
    ├── env.ts                 # shared constants (admin token, etc.)
    ├── final-board-4912.spec.ts # #4912: a departed seat's tombstone carries a Final board button, on screen and not covered, that opens the read-only final board (battlefield, hand, graveyard, command zone) at 2, 3 and 4 seats and 1280x720, 1366x768 and 1920x1080, and again after a reload
    ├── dropped-and-watching-9130.spec.ts # #9130: a sideboard swap made with the connection down is saved on the way back; #9133: the opening hand's lines clear each other at 1280x720; #9134, #9135: a spectator reads who the table waits for and sees every land
    ├── friends-3313.spec.ts   # ADR 0213 slice 3: the header's Friends drawer (Requests, Friends, Played with; Accept and Add friend), #/friends (a block asks first, a setting saves on change), History's With people and With friends; no sideways scroll at 1440 and 820 px
    ├── free-cast-hand-3270.spec.ts # #3270: "cast a spell from your hand without paying its mana cost" (Surtland Elementalist): the pick starts the cast at once, a sorcery in the declare attackers step included; none casts nothing
    ├── full-game.spec.ts      # 2-player game: join → upload → start → mulligan → turns
    ├── game.spec.ts           # game route WS handshake
    ├── join.spec.ts           # invite-link → join flow
    ├── land-menu-2960.spec.ts # #2960: a land's ability menu is visible and clickable at 1280x720 and 1998x716; seven lands each keep a clickable tile
    ├── land-strip-reach-4866.spec.ts # #4866: on a crowded board with fifteen lands, every land on every seat's strip (an across-table seat's included) can be scrolled into view, at 2, 3 and 4 seats and 1280x720, 1366x768 and 1920x1080
├── library-top-4127.spec.ts # #4127: a playable library top (Bolas's Citadel) is offered on a card-sized peek raised off the pile, its cast button 26px tall and not under the dev dock, at three viewports; a click starts the cast
    ├── legal-highlights-1789.spec.ts # ADR 0105 ready rings: lit on your main phase, dark on theirs
    ├── lobby-api.ts           # thin HTTP wrapper for test setup shortcuts
    ├── lobby.spec.ts          # admin lobby create / list / refresh / table cards
    ├── mulligan.spec.ts       # keep / mulligan dialog + the opening-hand roll call
    ├── no-interaction-10109.spec.ts # #10109: the dock's No interaction toggle passes through an opponent's Think Twice with Counterspell in hand, stays pressed into the next turn, and the n key turns it off
    ├── oathbreaker-8522.spec.ts # #8522, ADR 0249: an Oathbreaker table made in the create form; a pasted Commander list gets the one "isn't an Oathbreaker deck" message, the Oathbreaker list seats; the signature spell cast from the castable strip goes home with its own "+2" tax chip
    ├── opp-clip-2961.spec.ts  # #2961: an opponent's creatures keep their P/T badge inside their panel at 1280x720 and 1600x900
    ├── tall-stack-10138.spec.ts # #10138: ten Shivan Dragon pumps on the stack; Resolve all, pressed by both players, clears them with the Bolt holder never asked, and a Stop here on the 4th from the top stops there
    ├── two-headed-block-9340.spec.ts # #9340: at a Two-Headed Giant table a defender blocks a creature attacking their teammate from the page, one creature by clicking the board and one from Show as list
    ├── two-headed-second-seat-9322.spec.ts # #9322: at a Two-Headed Giant table the team's second player, on default settings, is stopped in their main phase and attack: they play a land and attack from the page while the first player attacks with nothing; both teammates wear the turn bar and the log's turn line names both
    ├── two-headed-team-turn-9339.spec.ts # #9339: one shared Two-Headed Giant turn from both teammates' browsers: the first player attacks, their teammate joins the attack, nothing is announced until both have declared, and both hits land on the other team's shared life
    ├── two-sacrifices-9764.spec.ts # #9764: Deadly Dispute with Silverquill out asks for its own sacrifice, then casualty's without the creature already picked; both in the graveyard with the spell and the copy trigger on the stack
    ├── type-groups-4087.spec.ts # #4087: a labelled group per permanent type (creatures, lands, planeswalkers, battles, artifacts, enchantments); walkers and battles never overlap, show a readable loyalty pip and (#4946) sit inside their row on both sides, an across-table seat's included, at 2, 3 and 4 seats and 1920x1080, 1366x768 and 1280x720
    ├── phone-cmd-toggle-10281.spec.ts # #10281: on a phone your command-zone chip stays clear of your exile pile (tile, label and count) at a free-for-all and a Two-Headed Giant table, at 360x780, 390x844 and 412x915; so does the widest chip ("exile" and an "N ready" badge, a ready-coloured dot on a team table's half-width panel)
    ├── playmat-shape-3934.spec.ts # #3934, ADR 0128 §12: a playmat is shown whole (contain, centred) over a blurred backdrop that is its seat's battlefield box, at 2, 3 and 4 seats and three viewports
    ├── outside-game-3833.spec.ts # #3833, #4054, #4109: a seated sideboard has no pile in the rail but a read-only Sideboard tab in its owner's zone browser (none for a seat without one); hovering an adventurer lists the creature and its Adventure with no ?face=1 scan
    ├── pods-4880.spec.ts      # ADR 0220 slice 3: #/pods (invites, pods, the nav link), a pod's page (the friend picker, the invite link shown once, Remove with Also make a new invite link, Leave), the invite link page (preview and Join, a dead link, the signed-out line); no sideways scroll at 1440, 820 and 390 px
    ├── players.ts             # shared joinAsPlayer (invite flow → seated on the game route)
    ├── rebound-3490.spec.ts   # #3490: rebound (Quantum Misalignment) end to end on default settings: exiled, the upkeep offer in the upkeep after a discard-ended turn, "Cast it free" opens targeting with nothing passing under it, cast free, into the graveyard
    ├── s19-deck-fixture.ts    # two 100-card decks built around the S19 trigger cards
    ├── s19-helpers.ts         # S19 game setup via admin WS (join, decks, keep_hand)
    ├── s19-triggers.spec.ts   # S19 triggered abilities: chooser modal, targets, resolution
    ├── skipped-first-target-4497.spec.ts # #4497: Meager Meal cast with its "up to one target creature" left empty (Done with nothing picked), the opponent picked for "target player": on the stack at slot 1, and they gain 2 life
    ├── smoke.spec.ts          # router + entry pages + healthz
    ├── stats-pages-4880.spec.ts # ADR 0217 slice 6: a shared stats link opens signed out and read-only, a revoked one says so; #/stats shows the opt-in while advanced stats are off, then the overview, its filters and the share dialog; no page scroll at 1440, 820 and 390 px in a dark and the light skin
    ├── stats-deck-4880.spec.ts # ADR 0217 slice 6 part 2: a deck's stats page: the overview's Decks row opens it, the mana curve over the land curve, dead cards, the version picker and filters; the opt-in while advanced stats are off; a shared deck page is read-only and signed out; no page scroll at 1440, 820 and 390 px in a dark and the light skin
    ├── stack-ability-4043.spec.ts # #4043: Lightning Storm under a response; the lower card's bolt button on the pile's strip activates the storm's discard ability at 1024x768
├── stack-divide-4114.spec.ts # #4114: a divided effect (Arc Lightning 2 and 1 at two players) names each target's share on the stack row and on a badge on each targeted player
    ├── stack-hold-2204.spec.ts # ADR 0119 §2: an opponent's item stays up for the stack hold
    ├── target-player-reach-4435.spec.ts # #4435: with Lightning Bolt's prompt open at four seats, in all three table layouts and three sizes, every legal player (a hand-covered avatar included) is a button in the prompt; pressing one casts the Bolt at them
    ├── two-devices-8774.spec.ts # #8774, #8775, #9317: one seat on two devices, the second one slow and with another trigger-order setting: the turn still stops in main, and the setting is sent once; #9317: only the device used last passes, so the other leaves its pin alone
    └── zone-browser.spec.ts   # graveyard / exile modal behind the pile chips
```

## Setup

First-time setup installs Playwright, downloads the Chromium binary
(~150 MB), and pulls the system shared libraries Chromium needs:

```bash
cd tests-e2e
npm install
npx playwright install --with-deps chromium   # requires sudo
```

If you don't have sudo, swap `--with-deps chromium` for plain
`chromium` and install the system packages yourself — on Debian /
Ubuntu that's:

```bash
sudo apt-get install -y libnspr4 libnss3 libasound2t64 \
  libatk1.0-0t64 libatk-bridge2.0-0t64 libcups2t64 \
  libxkbcommon0 libxcomposite1 libxdamage1 libxfixes3 \
  libxrandr2 libgbm1 libpango-1.0-0 libcairo2
```

Go is expected to be on `PATH` — the config runs `go run ./cmd/server`
unless `CMDCTRL_E2E_SERVER_BIN` names a server binary built beforehand
(the nightly builds one first, so the compile does not count against
the 120 s webServer timeout).

The `full-game.spec.ts`, `board-layout.spec.ts`, and S19 trigger
suites import decks against the Scryfall bulk dump. Make sure
`<repo>/data/scryfall/default-cards.json` exists before running
them — see `scripts/scryfall-refresh.sh` if it's not there yet. The
remaining tests run without card data.

## Running

```bash
cd tests-e2e
npm test                    # headless
npm run test:headed         # watch the browser
npm run test:ui             # Playwright's UI mode (best for debugging)
npm run report              # open the last HTML report
```

The config starts both the Go server (:8080) and the Vite client
(:5173) as `webServer` entries. With `reuseExistingServer: true`
(default outside CI) it'll attach to anything already running on
those ports, so you can iterate against a long-lived dev stack.

`CMDCTRL_DEV_SERVER_PORT` and `CMDCTRL_DEV_CLIENT_PORT` move the two
ports (`tests/env.ts`; `client/vite.config.ts` reads the same pair, so
its proxy follows the server). The nightly sets them per shard: it
runs the suite as four jobs, `npm test -- --shard=<i>/4`, each with
its own server and client, because the self-hosted runners share one
host (#2661). `workers: 1` still holds inside each shard.

## Design notes

- **Admin token matches `make server-dev`.** Both `playwright.config.ts`
  and `tests/env.ts` use `dev-admin-token-not-for-production` — the
  same default `server/Makefile` picks when `CMDCTRL_ADMIN_TOKEN` is
  unset. Run the dev server normally and the tests attach to it.
- **Single worker.** Lobby state is a process-global map on the
  server; parallel workers would race on game IDs. Once the server
  gains per-test namespacing we can raise this.
- **API helpers for setup, UI assertions for the test.** The
  `lobby-api.ts` wrapper mints admin sessions and creates games over
  HTTP; the actual assertions still run through the browser. This
  keeps tests fast without sacrificing UI coverage.
- **Scryfall data needed only by the deck-driven suites.** Most tests
  avoid paths that depend on the `default-cards.json` dump, and deck
  validation itself is covered by the server's Go tests. But
  `full-game.spec.ts` and `board-layout.spec.ts` each import a deck,
  and the S19 trigger suite uploads two 100-card decks against the
  bulk index — those need `data/scryfall/default-cards.json` present.
- **Rate limits are relaxed for the spawned server.** The config sets
  `CMDCTRL_DEV_RELAX_RATE_LIMITS=1` so serial suites that mint many
  sessions (S19 spins up a fresh 2-player game per test) don't trip
  the lobby join/login limiter between tests. If you attach the suite
  to an already-running dev server instead, start that server with the
  same variable set.

## Adding tests

- Keep tests independent — every test should set its own session up
  via the login UI or by seeding `localStorage`, and should never
  rely on state from a previous test.
- Use `{ page, request }` together when a test needs both the browser
  and a side-channel (e.g., read an invite token that the UI only
  flashes briefly).
- Prefer role-based selectors (`getByRole("button", { name: "create" })`)
  over CSS selectors; the styles move, the labels rarely do. Better
  still, prefer a selector the app already had to get right for
  accessibility: a modal's `aria-labelledby` heading, a panel's
  `role="region"` + `aria-label`, a pile chip's `aria-label` count.
  Those are contracts; class names and copy are not.
- Watch for accidental substring matches. `getByRole`'s `name` is a
  case-insensitive SUBSTRING match by default, so `{ name: "Sol Ring" }`
  inside the zone browser also matches "move Sol Ring to hand" and its
  two siblings — pass `exact: true` when you mean the card itself.
  More than one thing on the table carries `role="dialog"` (the prompt
  modal, the zone browser, the targeting banner), so always name the
  dialog you mean.
- **The admin WebSocket is not a player's browser.** The S19 helpers
  observe the authoritative snapshot, which is ahead of every page. A
  click on something that is on screen either way — a battlefield card,
  a pile chip — has no actionability wait to save it: if the page has
  not entered targeting mode yet the click is silently swallowed and
  the test hangs until it times out. Gate board clicks on a UI signal
  from that player's own page (`waitForPickTarget` waits for the
  targeting banner). Clicks on modal buttons are fine — the button
  does not exist until the modal renders.
- **Seeding a card by drawing changes the library.** `seedHandWithCard`
  draws until the named card surfaces, because library contents are
  redacted on the wire (CR 400.2). On an unlucky shuffle that empties
  the deck. Any assertion downstream of "search your library" or
  "draw N" must restock first (`returnToLibrary`) or it is really
  testing deck order.

## The front page's screenshot

`front-shot/` is not a test. It lays out a four-player table and photographs it
for the site's front page. Run it again when the board's look changes:

```
npx playwright test -c front-shot.config.ts
python3 ../client/tools/front-table.py
```

It needs a server with the Scryfall index and network access to
`cards.scryfall.io`.
