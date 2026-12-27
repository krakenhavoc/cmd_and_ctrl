# Repository layout

The full package tree. The short version is in [AGENTS.md](../AGENTS.md) §3.
The ADR index and numbering rules are in [decisions/README.md](decisions/README.md).

```
cmd_and_ctrl/
├── PLAN.md              # the charter: what C2 is, who the beta is for, scope, goals
├── AGENTS.md            # the rules for agents working in the repo
├── DESIGN.md            # the UI design brief
├── Makefile             # top-level dev/test/lint targets
├── .devcontainer/       # Go + Node dev environment
├── server/              # Go game server (authoritative state, WebSocket + HTTP API)
│   ├── cmd/
│   │   ├── server/      # main package — serves :8080 with lobby + hub + cards routes
│   │   ├── bot/         # the Discord slash-command bot, a second systemd unit beside the server — see docs/discord-bot.md
│   │   ├── boteval/     # the bot evaluation harness: arena, suite and probe runs that need a model endpoint or the Scryfall dump (ADR 0052) — see docs/bot-testing.md
│   │   ├── mcpseat/     # local MCP seat: an MCP client plays a guest seat, badged as an AI agent (ADR 0122) — see docs/mcp-seat.md
│   │   ├── gamecli/     # dev WebSocket client for driving a game via v0 actions
│   │   ├── cardroles/   # weekly: Scryfall's Oracle Tags bulk file to data/scryfall/card-roles.json, each card's roles for the advanced stats (ADR 0217 §7)
│   │   ├── draftdataset/ # one set's 17Lands public game and draft datasets to rows of the live card-ratings shape (GIH WR, average pick, average seen), run by `scripts/draft-ratings-refresh.sh --from-dataset` (#5708)
│   │   ├── playrate/    # catalog coverage by EDHREC rank (top-N) and the missing top-1,000 list, read from the Scryfall dump (#3352)
│   │   ├── deletionscrub/ # takes the names of already-deleted accounts out of past games' files; run by hand, dry run by default (#7969)
│   │   ├── restorecheck/ # restore rehearsal and real-restore step: verify a restored tree, re-apply the account-deletion ledger (#3340)
│   │   ├── snapshotscrub/ # strips player data from a restore point before it joins the snapshot corpus (#522)
│   │   └── statsbackfill/ # computes game statistics for games that ended before the live hook, from their replays (ADR 0165 §6)
│   ├── internal/
│   │   ├── game/        # authoritative domain: Game, Player, Zone, Card, Turn, mutations
│   │   │   └── testdata/snapshots/ # the restore-point fixture corpus: v<N>/ generated and frozen per schema version, real/ scrubbed from cmd-dev (#522)
│   │   ├── protocol/    # v0 wire format types + ViewOfGame + FilterViewFor
│   │   ├── actions/     # action type enum + Dispatch(Game, Action) router
│   │   ├── legal/       # legal-move enumerator — the closed move list a bot picks from and the client's timing lookup (ADR 0033 §1)
│   │   ├── ws/          # gorilla/websocket hub, Room, RoomManager, per-viewer broadcast
│   │   ├── mcpseat/     # the MCP seat's library: eleven tools over stdio, Layer A imported from aiseat/rules, imports no server state (ADR 0122)
│   │   ├── aiseat/      # AI bot seats (S31): runner goroutine per bot, tiered policies, curated decks, announced improvisation — see docs/bot.md
│   │   │   ├── boardtext/ # the board half of the bot prompt as a pure Render(view, seat, opts): shared with the MCP seat (ADR 0122 §5)
│   │   │   ├── rules/     # Layer A: resolves a decision window outright when the rules already settle it (ADR 0033 §5)
│   │   │   ├── pinned/    # the heuristic and Layer A frozen at one commit (scripts/pin-heuristic.sh), the fixed opponent of `boteval strength` (#3615); generated, never edited by hand
│   │   │   ├── heuristic/ # Layer B: the rule-based policy, the `heuristic` tier and the fallback under every model failure; no network, no randomness; its switches are in config_<theme>.go
│   │   │   ├── model/     # Layer C: the model-backed policy and the funnel that keeps most windows away from it (ADR 0033 §5)
│   │   │   ├── deckprofile/ # the model tiers' prompt-cached view of a pre-built deck: decklist with oracle text and archetype plan
│   │   │   ├── tiers/     # builds the four difficulties (random, heuristic, assisted, strong) and their runner pacing (ADR 0033 §6)
│   │   │   ├── budget/    # the spend guard every hosted-model call goes through (#2980)
│   │   │   ├── decisionlog/ # one JSONL file per game: what each bot seat was asked, what it decided, what happened to the answer
│   │   │   └── suite/     # the labelled position suite: frozen decision windows with a human's answer, scored against a policy
│   │   ├── botarena/    # headless bot-vs-bot games and their report, behind `boteval arena` (ADR 0052 decision 4); outside aiseat/ because aiseat may not import internal/game
│   │   ├── gamestally/  # the bot games-played tally (#8662): one CSV per arena or strength run in docs/bot-measurements/games-tally/, summed by `boteval tally`
│   │   ├── auth/        # pluggable Authenticator interface + MemoryAuthenticator + HTTP middleware
│   │   ├── lobby/       # GameMeta registry, invite flow, lobby HTTP handler, WSAuthorizer, deck upload
│   │   ├── adminview/   # the admin views' read side: every SQL statement behind /admin/users* and /admin/games* (SELECT only, guarded by a test), their response types, and pure merges with the lobby's live tables; imports no lobby or ws (ADR 0124)
│   │   ├── cards/       # Scryfall index (streaming load) + disk-backed image cache + /cards routes; card roles (roles.go, roles_overrides.go, ADR 0217 §7)
│   │   │   ├── effects/  # the card catalog (package effects): Spec, Register, Lookup, every seam and shared helper, and the card files listed in core_cards.txt. Split by #5906 (ADR 0225):
│   │   │   │   ├── shards.txt      # the frozen range table: which card shard and test package a file name belongs to
│   │   │   │   ├── core_cards.txt  # the card files that stay in the core because other files use their helpers (written by the split)
│   │   │   │   ├── cards/          # package cards, the aggregator: links every shard and tells the core the catalog is whole; import it for its side effect wherever the whole catalog is read
│   │   │   │   │   └── <shard>/    # package cards<shard> (37 shards, a … x, by file-name range): card files only, one init() each, qualified calls into the core
│   │   │   │   ├── effectstest/    # test helpers lifted out of the old _test.go files (NewCatalogGame, …) and the flat view the source-scanning tests read
│   │   │   │   ├── tests/<id>/     # package tests<id> (23 packages, a … u, by file-name range): the catalog's tests, plus a generated main_test.go
│   │   │   │   └── testdata/       # legacy_trigger_builds.txt, the ratchet list one catalog test reads
│   │   │   ├── coverage/ # measures the live catalog; fails CI when the coverage docs or a card's Caveats stop being true
│   │   │   ├── tokenart/ # resolves a Scryfall token printing for a token about to be created, so the client can draw it; the seam that lets internal/game reach the index without importing it (ADR 0078)
│   │   │   └── oracletext/ # reads printed Oracle text: the comparison form coverage's drift guards use, and the catalog row → printed ability map behind a stack item's ability_text (#3830)
│   │   ├── catalog/     # /catalog routes (public) — what the engine automates + how completely (ADR 0042)
│   │   ├── roadmap/     # the curated registry of keywords, mechanics and engine seams behind the public roadmap; generates docs/engine-seams.md's open table (ADR 0092) and its closed list from docs/engine-seams/closed/ (#1461)
│   │   ├── playmat/     # a signed-in person's playmat (ADR 0128): decode + re-encode, SSRF-guarded link fetch, uuid-keyed files, users.playmat_id
│   │   ├── netguard/    # the outbound guard for an address a person chose: https only, public unicast checked at dial time (DNS rebinding), no redirects, timeout and body cap; AddrAllowed is shared with playmat (ADR 0182 §3)
│   │   ├── modelkeys/   # a signed-in person's own model key for their AI seats (ADR 0182, migration 0025): provider allowlist, sealed store, the seat client with the owner's limits and fixed failure sentences
│   │   ├── bugstore/    # bug-report artifacts: reporter screenshots (public, Camo-reachable) + pinned replays (admin-only)
│   │   ├── deck/        # decklist parsers (Moxfield, plain text) + Commander validation
│   │   ├── decks/       # the pre-built deck catalog any seat can pick, with each deck's format
│   │   ├── decklibrary/ # a signed-in person's saved decks, stored as the pasted text (ADR 0051 decision 7)
│   │   ├── deckcoverage/ # a decklist's coverage report: every card bucketed manual / unreviewed / caveats / automated / no_effect (ADR 0095)
│   │   ├── deckrequests/ # which GitHub issue tracks each requested deck, and who asked when (ADR 0095, migration 0006)
│   │   ├── cubes/       # a signed-in person's saved cubes (migration 0039): a named card list read by the deck importers, its check against the catalog (every card Full, singleton unless waived, at most 1,080 cards), the store behind /me/cubes, and ForgetAccount for account deletion; a draft deals one through draft.CubeSource (ADR 0222 §8, ADR 0149, #5441)
│   │   ├── draft/       # the booster draft: seats, packs from draftpacks on a seed, pick one and pick two, passing left-right-left, the pick timer, the Picker that picks for a seat no person is choosing for, the draft bot behind it (a rating per card from the index and the catalog's declared Purpose in `rating.go` and `facts.go`, `BotPicker` in `picker.go`, `BuildDeck` in `botdeck.go`; ADR 0222 §7, #5439) and the per-seat view that holds only the viewer's own pack and picks; in memory only, registered in lobby/drafts.go (ADR 0222 §5, #5438)
│   │   ├── drafthistory/ # a signed-in person's finished drafts (migration 0038): the set, the date, their picks, their deck and each round's result, read back at GET /me/drafts; ForgetAccount is account deletion's part (ADR 0222 §9, ADR 0149, #5440)
│   │   ├── draftpacks/  # a pack for one set, built to the draftable booster of the set's era (play booster or draft booster), from the Scryfall dump, which sets are draftable (every pack card Full in the catalog) and the public GET /draft/sets (ADR 0222 §4, #5437)
│   │   ├── draftratings/ # 17Lands' games-in-hand win rate per card, one embedded file per set (`data/<set>.json`, written by `scripts/draft-ratings-refresh.sh`): a card's rating and its letter tier from its set's own spread, found by oracle ID or name; what the draft shows beside a card and the bots draft by, with credit to 17Lands (ADR 0222 §7, #5703)
│   │   ├── users/       # people and their identities: a users row minted with our own uuid, an identities row per Discord login (ADR 0051 decision 2)
│   │   ├── discord/     # Discord sign-in (OAuth and identity fetch), the avatar cache, DMs and the bug-report forum mirror
│   │   ├── bot/         # the slash-command half of the Discord integration, run by cmd/bot
│   │   ├── notify/      # Discord DM notifications for an away player (ADR 0162)
│   │   ├── github/      # a minimal GitHub REST client: file an in-app report as an issue, read and comment on a deck request (ADR 0095)
│   │   ├── shoplinks/   # the operator's shop link templates, one environment variable per retailer (ADR 0179)
│   │   ├── supportlinks/ # the operator's optional Ko-fi and Patreon links, served on GET /config (#3558)
│   │   ├── gamestats/   # a finished game's statistics record (ADR 0165): Compute from the final view + the whole log (protocol.FullLogOf), and the store behind migration 0023's three tables
│   │   ├── replayfile/  # a replay log on disk: plain JSONL while a table can write it, zstd after (#7511); every reader opens it here
│   │   ├── usersettings/ # a signed-in person's synced settings: one JSON object, 32 KiB cap, If-Match revision (ADR 0110 §4, migration 0008)
│   │   ├── tablesetups/  # the last setup each person started a table with: settings, bots, tablemates (ADR 0110 §5, migration 0008)
│   │   ├── moderation/  # the name and chat filter: a hand-kept denylist (denylist.txt) with normalisation, masking for chat, refusal for names, and the folded key a guest block uses; a test holds it clear of every card name (#2984, ADR 0075 §2.6)
│   │   ├── linkedroles/ # Discord Linked Roles (ADR 0163): link a grant, the stats query, the post-game push worker, emptying a deleted account's connection
│   │   ├── pods/        # pods: a named group with one owner, friend invites, the invite link, leaving, removal and the limits (ADR 0220, migration 0033); ForgetAccount for account deletion
│   │   ├── schedule/    # scheduled tables: a plan until its doors open, the list of seats and the waitlist in order, the holds after doors-open, the limits and the sweep (ADR 0215, migration 0034); ForgetAccount for account deletion. lobby/schedule.go opens the tables and runs the holds
│   │   ├── presence/    # presence heartbeats, in memory only (ADR 0213 §6, slice 4); the presence itself is lobby/presence.go
│   │   ├── social/      # friends, requests, personal blocks and the two social settings (ADR 0213 §2, §3, migration 0032); Blocked / BlockedWith for other packages (pods, ADR 0220 §6)
│   │   ├── accountdelete/ # self-serve account deletion (ADR 0149, migration 0015): one SQL transaction, the tombstone, and Inventory — every column with its deletion treatment, held to the live schema by a test
│   │   ├── snapshotscrub/ # the scrubber behind cmd/snapshotscrub: generic-JSON rewrite, refuses snowflakes and emails (#522)
│   │   ├── capacity/    # the server's caps and their defaults: weighted table load, WebSocket connections, creation rates; policy and arithmetic only, the lobby and hub enforce them (ADR 0148)
│   │   ├── contain/     # recovering a panic, loudly: the switch only main.go turns on, the log line and the metric; the room, lobby and bot runner decide what becomes of the table (ADR 0244)
│   │   ├── metrics/     # Prometheus metrics on our own registry, served on a loopback-only listener; route-pattern HTTP labels, closed label sets guarded by a test (ADR 0123)
│   │   │   └── metricstest/ # test helper: a metric family's summed value for before/after deltas, and the names a set of collectors can report
│   │   ├── docsguard/   # tests only: ADR numbering, the size of AGENTS.md, the CI shard list and other docs/ guards
│   │   ├── util/        # small shared helpers: appenv (the dev-only gate), clientip, envflag, ratelimit, redact, token
│   │   └── db/          # persistent SQLite store (ADR 0051): open, WAL, the migrations runner and the backup timer
│   ├── Makefile
│   └── .golangci.yml
├── client/              # TypeScript + Svelte 5 + Vite
│   ├── src/
│   │   ├── App.svelte   # router shell
│   │   ├── main.ts
│   │   ├── app.css
│   │   ├── lib/         # protocol types, WebSocket client, session, api, hash router, labels.ts
│   │   │   ├── components/ # the shared Svelte components: board, panels, pickers, dialogs
│   │   │   ├── fx/        # table effects: signature scenes for named cards, tints and voice cues (ADR 0209)
│   │   │   ├── hints/     # the first-use hint runtime that collects every `*.hint.ts` (ADR 0125 §3.2)
│   │   │   └── test/      # test-only stubs and harnesses; never ships
│   │   ├── routes/      # one Svelte page per route: FrontPage, Lobby, Join, Game, Decks, Catalog, Roadmap, Stats, Pods, Friends, Draft, DraftSets, MyDrafts, MyCubes, Admin, Privacy, …
│   │   └── sw/          # the service worker (ADR 0031)
│   ├── public/          # static files: card backs, fonts, icons, the web manifest, sounds and voices
│   ├── tools/           # dev tools that never ship: the fx preview harness (fx-preview/, `npm run fx-preview`, #4868) and the icon and card-back generators
│   ├── index.html
│   ├── vite.config.ts
│   ├── vite-plugin-sw.ts # builds the service worker and its precache list
│   ├── vitest.config.ts
│   ├── svelte.config.js
│   ├── tsconfig.json
│   ├── eslint.config.js
│   └── package.json
├── scripts/             # go-docker.sh (Go without a local toolchain), scryfall-refresh.sh (weekly), backup-offsite.sh and restore-rehearsal.sh (backup timers), the CD and release helpers, nightly-tracker.sh (an issue per red nightly job), ci-test-shard.sh (which packages each `server-test` shard runs, #2766), go-test-parallel.sh (one package on every core) + one-off tools; each is in docs/commands.md
│   ├── cost/            # the project cost tracker behind `make cost-*` (Python)
│   └── split-effects/   # the Go tool behind split-effects.sh that splits the card catalog and places new files (ADR 0225)
├── tests-e2e/           # Playwright end-to-end specs (see its README.md)
├── deploy/              # Caddyfile and the systemd units for the bot, the backup and the restore rehearsal (see deploy/README.md)
│   ├── alloy/           # the Grafana Alloy config and unit drop-in CD installs on both app hosts (ADR 0123)
│   └── monitoring/      # alert rules (+ promtool tests in rules/tests/) and Grafana dashboards the monitoring VM syncs from main (ADR 0123) — see docs/monitoring.md
├── data/                # runtime state (gitignored): Scryfall cache, snapshots, images
└── docs/
    ├── protocol.md      # v0 wire format spec
    ├── lobby.md         # lobby HTTP API reference
    ├── bot.md           # AI bot seat — user-facing guide (S31)
    ├── bot/             # how the heuristic decides, one file per entry (#8235)
    ├── labels.md        # the contract labels, generated from client/src/lib/labels.ts (ADR 0125 §2)
    ├── engine-seams/closed/ # one fragment per closed seam; CI generates engine-seams.md's Closed list from them (#1461)
    ├── adding-cards.md  # the catalog card guide: recipes for cards, mechanics and engine seams (moved out of AGENTS.md §7, #1747)
    ├── sprints.md       # sprint plan
    └── decisions/       # ADRs; the index and numbering are in docs/decisions/README.md
```
