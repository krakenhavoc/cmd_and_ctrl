# AI bot seat: the harness and its test knobs

The commands and the whole-game test gates for the bot seat. The seat itself is in [bot.md](bot.md).

## boteval commands

- `boteval suite run [--dir DIR] [--policy heuristic|assisted|strong] [--max-think 20s] [--think] [--max-tokens N] [--note text] [--parallel N] [--out report.json] [--md]` — asks a policy every labelled position in `server/internal/aiseat/suite/testdata/positions/` and reports agreement overall and per tag, plus reject-hits, malformed replies, out-of-range indices and timeouts. Exits non-zero on a gated miss. The `heuristic` run is also an ordinary Go test and runs on every CI run.
- `boteval suite harvest --from 'dir/*.decisions.jsonl' --to inbox/ [--escalated] [--disagree] [--fallback a,b] [--layer A,B,C] [--seat 0,1] [--tag block,attack] [--limit N] [--seed N]` — pulls candidate windows out of decision logs into an inbox of UNLABELLED positions. Deterministic under `--seed`.
- `boteval suite render --pos path/to/position.json [--deck ID]` — prints the exact prompt a model would see for one position and the move list with `<- accept / reject / heuristic / model@capture` markers. This is the labelling screen. See [docs/bot.md](bot.md#position-suite).
- `boteval arena … --pressure` and `boteval pressure [--watch K] [--name label] [--json] dir/*/games.jsonl` — per-seat pressure at a four-seat table (#8030). `--pressure` records, per turn, the attackers, damage, drained life, removal and targeting each seat aimed at each other seat, beside TableThreat's leader and each seat's `Weights.Threat` leader (the seat `leaderBoost` and the attack focus aim at) read off the turn's first decision view; it changes no decision. `boteval pressure` sums the records with contestant K as the watched seat (with `--rotate` it sits in every chair): a row per seat by its place after the watched seat, the share of attackers aimed at each threat read's leader, how often the life-lost premium alone made a seat the Threat leader, the leader's harm share by how far it leads, and the dogpile rounds (three or more seats attacking, all at one seat) with their seeds. It skips a game that didn't seat four and says how many (#9048); an Emperor table's harm between teammates is the arena report's teammate fire. A removed or targeted permanent is charged to the player who controlled it, from its entry or its last control change, not to its owner. `pressure.go`, `pressure_report.go` in `internal/botarena`.
- `boteval arena … --archenemy N` — every game an Archenemy table (ADR 0231), as `--planechase` makes a Planechase one: `N` is the 1-based chair that is the archenemy (with `--rotate` each contestant takes it in turn) or `-1` for a random one, and the scheme deck is dealt from the dump's schemes. Needs `--dump`. The lobby still refuses the option (ADR 0231 §1: the team map isn't built), so the opposing seats are ordinary opponents of each other at these tables; the arena seats it anyway to measure the engine half and the bot at it (data117).
- `boteval strength [--tables curated|wide|precon|all|synthetic|LIST] [--seeds N] [--baseline heuristic-pinned] [--current heuristic] [--fail-elo N] [--no-games] [--out DIR]` — today's heuristic against the one pinned at `pinned.Commit`, and the strength suite's pass rate by area for both. `--current` seats another heuristic arena contestant in today's place (`--current heuristic-lookahead --baseline heuristic` is a head to head of a switch, #6642), in the games and the suite alike; before #9153 the suite ignored it, so older "switch off" suite figures may be "on". See [Strength against the pinned baseline](#strength-against-the-pinned-baseline-3615-s75).
- `boteval arena --seats a,a,b,b … --two-headed-giant`: Two-Headed Giant tables, with a team tally and teammate fire. See [bot/8521-the-teammate.md](bot/8521-the-teammate.md).
- `boteval arena … --star`: Star tables (5 seats, ADR 0252 §6): how games ended, attacks at enemies vs allies.
- `boteval arena --seats a,a,a,b,b,b … --emperor`: Emperor tables (six seats, ADR 0250), with the same team tally and teammate fire; `--rotate` swaps the teams' sides and turns the emperor's chair over six games. `--emperor-team-size N --emperor-teams M` plays CR 809.6's larger layouts (ADR 0250 §12), which the lobby doesn't offer yet; rotation then cycles over N × M games. See [bot/8523-the-emperor.md](bot/8523-the-emperor.md).
- `boteval arena --seats a,b,c,d [--decks …] --games N --rotate --out DIR [--think] [--max-tokens N]` — headless bot-vs-bot games with the report block ADR 0052 asks every bot PR to carry: win rate with a **Wilson 95% interval** against the table's null rate (1/seats), per policy and per policy-and-deck, ADR 0126's Cards section (each card's offers and uses, the `never` list, the A2/A3 canaries), the funnel's layer/escalation/timeout counters, and decision + model-call latency tails. Rotation seats contestant `k` at position `(k+i)%n` in game `i`, so turn order cancels. `heuristic-baseline` seats the heuristic frozen before S66 (`heuristic.BaselineConfig`, an arena name only). A model tier with **no endpoint is refused, not downgraded** (an `assisted` seat with no client plays the heuristic under a model tier's name). A stall is **reported, not fatal**. Artifacts land in `<out>/<RFC3339 start>/`: `summary.md`, `summary.json`, `games.jsonl` (streamed per game), `decisions/`, `replays/`. Wall clock: ~0.2 s per two-seat heuristic game, ~3.5 s per four-seat curated-deck game, 5–15 min per game with one local-model seat. See [docs/bot.md](bot.md#arena).
- `boteval tally [--md] [--backfill]`: the games-played total. Each `arena` and `strength` run that plays a game adds a file (`--no-tally` skips it). See [games-tally.md](bot-measurements/games-tally.md).

## Adding a switch, a miss or a measurement

Each of these used to be an edit to one line or one file end that every other
bot branch edits too. They no longer are (#7514, #7515, #8003):

- **A switch goes in its theme's file**, `config_<theme>.go` in
  `aiseat/heuristic/`: a field in the struct, a line in the defaults and one in
  the baseline. Put it beside the switches it is related to, not at the end,
  where the next branch adds too. `scripts/split-heuristic-config.py --list`
  prints every theme and its fields. `Config` (`config.go`) embeds the themes, so
  code still reads `cfg.<Switch>`, and `TestConfigIsItsThemes` fails on a field
  added to `Config` itself. Git merges these files by keeping the lines both
  sides added (`.gitattributes`), so two branches that add at one place no longer
  conflict; if both changed the same switch, the build or
  `TestThemeFilesAssignEachFieldOnce` fails and says which.
- **A branch from before the split** that added switches to `heuristic.go` stops
  there on `git merge origin/develop`, and so does a cherry-pick or rebase of its
  commits onto develop. Run `scripts/split-heuristic-config.py --carry` at each
  stop. It moves the branch's switches to their theme files and merges the rest
  of `heuristic.go`; what it can't decide it prints as `BY HAND`. Resolve any
  other file as usual, then `git add` and commit, or `--continue`.
  `--theme <Switch>=<theme>` overrides its choice of theme.
- **A switch needs no arena variant.** Any bool in `heuristic.Config` is a
  contestant by its field name: `heuristic-without:BlockCalmTrade` is today's
  heuristic with it off, `heuristic-with:PriceRampCurve` with it on, and `+`
  joins several. `boteval strength --baseline heuristic-without:<Switch>` is the
  head to head a new switch needs. The hand-registered names still work; don't
  add more, nor to the `--seats` help or its row in [bot.md](bot.md).
- **A known miss is a file**, `testdata/strength/known-misses/<position id>.txt`.
- **A measurement is a file** in [bot-measurements/](bot-measurements/README.md).
  The older ones, once sections of this page, are listed in
  [moved.md](bot-measurements/moved.md). `TestBotTestingMDStaysSlim` caps this
  page's size, so a measurement added here fails CI.

## Strength against the pinned baseline (#3615, S75)

Several routines change the heuristic at once. `boteval strength` is the
measurement they share: it says whether today's heuristic plays better
than a FIXED earlier one, and in which area it misses. Results of the
first runs, and what they found, are in
[bot-strength-3615.md](bot-strength-3615.md).

**The pinned baseline.** `server/internal/aiseat/pinned/` is a frozen
copy of `aiseat/heuristic` (Layer B) and `aiseat/rules` (Layer A) at one
develop commit (`pinned.Commit`, today `7f9090ce8b6f`), written by
`scripts/pin-heuristic.sh <commit>`. It is the code, not a `Config`, so a
change to the heuristic's logic moves today's seats and not these. The
copies import only `aiseat`, `legal` and `protocol`, like the originals,
so ADR 0033 §3 holds (`TestPolicyPackagesDoNotImportGame` walks them).
Every copied file is marked generated: never edit one by hand. The arena
seats it as `heuristic-pinned`; `boteval suite run --policy
heuristic-pinned` asks it the suite.

Re-pin (one command, from the repository root, then commit the
directory) when:

- the strength report should measure against a newer bot, for example
  at the end of a sprint, so the next sprint's gains are counted from
  there; or
- a change to `aiseat`, `legal` or `protocol` stops the frozen copy
  compiling. Pin to the commit that made the change and say so in the PR.

**The games.** `boteval strength` seats two chairs of today's heuristic
and two of the pinned one, alternating, on each of the nightly's three
curated tables. Every deal is played twice, with the chairs swapped, so
each side plays every deck on every deal; chairs rotate one place per
deal; games are lockstep, so a seed replays move for move. A game is one
trial with one winner, so the report gives the current side's share of
decided games against a null of 50%, its Wilson 95% interval, and the
Elo difference 400·log10(p/(1−p)) with the interval mapped the same way.
The winner is the last seat standing, or the one player an effect made
win with others still in the game (Thassa's Oracle, Felidar Sovereign).
A game several players won at once (Team-Up!) has no one winner and
counts as undecided; its `winners` field lists them (#8316). It also breaks the result down by table and by deck, and counts the
deal-pairs one policy won in both seatings (the deal swung on the
policy) against the split ones (the deck or chair decided it). Two
identical policies give exactly 50%, every pair split
(`TestPinnedAgainstItselfIsAMirror`, a nightly game test).

```
cd server
go run ./cmd/boteval strength --dump "$CMDCTRL_SCRYFALL_DUMP" --seeds 24 --out /tmp/strength
go run ./cmd/boteval strength --tables synthetic --seeds 8        # no dump needed
go run ./cmd/boteval strength --baseline heuristic-baseline ...   # against the pre-S66 config
go run ./cmd/boteval strength --no-games                          # the suite only, in a second
```

`--seeds N` plays 3 × N × 2 games. A four-seat curated game is a few
seconds of CPU since #6564, and `--parallel` (default: every core) runs
games side by side without changing a result. `--seeds 8` (48 games)
took 3m09s on four idle cores on 2026-12-13 and detects only a large
change: its interval is about ±14 points. Use `--seeds 24` or more before
calling a difference real. The command exits 1 when the current
heuristic is significantly weaker (the interval lies wholly below 50%)
or passes fewer suite positions than the pin. `--fail-elo N` narrows the
first half: the games fail only when the interval lies below 50% AND the
Elo point estimate is N or more below the baseline.

**What a deal-for-deal comparison can claim (#7387).** On one binary and
one dump, a strength game is a function of its deal and nothing else:
not of `--parallel`, the machine's load, the order the games finish in,
or the UUIDs the game happens to draw. #7387 measured it on its table
(`azorius-counters, group-hug, mardu-vampires, dimir-ninjas`, `--seeds 8
--seed 990900`, 16 games, about 32,000 decisions): idle twice, with a
random sleep before every decision, with engine timestamps rounded to the
millisecond, and at GOMAXPROCS=1 with GOGC at 5 beside six busy goroutines
(windows up to 0.8 s), every move log was byte-identical. What did fork
games between two runs was the IDs: the cleanup release broke a tie
between two equally priced cards on their UUIDs, which are fresh in every
game. With that fixed, the same deals under three seeded UUID streams
gave identical games: the issue's table and the curated
`mono-red-aggro` and `mono-blue-artifacts` tables, 48 games and about
97,000 decisions per stream.
`TestLockstepStrengthDealIsTheSameGameUnderLoadAndOtherIDs` (botarena,
needs the dump) replays the deal that forked on another UUID stream under
contention, and the strength harness gives each window the game's wall
clock as its deadline, so a slow window finishes its search.

So, comparing two builds deal for deal:

- **A game that changed, changed because of the code.** A rerun of the
  same binary is the same game, so "N of M games the same winner on the
  same turn" is exact, not a noisy count, and there is no box noise to
  subtract.
- **It does not say the change is why the game was won or lost.** One
  different decision anywhere, even a tie broken the other way, plays the
  rest of the game differently, so a flip shows the change reached that
  game, not that it helped or hurt. Whether the bot is stronger is the
  share and its interval.
- **Only on the same dump and the same deck lists.** A different card
  file deals different libraries.
- **If one binary's rerun ever differs, that is a bug, not noise.** It
  means a decision read something besides the game: an ID's value
  ([bot.md, Lockstep runs](bot.md#lockstep-runs-1503)), a map's order,
  or the clock. File it with the seed, the seating and the first
  differing decision.

**The wide tables (#3615).** The curated tables hold the twelve decks
every change has been tuned on. `--tables wide` runs two more tables of
four decks each, in archetypes none of the twelve has: tokens
(`selesnya-tokens`), counterspells (`azorius-counters`), reanimation
(`golgari-reanimator`), Vampires (`mardu-vampires`), landfall
(`jund-landfall`), planeswalkers (`atraxa-superfriends`), group hug
(`group-hug`) and Ninjas (`dimir-ninjas`). They are evaluation decks,
not picker decks: they live in `server/internal/botarena/widedecks.go`,
one file per deck, and were dealt by a script from the `work/s82-cards`
dump (with its `reversible_card` printings flattened) out of cards the
catalog grades full, by theme quota, then ramp, removal, wipes and draw,
then EDHREC rank; the file's comment says what was left out.
`widedecks_test.go` checks size, singleton, identity and registration
offline, and `TestWideDecksLoadFromDump` deals each one from a dump.
`--tables all` runs the curated tables and then the wide ones. The
curated tables and seeds are unchanged, so a number from before compares;
report the wide tables as their own row, not merged into the curated
total. `--tables wide --seeds N` plays 2 × N × 2 games; the wide decks'
games are longer, about 20 seconds of CPU each.

```
go run ./cmd/boteval strength --tables wide --dump "$CMDCTRL_SCRYFALL_DUMP" --seeds 64 --out /tmp/strength-wide
```

**The precon tables (#3615).** `--tables precon` runs three more
tables, each one Commander set's four precons under their face
commanders: Bloomburrow Commander (`blc-animated-army` Bello,
`blc-family-matters` Zinnia, `blc-peace-offering` Ms. Bumbleflower,
`blc-squirreled-away` Hazel), The Lost Caverns of Ixalan Commander
(`lcc-blood-rites` Clavileño, `lcc-explorers-of-the-deep` Hakbal,
`lcc-ahoy-mateys` Admiral Brass, `lcc-veloci-ramp-tor` Pantlaza) and
Murders at Karlov Manor Commander (`mkc-blame-game` Nelly Borca,
`mkc-deep-clue-sea` Morska, `mkc-revenant-recon` Mirko,
`mkc-deadly-disguise` Kaust), and since round 11 three more:
Outlaws of Thunder Junction Commander (`otc-most-wanted` Olivia,
`otc-desert-bloom` Yuma, `otc-grand-larceny` Gonti, `otc-quick-draw`
Stella Lee), Duskmourn Commander (`dsc-endless-punishment` Valgavoth,
`dsc-miracle-worker` Aminatou, `dsc-death-toll` Winter,
`dsc-jump-scare` Zimone) and Modern Horizons 3 Commander
(`m3c-tricky-terrain` Omo, `m3c-graveyard-overdrive` Disa,
`m3c-eldrazi-incursion` Ulalek, `m3c-creative-energy` Satya). They measure the bot at the power level
most players bring, on lists nobody tuned it on. The dump holds one
printing per card, so a precon's reprints are not under its set code:
a script dealt each list from the set's own cards in the commander's
identity, then Sol Ring, Arcane Signet and two more rocks, ramp, draw,
removal and wipes to a quota, then theme filler, all from catalog cards
legal in Commander and not game changers, with 36 lands. They live in
`server/internal/botarena/precondecks.go`, one file per deck, under the
wide decks' offline and dump tests (`precondecks_test.go`). `--tables
all` does not include them, so its numbers still compare.
`--tables precon --seeds N` plays 6 × N × 2 games of about 25 seconds
each.

**Every night (#6571).** The `bot-strength` job in
`.github/workflows/e2e-nightly.yml` runs

```
boteval strength --seeds 24 --fail-elo 100 --out "$RUNNER_TEMP/strength"
```

on the curated tables against `heuristic-pinned` (144 games: 14m54s of
the hosted runner's four cores on the first run, 18 minutes for the whole
job, inside a 45-minute timeout), writes the headline
and the suite's pass rate by area to the job summary, and uploads
`strength.md` and `strength.json` as the `bot-strength` artifact, kept 90
days. The seeds are fixed and the games lockstep, so one commit gives
the same numbers every night: the nightly JSON files are a series in
which a move is a code change, never luck of the draw. A hand run takes
the deal count as the `strength_seeds` input.

The nightly's regression threshold, and the only things that turn it red:

- **games**: the current side's 95% interval lies wholly below 50% AND
  the Elo point estimate is at least 100 below the pin. At 144 games
  that is a share of about 36% or less. A neutral change crosses it by
  chance well under 1% of the time; a real loss of 100 Elo crosses it
  about half the time and one of 150 Elo (a 30% share) nearly always. A significant but shallower dip (the
  interval below 50%, the estimate between 0 and −100) is printed in the
  log and the report but does not fail: with the deals fixed it would
  stay red on every later night, and a routine that trades a little game
  strength for a fixed position should be argued in its PR, not blocked
  by the nightly.
- **suite**: today's heuristic passes fewer strength-suite positions than
  the pin. This is deterministic, and `TestStrengthSuite` already fails
  PR CI on it, so on the nightly it can only mean the pin moved.
- an error: the dump failed to load, a deck failed to resolve, a game
  could not be played.

A red night replays exactly with the same command on the tested commit.
Re-pinning (above) resets the series: say so in the PR that re-pins.

**The strength suite.** `server/internal/aiseat/suite/testdata/strength/`
holds 355 positions: 161 mined from the decision logs of 32 curated-deck
games (#3615), 67 from 84 more (#6572, below), 8 hand-labelled (#3615), 4 from the combat pass (#3615, below), 3 hand-built for the choices pass's second round (#3615, below), 1 for counted draws (#6593, below), 3 from the race pass (#6597), 3 team pumps before blocks (#6598, below), 4 finishers that make the kill (#6594, below), 3 multi-card discards to hand size (#6592, below), 96 judged positions (52 in the first set and 44 in the second, #3615, [below](bot-measurements/3615-judged-positions.md)) 1 shield against lethal combat damage (#6596, [below](bot-measurements/6596-mana-held-up-for-an-instant.md)) and 1 draw instant held for the end step before the bot's turn (#6593, [below](bot-measurements/6593-draw-instants-in-the-end-step.md)). All but the judged ones are a window where one answer is right by a rule nobody at the
table would argue with: block or die; block a commander's 21st point of
damage; swing for a kill that no block can stop; don't chump-block at
high life; don't attack into a free kill; never remove your own
permanent or burn your own face; don't spend one-for-one removal on a
token while a commander is a legal target; mulligan a 0-, 1- or 7-land
seven, keep a three-land curve; make the land drop; take the land a
search offers; return the commander to the command zone; take free
cards, lands, tokens and counters; give an edict a token, not the
commander; and, since #6572, put a +1/+1-counter trigger on your own
creature, aim a harmful trigger (Oblivion Ring, Incinerate, Bojuka Bog)
at an opponent, never counter your own spell, pay an opponent's tax
(Rhystic Study, Smothering Tithe) with idle mana on their turn, and
discard the dead extra land at seven or more lands, not a spell. Eight
more, hand-labelled from the pending-choice pass's logs (#3615), pin
Fact or Fiction's split and pick, a free untap of the bot's own lands,
and an edict that keeps the commander; all eight are gated on
`heuristic`. The second round adds three constructed boards, gated too: a
gift goes to the opponent with no board, not the leader; a "choose an
opponent" for a harm goes to the leader, and one for a benefit to the
opponent with no board. Each position's first tag is its area (`combat`,
`targeting`, `mana`, `multiplayer`, `choice`, `judged`), and its note is the
one-line why. They are stored gzipped (`*.json.gz`, which `suite.Load`
reads) because each frozen board is mostly a face-down library.

The suite is a seeded random sample of each rule's windows plus every
distinct window the heuristic got wrong when it was mined, so its pass
rate over-represents the misses on purpose: they are the to-do list.
`boteval strength` prints the pass rate by area for both policies and
every miss with its why.

**Known misses (#6572).** `testdata/strength/known-misses/` has a file for
every position today's heuristic misses, named for the position (#7514): the
area and what the miss is. It is the to-do list the area routines pick off, and it
hides nothing: a known miss counts as a miss in every pass rate. The
report splits each area's misses into known and new, and marks each miss.
`TestStrengthSuite` holds the ledger to the truth both ways. A listed
position that passes fails the test (delete its file in the change that
fixed it), and so does a miss with no file (add one, with
why, in the change that caused it, or fix it). So a change that trades
one position for another says so in its diff.

**The #6572 positions.** The first 161 were mined with rules the heuristic
already follows, so the suite could guard against regressions but could
not show most improvements. The 67 added by #6572 come from windows where
the heuristic has no hand-written rule. They were mined from the decision
logs of 84 heuristic games: the three curated tables twice (seeds
8600–8611, 8700–8711, 8800–8811 and 8900–8911, 9000–9011, 9100–9111, the
second time with the decks in another chair order) and 12 games of the
synthetic tricks and answers decks (9200–9211). Every distinct window
each rule matched, with the heuristic's choice in play:

| rule | area | windows | misses | positions |
|---|---|---:|---:|---:|
| a +1/+1-counter trigger (Bristly Bill, Ivy Lane Denizen, Duskshell Crawler) goes on your own creature | targeting | 27 | 27 | 17 |
| a harmful trigger (Oblivion Ring, Incinerate) is aimed at an opponent's permanent or face | targeting | 12 | 0 | 7 |
| Bojuka Bog exiles an opponent's graveyard, not yours | targeting | 11 | 0 | 4 |
| never counter your own spell (Counterspell, Negate, Force of Negation, Fierce Guardianship) | targeting | 401 | 0 | 14 (gated) |
| pay an opponent's {1}/{2} tax on their turn with idle lands, no instant or flash in hand and no other ability to spend it on | multiplayer | 3 | 0 | 3 |
| at seven or more lands, a single discard throws a mana-only land, not a spell | choice | 28 | 2 | 22 |

Left out on purpose, because a player could argue them: Rapid
Hybridization and Pashalik Mons at your own creature (a 3/3 for a small
creature, a death-trigger chain); counters that pay their caster
(An Offer You Can't Refuse, Mana Drain, Swan Song); a tax with a mana rock
or a land ability waiting; a discard of a mana rock or utility land
against a land; and multi-card discards, whose options the enumerator
does not always list in full. Two other classes the issue proposed found
too few unambiguous windows to label: a counterspell choosing between two
opposing spells, and removal choosing the creature that kills the seat
next turn.

With them the suite passes 202 of 228 (89%) for both today's heuristic
and the pin: combat 49 of 50, targeting 53 of 74, mana 28 of 28,
multiplayer 19 of 19, choice 53 of 57. The 26 misses are the ledger.

**The CI gate.** `TestStrengthSuite` (`internal/aiseat/suite`, every CI
run, under a second) fails when today's heuristic misses one of the 44
gated positions, passes fewer positions than the pinned heuristic, or
disagrees with the known-miss ledger. A change may trade one position for
another, recording the trade in the ledger; the suite as a whole may not
go backwards against the pin. The games are minutes long under `-race`
and do not fit the CI budget; run `boteval strength` and put its report
in the PR of any change to the heuristic's behaviour.

**Adding positions.** The miner that produced the suite was a one-off
script over `boteval arena --decision-log --decision-log-mode all`
output; the rules it used are the notes above. #6572's miner was another
such script, with the rules in the table above. A new position is an
ordinary suite file (see [bot.md](bot.md#position-suite)) with an area as
its first tag, written gzipped into the directory. Label only what is
unambiguous. If a policy "misses" a position and the label turns out to
be what is wrong, fix or delete the position, never the gate. A new
position the heuristic misses gets a file in `known-misses/`.

## Test knobs

- **The whole-game tests are gated off by default** and the package owns the longest tests in the tree (CI runs `go test` with a 30m timeout because of them; `server-test` is sharded across seven runners by `scripts/ci-test-shard.sh`, the same flags on each, `aiseat` is in the `rest` shard and `aiseat/suite` has its own, for its memory, shared with `cmd/boteval`, which runs the same suite, #2766, #7426):
  - `AISEAT_GAME_TESTS=1` — the master gate. Without it every whole-game test in `internal/aiseat` skips. The nightly `bot-games` job runs `go test ./internal/aiseat/... -race -timeout 30m -skip 'TestFourRandomBotsPlayToAWinner|TestFourHeuristicBotsPlayToAWinner|TestTwoHeuristicBotsPlayToAWinner|TestHeuristicDecisionLatency'`, then the latency test without `-race`, which it would otherwise be timing (#7509). The catalog soak is its own job, `catalog-soak` (#1456; it needs `CMDCTRL_SCRYFALL_DUMP`, fetched through the day-keyed Scryfall cache; like every test job it runs on a GitHub-hosted runner, because the self-hosted ones hold the deploy credentials, #3335). The skipped tests run without `-race` in their own jobs, side by side (#2661): the random-table run is `bot-random`, four shards of five games, and the heuristic gates are `bot-soak-4p` and `bot-soak-2p` (`.github/workflows/e2e-nightly.yml`).
  - `AISEAT_HEURISTIC_GAMES=N` / `AISEAT_H2H_GAMES=N` — widen the four-heuristic and heuristic-vs-random samples (defaults 3 and small, for CI). The nightly `bot-soak-4p` and `bot-soak-2p` jobs set `AISEAT_HEURISTIC_GAMES=20`, which is S31 exit criterion 2 (#685); the seeds are fixed at 101..120, so each plays the same twenty tables every night. Neither sets `AISEAT_H2H_GAMES`. Both tests play **lockstep** since #1409 (`playLockstepGame` in `heuristic_game_test.go`: the seats' ordinary act-loop called in seat order on one goroutine, through `aiseat.NewStepped` / `Runner.Step` since #1503), so a seed replays move for move — and `boteval arena --lockstep` plays the same schedule; the soak keeps the production one-goroutine-per-seat schedule, because concurrent liveness is what it tests (discussion #1390).
  - `AISEAT_HEURISTIC_SCHEDULE=concurrent` — plays the heuristic gate the old way, one runner goroutine per seat. For comparing the two schedules; the nightly does not set it.
  - `AISEAT_RANDOM_GAMES=N` / `AISEAT_RANDOM_SEED=<uint64>` — `TestFourRandomBotsPlayToAWinner`, S31's four-`random`-bots test: N consecutive games to a winner, default 3, from base seed 31000. The nightly runs it without `-race` as the `bot-random` job: four shards at `AISEAT_RANDOM_GAMES=5` with `AISEAT_RANDOM_SEED` 31000, 31005, 31010 and 31015, which are the twenty seeds 31000..31019 a single run of twenty plays (#2661).
  - `AISEAT_REPLAY_DIR=<path>` — where that test writes each game's replay JSONL. It sets the location only, not whether replays are kept. Unset uses a temp dir. Either way a passing game's replay is deleted and a failing one kept, since one game is hundreds of MiB. The nightly points it at the workspace and uploads it on failure.
  - `AISEAT_FUNNEL_GAMES=N` — widen the Layer A absorption / model-funnel whole-game run.
  - `AISEAT_SOAK_GAMES=N` — independent of the master gate; runs `TestRandomBotSoak` for N games. `AISEAT_SOAK_POLICY=random|heuristic|mixed` picks what fills the seats (default `random`), and `AISEAT_SOAK_SEED=<uint64>` pins the base seed (default: the clock). Game *i* uses `base+i`, and the run logs the base seed and the replay command before the first game, so a green artifact still says which hundred tables were played. A stall prints its own seed too. The nightly `bot-soak-4p` job sets `AISEAT_SOAK_GAMES=100` — S31 exit criterion 4 (#685) — with `AISEAT_SOAK_SEED` derived from the UTC date times 1000, so consecutive nights fuzz disjoint tables rather than overlapping in 99 of 100 games; `bot-soak-2p` plays 100 two-seat games from that seed plus 500. Both take their seeds and the commit they test from the `bot-soak-seed` job.
  - `CMDCTRL_PRINTED_CACHE_CHECKS=0` — set it when **profiling or benchmarking** a test binary (the 3-game soak at `AISEAT_SOAK_SEED=20260923000`, `GOMAXPROCS=2` is the usual recipe). In every test binary each hit of `game`'s printed-characteristic cache is rebuilt and compared ([#1498](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1498), `game/printed_cache.go`), which is the whole suite doubling as the cache's invalidation test — and exactly the cost the cache saves, so a profile taken with the check on shows it (`checkPrintedEntry`). It cannot turn the check on in production.
  - `AISEAT_PERF=1` — `TestPerMoveCost` (`aiseat/permove_cost_test.go`, #3615): seed 7354, `TestAFreeTableSpendsNothing`'s, played lockstep to turn 20, logging ns, allocs and bytes per applied move. It is the number to read when the whole-game tests creep toward their timeouts: one fixed game, so two builds are measured on the same moves. `AISEAT_PERF_SEEDS=a,b,…` plays other seeds, `AISEAT_PERF_MOVES=<path>` writes each seed's move log to `<path>.<seed>`, and `AISEAT_PERF_FIXED_IDS=1` draws every UUID from a seeded stream, so with `AISEAT_DECISION_LOG_MODE=all` two builds' decision logs carry the same views and compare byte for byte (timestamps aside). That comparison is how a performance change shows it changed no decision. Add `-cpuprofile` / `-memprofile` for profiles. On 2026-12-13 develop measured 4.4 ms, 11.2k allocs and 4.3 MB per move on an idle 4-core box; the profile was half projections of the game (`protocol.ViewOfGame`), which `ws.Room` now builds once per game write and shares between the commit's broadcast and the next seat's `ViewFor`.
  - `BOTARENA_PERF=1` with `CMDCTRL_SCRYFALL_DUMP` — `TestPerfBigBoardTable` (`botarena/perf_table_internal_test.go`, #3615 perf3): the big-board table a human or MCP seat sits at. Four heuristic seats play the token, aristocrats, wide and blc precon tables lockstep (seeds 47000–47002 by default, 30 turns); the fourth chair stands in for the human. It reports, per table and in total, the wall time of a bot decision window, the policy's `Decide` alone, a full room view and a legal-move enumeration (both timed at every eighth commit on boards of 40 or more permanents), and the human seat's wait: the bots' wall time between two of its decisions. `BOTARENA_PERF_SEEDS`, `BOTARENA_PERF_TURNS`, `BOTARENA_PERF_TABLES` and `BOTARENA_PERF_MOVES=<path>` tune it. With `BOTARENA_PERF_FIXED_IDS=1` each sample also logs a digest of the full view and of the enumerated moves, so two builds' logs match only if every move and every sampled view did. `BenchmarkPerf3BigBoardCommit` is one commit on a 150-permanent board: the view and the four seats' asks. Since the bots got stronger its games no longer reach 150 permanents; `BenchmarkPerf4BigBoardView` (`botarena/perf4_internal_test.go`, #7065) is one view rebuild on the first board of `BOTARENA_PERF_BOARD` (80) permanents at `BOTARENA_PERF_SEED` (47004), and `TestPerf4AnswersAsBefore` holds perf4's view cuts to the answers they replaced. The perf binaries are test binaries, so the printed-characteristic cache's hit-and-verify (`CMDCTRL_PRINTED_CACHE_CHECKS`) is in their profiles and not in production's.
  - `AISEAT_DEBUG=1` — per-move log in the runner tests.
  - `AISEAT_LIVE_MODEL_TESTS=1` — **the only test in the tree that talks to a model over a network** (`aiseat/model/improvise_live_test.go`, #686): it sends one real improvisation call and checks the bundle against the rail the runner would put it through. Needs a transport too (`CMDCTRL_ANTHROPIC_API_KEY`, or `CMDCTRL_OPENAI_ENDPOINT` plus `CMDCTRL_BOT_MODEL`) and skips without one. **No workflow sets it and none should**: CI has no key, and a test whose result depends on a model's judgement is not a gate. Everything else in that package runs against `model.FakeClient`.
  - `AISEAT_DECISION_LOG=<dir>` — writes a per-game decision log for every game played through `playGame`/`playGameIn` (the same writer the server uses, `aiseat/decisionlog`). Unset (the default, and CI) costs nothing: the runner builds no event without an observer. `AISEAT_DECISION_LOG_MODE` takes the same three values as the server variable. This is how the position corpus gets harvested, and what `TestDecisionLogReplaysOffline` uses to prove a recorded window re-decides identically offline. **Mind the disk**: a four-seat game writes a few thousand windows and a four-player board view is ~50 KiB, so one game is 100–250 MiB. `escalated` only saves anything for policies that run Layer A (the `heuristic` TIER, `rules.NewFilter(heuristic.New(), …)`); the bare `heuristic.New()` the whole-game tests seat reports every window as Layer B and keeps them all in full.
  - `AISEAT_CATALOG_GAMES=N` / `AISEAT_CATALOG_SEED=<uint64>` — the catalog soak (`TestCatalogSoak`, #601): N four-bot games on decks dealt from the catalog itself rather than from the hand-written vanilla decks the other whole-game tests use. The seed defaults to one derived from the UTC date, so each night deals new decks and coverage accumulates; the log prints the base seed, and every failure prints the seed to replay. Needs `CMDCTRL_SCRYFALL_DUMP` as well (a `Spec` carries an oracle ID and a name, not a type line or a mana cost) and skips without it. It **fails on any `EventEffectError`** — a card whose primitive threw mid-resolution, which the engine logs and survives, so nothing else in the tree goes red over it.
  - `AISEAT_CATALOG_POLICY=random|heuristic|mixed` (#1456) — what fills the catalog soak's seats, modelled on `AISEAT_SOAK_POLICY` (the random soak, below): `random` (default, unchanged from before this variable existed) is the widest exploration of the catalog; `heuristic` seats `heuristic.New()` at every seat, which builds board states — blockers up, equipment attached, auras out — that `random` rarely sets up and most catalog cards actually need to be reached at all; `mixed` alternates by seat index. An unrecognised value fails the test outright rather than falling back silently, because a catalog soak run is expensive enough that a misspelled flag deserves a loud failure. The nightly's `catalog-soak` job sets `heuristic`.
  - `AISEAT_CATALOG_REPORT=<path>` — where the catalog soak writes its report JSON: `{"cards": [...], "census": {...}}`. `cards` is the per-card table (cast / resolved / entered / triggered / errored, per oracle ID) it always wrote. `census` is ADR 0041 P7's measurement (#1497, #1558 item 4) — the catalog soak captures a restore point (`game.Game.CaptureSnapshot`, the same call `ws.Room.writeRestorePointLocked` makes) after every observed action of every game in the run, and tallies what it found: `actions` and `captured` (how many of those captures were restorable), `by_kind` (blocked captures per census kind, summed over the whole run — `game.ContinuationCensus.Kinds`'s keys), and `longest_run_by_kind` (the longest run of CONSECUTIVE actions any one kind stayed the blocker — the number the shutdown census can't give, since it only ever reads one instant). It is not a gate: the shutdown census (#524) reads one instant per deploy and every deploy so far has caught an idle table, so this is the stand-in evidence P7 asks for to order phase 3's remaining tiers. Capture is sampled at the poll rate the stall detector already uses, so a burst of actions inside one poll tick coalesces into one capture — an undercount that can only make a stale run look shorter than it was, never longer. The nightly uploads the whole file as an artifact on every run, green included: the useful half of `cards` is the list of cards no bot game reached, and the useful half of `census` is whether tier 4 (stack effects and target specs, by a wide margin in every run so far) is worth hurrying.
  - `AISEAT_STALL` / `AISEAT_WALLCLOCK` — Go durations. Since [#685](https://github.com/krakenhavoc/cmd_and_ctrl/issues/685) **every bot-table budget in the package reads them**, so there is one pair of knobs for a loaded runner and no literal left to edit:
    - `TestFourRandomBotsPlay` — stall detector and wall clock, defaults `15s` / `300s`.
    - `TestCatalogSoak` — the same, same defaults.
    - `TestRandomBotSoak` — per-game stall detector and wall clock, defaults `3s` / `60s`.
    - `playGame` / `playGameIn`, which is every other whole-game test (four-heuristic, random-to-a-winner, head-to-head, latency, funnel, model, life-cost, decision-log replay) — stall detector, default `5s`.
    - `TestManagerPlaysALobbySeatedTable` — `AISEAT_WALLCLOCK` as its wait for the table to finish, default `300s`. Its wait for the runners to EXIT is no longer a budget at all: that is `waitForRunner` now (#1048).

    **`AISEAT_WALLCLOCK` is a floor on the `playGame` / `playGameIn` wall clock, not a replacement.** Each caller passes its own — 120s for a 50-turn heuristic table, 25 turns for the decision-log replay — and those numbers say something about the game being played, so the variable may raise them and never cuts them. Everywhere else it is the value. A `-race` build gives every `playGame` / `playGameIn` caller **three times** its number before the floor applies (`gameWall`, `raceWallFactor`): the detector makes each move ~10x dearer, which is the build's cost, not the game's. The 2026-12-13 nightly's `bot-games` job ran `TestAFreeTableSpendsNothing` (seed 7354, a 20-turn game of 2689 moves) out of a flat 120s at turn 18; the per-move price had risen ~40% over two weeks of engine work, in no single commit. `TestGameWallScalesUnderRace` pins the rule. The stall detector is unchanged, so a deadlock still fails in seconds. Unset (the default, and PR CI) changes nothing anywhere.

    Raise them on a loaded runner rather than editing a test. The nightly `bot-soak-4p` and `bot-soak-2p` jobs set `AISEAT_STALL=30s` and `AISEAT_WALLCLOCK=300s`, and both are `workflow_dispatch` inputs.
  - `CMDCTRL_SCRYFALL_DUMP=<path>` — gates the manual bot-deck test that validates the four curated decks against the real Scryfall dump. Also used by other packages.
