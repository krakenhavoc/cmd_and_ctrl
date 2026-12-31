# Judged positions, judged160 (#3615, S75)

24 all-heuristic **four-seat** Commander games on develop `c96eb9f1e`
(roll-up 200). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's
`reversible_card` printings were flattened to their front face, its
art-series rows were dropped, and its doubled `X // X` names were cut to
one. The six tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 160). No earlier round used seeds 1601xxxx–1606xxxx.
All 24 games ended `last_standing`, with 0 stalls, 0 rejected moves and 0
fallbacks across 58,109 decisions. (F6 was first killed by the box's
memory limit beside the other five tables and was replayed alone. The
games are lockstep, so the seeds are the same games.)

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 16010000–003 | blc-family-matters, azorius-counters, mkc-deep-clue-sea, lcc-blood-rites | blc-family-matters 3, azorius-counters 1 | 12–17 |
| F2 | 16020000–003 | selesnya-tokens, blc-peace-offering, group-hug, otc-grand-larceny | selesnya-tokens 3, group-hug 1 | 12–19 |
| F3 | 16030000–003 | m3c-creative-energy, jund-landfall, m3c-tricky-terrain, dsc-jump-scare | dsc-jump-scare 3, m3c-creative-energy 1 | 10–20 |
| F4 | 16040000–003 | dimir-ninjas, m3c-graveyard-overdrive, golgari-reanimator, blc-squirreled-away | golgari-reanimator 3, dimir-ninjas 1 | 10–14 |
| F5 | 16050000–003 | mkc-blame-game, blc-animated-army, atraxa-superfriends, otc-desert-bloom | mkc-blame-game 3, atraxa-superfriends 1 | 11–15 |
| F6 | 16060000–003 | lcc-ahoy-mateys, dsc-miracle-worker, otc-quick-draw, mardu-vampires | mardu-vampires 3, dsc-miracle-worker 1 | 10–14 |

## Method: decisive turns

As judged157–159 did: the decisive turns are each losing seat's last two
rounds and the winner's last round, 3,513 priced windows. Two scans
picked windows to read in full:

1. a pass while a real move was priced above +4, with no hold, wait or
   keep as the reason;
2. a pick more than 4 below the window's top price, with no plan, hold,
   wait, kill or lethal as the reason.

They flagged 16 windows. Beside them, every one of the 72 seat deaths was
read from a trace of its last two rounds: each life change, with the step
and the active seat, and every move the seat made. For the third check (a
block against lethal), each death's last combat was given an upper bound:
every untapped creature blocks the attacker where it stops the most,
flying respected and trample cut to the blocker's toughness. The 17
deaths where that bound left the seat alive were read in full.
`boteval redecide` replayed both windows explained below, and each replay
matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10372** (new, tier 2): a block ignores a damage doubler aimed at the bot | `judged-135faa93-1133-s0`. Seed 16030001 (F3, game 2), round 6, seq 1133. dsc-jump-scare on 20 life declared no blocks against 10 power (Satya, Aetherborn, Aetherstorm Roc) while the attacking seat's token Sawhorn Nemesis had chosen it. The 10 dealt 20. Glitch Interpreter on Aetherborn left 6 through, 12 doubled, and the bot on 8. `blockLife` (#7750) divides by an own-turn life doubler but not by `damageToMeFactor` (#8217) | **fixed** (`feat/bot-r11-judged160-1`) |
| **#10373** (new, tier 2): Selfless Squire is held through a 10-damage hit | Seed 16010001 (F1, game 2), round 8, seq 1480–1484. mkc-deep-clue-sea on 21 life held Selfless Squire (+1.68, "hold for an opponent's turn") after blocks and after first-strike damage, took 10, and flashed it in at an end step as a 1/1. It died next round to 5 and 5. Cast after blocks, the Squire keeps the bot on 21 and becomes an 11/11. `flashShieldValue` (#7116) credits a flash shield only against lethal, and the counters from the prevented damage are declared nowhere | filed: the growth needs a catalog `Purpose` declaration |

That's **2 wrong windows from 2 causes in 24 games (0.08 a game)**, both
in four-seat games. That's in line with judged151–159.

**Looked at, not filed:**
- **Seed 16020002 (F2), round 18.** otc-grand-larceny on 9 life chumped
  a 13/13 trampling Alexios with three 1/1 Thopters and died to the 10
  over. Alexios had flying from Winged Boots, so only the four Thopters
  could block it. Every line left 9 or more through.
- **Seed 16060003 (F6), round 8.** dsc-miracle-worker on 37 didn't block
  a 5/4 Marauding Blight-Priest with its untapped 8/8 The Master of Keys.
  mardu-vampires had Butcher of Malakir out, so the kill would have made
  the bot sacrifice its only creature. `attackerDeathCost` (#6701) priced
  it right.
- **Seed 16040000 (F4), round 9.** dimir-ninjas on 9 added Satoru to
  Tarmogoyf's block on Massacre Wurm. The attacker assigns the damage, so
  one blocker dies either way, and the Wurm dies.
- **Seed 16010000 (F1), rounds 16–17.** mkc-deep-clue-sea on 8, then 1,
  held Unexplained Absence "for an opponent's turn", then spent the mana
  on Printlifter Ooze, Mind Stone, Currency Converter and a Morska recast.
  It died on 1 to seven fliers (14 power) and had no flying blocker, so
  removing Zinnia still left 11 coming. The held card didn't decide the
  game. That's #10146's hold-up price.
- The other flagged windows were orderings where the bigger move came
  later in the same turn: a land drop before an X spell (Genesis Hydra,
  Walking Ballista, The Master of Keys), Lord Windgrace's loot before the
  land drop (2), and Reality Shift held from the main phase and cast at
  Worldspine Wurm in its controller's attack.
- The 16 other deaths the block bound flagged had no live line: blocks
  barred by flying, menace, swampwalk or protection; doubled or drained
  damage from outside the combat; or a later seat's attack in the same
  round.

## The fix

**#10372, `feat/bot-r11-judged160-1`.** New
`Config.BlockReadsDamageDoublers` (`block_doublers.go`, field in
`config_block.go`). `blockLife` (`block_incoming_amps.go`) multiplies
its divisor by `damageToMeFactor`, the doublers that chose the bot. That's
×2 for each permanent declaring `DoublesDamageToChosen` with the bot as
its chosen player (#8217), up to three. On 20 under one Nemesis, the bot
is as near to dead as on 10, so the damage a block leaves through is read
against that. It's the same reading #7750 gave Bloodletter. Off is
`heuristic-without:BlockReadsDamageDoublers`, and the baseline. The
Nemesis's doubling of damage to the bot's creatures still isn't read by
blocks.

In `judged-135faa93-1133-s0` the branch blocks Aetherborn with Glitch
Interpreter.

## Measurements

**The suite** (`boteval strength --no-games`):

| | `judged160-1` (3082 positions) | develop `c96eb9f1e` (3081 positions) |
|---|---|---|
| all | **2897 / 3082, 0 new misses** | 2896 / 3081, 0 new misses |
| judged | 2467 / 2652 | 2466 / 2651 |

There are 185 known misses in each, unchanged. The pin passes 953 in
both (it misses the new position). With the switch off, the new position
picks No blocks (`TestBlockReadsTheSawhornThatChoseIt`).

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `c96eb9f1e` and `judged160-1`
play **the same 24 games, with the same winners on the same turns**.
That's 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 /
9, 0 stalls.

**Head to head for #10372** (`heuristic-without:BlockReadsDamageDoublers`):
two seats with the change against two without, on three tables whose
decks carry damage doublers: m3c-creative-energy's Sawhorn Nemesis,
Gisela, Blade of Goldnight in both mkc decks, and mardu-vampires'
Bloodletter of Aclazotz. Each deal was played in
both seatings (two runs with the seats swapped, same seeds), with
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| F3's decks (m3c-creative-energy's Sawhorn Nemesis) | 16031100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| m3c-creative-energy, mkc-blame-game, mkc-deadly-disguise, mardu-vampires | 16031200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| F5's decks | 16031300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **72** | **36** | **50.0% (38.7–61.3%)** | **0 / 0 / 36** |

In every deal the same deck won on the same turn in both seatings, with 0
stalls: the change was inert there. It fires only in a block where a
permanent that chose the bot doubles the damage coming.

**Replaying seed 16030001** (F3's decks, the same chairs) on the branch,
the game leaves the log earlier than seq 1133, at round 5, seq 878. There,
two Nemeses (the card and its token copy) had chosen the bot, so 7 power
was 28 at its 40. The branch chumps Satya with Kianne and Vineglimmer
Snarl instead of the logged double block that killed one Nemesis. It
takes 16, not 20, isn't attacked in round 6, and dies in round 7, not
round 6. m3c-creative-energy still wins in round 10. A block doesn't
price the kill of a doubler for the doubling it removes, and this change
doesn't either. Killing a doubler may be worth more than the 4 life.

**Tests:** the full `go test ./...` passed on develop `c96eb9f1e`: 101
packages ok, exit 0 (`go test -p 3 -timeout 170m ./...`, local Go 1.27.5,
since Docker isn't up, run on a quiet box). A first run beside the arena
games was cut off by the session's 30-minute background limit, not by a
failure. On the branch, `go test ./internal/aiseat/... ./internal/botarena/...
./cmd/boteval/... ./internal/docsguard/...` passed. The two new tests
(`TestBlockReadsTheSawhornThatChoseIt`, `TestBlockDoublerIsTheNemesisChoice`)
are fixed tables, not randomized, and pass with `-count=20`. `go vet` is
clean, and `golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/` reports 0 issues.
