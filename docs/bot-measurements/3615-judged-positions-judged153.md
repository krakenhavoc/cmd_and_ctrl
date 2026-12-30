# Judged positions, judged153 (#3615, S75)

64 all-heuristic games on develop `e017c40f1` (roll-up 190): 40
**four-seat** Commander games and 24 **heads-up** Commander games. Every
table ran `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log --decision-log-mode all
--decision-log-max-mib -1 --no-tally`, with `GOMAXPROCS=1` and decks from
the `work/s82-cards` dump. The dump's 35 `reversible_card` printings were
flattened to their front face, its 2,411 art-series rows were dropped, and
its 27 doubled `X // X` names were cut. The tables were dealt from the 32
precon and wide decks with a seeded shuffle (seed 153). No earlier round
used seeds 1535xxxx. There were 0 stalls, 0 rejected moves and 0
fallbacks across 108,398 decisions, and all 64 games ended
`last_standing`.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 15350100–103 | lcc-veloci-ramp-tor, dsc-endless-punishment, blc-animated-army, otc-quick-draw | dsc-endless-punishment 3, lcc-veloci-ramp-tor 1 | 9–12 |
| F2 | 15350200–203 | selesnya-tokens, atraxa-superfriends, jund-landfall, dsc-death-toll | selesnya-tokens 3, dsc-death-toll 1 | 11–15 |
| F3 | 15350300–303 | mardu-vampires, lcc-blood-rites, m3c-tricky-terrain, otc-desert-bloom | mardu-vampires 3, lcc-blood-rites 1 | 10–18 |
| F4 | 15350400–403 | m3c-graveyard-overdrive, blc-squirreled-away, m3c-creative-energy, dsc-jump-scare | m3c-graveyard-overdrive 2, m3c-creative-energy 1, blc-squirreled-away 1 | 11–20 |
| F5 | 15350500–503 | otc-grand-larceny, golgari-reanimator, mkc-blame-game, dsc-miracle-worker | golgari-reanimator 4 | 10–13 |
| F6 | 15350600–603 | dimir-ninjas, lcc-explorers-of-the-deep, mkc-deadly-disguise, mkc-revenant-recon | mkc-revenant-recon 2, lcc-explorers-of-the-deep 2 | 9–18 |
| F7 | 15350700–703 | group-hug, mkc-deep-clue-sea, m3c-eldrazi-incursion, otc-most-wanted | group-hug 2, otc-most-wanted 2 | 16–19 |
| F8 | 15350800–803 | lcc-ahoy-mateys, blc-family-matters, blc-peace-offering, azorius-counters | one each | 10–14 |
| F9 | 15350900–903 | lcc-ahoy-mateys, otc-most-wanted, blc-squirreled-away, mkc-deadly-disguise | lcc-ahoy-mateys 2, otc-most-wanted 2 | 9–13 |
| F10 | 15351000–003 | dsc-miracle-worker, blc-animated-army, lcc-explorers-of-the-deep, m3c-creative-energy | lcc-explorers-of-the-deep 2, blc-animated-army 1, dsc-miracle-worker 1 | 6–12 |
| H1 | 15351100–103 | dsc-jump-scare / azorius-counters | 2 / 2 | 7–12 |
| H2 | 15351200–203 | mkc-blame-game / otc-desert-bloom | 2 / 2 | 8–12 |
| H3 | 15351300–303 | otc-quick-draw / blc-squirreled-away | 1 / 3 | 8–13 |
| H4 | 15351400–403 | selesnya-tokens / lcc-explorers-of-the-deep | 1 / 3 | 5–14 |
| H5 | 15351500–503 | otc-grand-larceny / jund-landfall | 1 / 3 | 9–13 |
| H6 | 15351600–603 | m3c-eldrazi-incursion / blc-family-matters | 1 / 3 | 9–12 |

Every priced window was ranked offline by feeding each seat's logged
windows, in order, through one heuristic (Rank, then Decide, as
`boteval redecide` does). That replay matched every logged decision. Each
window picked for judging was then checked with `boteval redecide`.

## The random sample: 64 decisions, 0 clear misses

A seeded sample (seed 153) drew one window per game from rounds 4–12
where the deciding seat had at least two distinct real moves (not passes
or mana). Each window was judged against the board, the deciding seat's
hand and command zone, and the priced candidates. In 39 the pick was the
top price. The other 25 were instants or flash creatures held for an
opponent's turn, a wait for the main phase, a plan whose later member was
the top price, or picks under 2 apart.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| four-seat | 40 | 0 | 0–8.8% |
| heads-up | 24 | 0 | 0–13.8% |
| **all** | **64** | **0** | **0–5.7%** |

judged151's sample was 0 of 80 (0–4.6%) and judged152's 0 of 64
(0–5.7%). All the intervals overlap.

## The scans

1. The losing seats' last three rounds: every window where the pick sat
   more than 3 below the window's top price, and every pass with a real
   move priced above 2. That gave 1,569 windows. Nearly all were instants
   held for an opponent's turn.
2. Those windows were grouped by seat, game and top card. A group was read
   when its top was priced above 5 and the seat never made a move with
   that card afterwards. That left 19 groups. Each was read.

| issue | position | outcome |
|---|---|---|
| **#10296** (new, tier 2): held removal that a Treasure makes castable makes no hold, so the turn's line spends its mana | `judged-92163d83-1700-s0`. Seed 15350803 (F8), round 10, seq 1700. blc-family-matters, at 6 life with eight lands and a Treasure, against 13 creatures whose next attack kills it. It held Starstorm for X=7 (+75.73, "it stops the attack that kills me next") and cast Commander's Sphere → Prismari Command → Thopter Engineer (+14.65). Starstorm was left at X=2, and the seat died to that attack the next round. `judged-d03e57d2-1634-s3`. Seed 15350700 (F7), round 8, seq 1634. otc-most-wanted at 6 life, with Plains, Swamp and a Treasure, held Terminate (+23.40 at a 12/12 Angelic Aberration) and cast Dream-Thief's Bandana (+0.60). It died the next round | **fixed** (`feat/bot-r11-judged153-1`) |
| **#10298** (new, tier 2): on an opponent's turn, a counter hard-cast with mana strands a held flash creature while its free pitch cast was on offer | `judged-92163d83-1453-s2`. Seed 15350803 (F8), round 8, seq 1453. azorius-counters at 6 life, with seven lands and a Treasure, held Hullbreaker Horror (`{5}{U}{U}`, +9.11). It hard-cast Force of Negation for `{1}{U}{U}` (+3.70) at the table's second Ghirapur Orrery, while the pitch casts (exiling Windfall or Spell Pierce) were on offer. Hullbreaker was never cast | filed, and added as a known miss. #8268's guard (`flash_hold_take.go`) is off on opponents' turns on purpose, for end-step wipes, and a switch would go in `config_*`, which the pricing lane (bot375) holds |

That's 3 wrong windows from 2 causes in 64 games, **0.05 a game**: all 3
in the 40 four-seat games, and 0 in the 24 heads-up games. judged152 had
0.03 and judged151 0.05.

**Looked at, not filed:**
- **Seed 15350503 (F5), rounds 12–13.** mkc-blame-game held Ancient Stone
  Idol (+16.12, flash) through two opponents' turns, "held for the end
  step before my turn". Massacre Wurm then took its board, and Sheoldred's
  upkeep edict made the Idol worth −1.20. The flash hold works as
  designed. Arguable in four-seat.
- **Seed 15350300 (F3), round 9.** otc-desert-bloom waited on Heaven
  (X=8, +5.18, flying creatures only) and cast Dune Chanter → Elemental
  Eruption (+13.23). Not a miss.
- **Seed 15350701 (F7), round 11.** mkc-deep-clue-sea at 2 life kept
  4 mana for Unexplained Absence (+4.57) through its plan, then cast
  Thelonite Hermit face down (+1.59), and the Absence wasn't castable
  again. The hold's share (+2.28) against +1.59 plus the margin is
  marginal.
- **Seed 15351402 (H4), round 4.** Trostani (+6.03) over Beast Within
  (+5.66). Picks under 2 apart.
- **Seed 15350500 (F5), round 12.** Reality Shift (+94.82 at Avenger of
  Zendikar) was kept with "hold up: 2 mana" through the bot's own turn.
  Working as designed.

## The fix

**#10296, `feat/bot-r11-judged153-1`.** With `Config.HoldRemovalMana`,
`holdCards` (`holdup.go`) makes held instant removal a hold card at its
cast's cost, and `holdUp` skips a hold card the plan's mana model can't
pay (`canPay` on `manaAvailable`). That model leaves one-shot mana out
(ADR 0136, `plan_oneshot_refunds.go`). The engine, though, offers a cast a
Treasure pays for, and an X wipe at the largest X the Treasure included
pays. A debug trace at seq 1700 showed one hold card, Starstorm at cost 9,
and `canPay=false` against 8 units. The lands make one red, so the
Treasure pays one {R}.

`heldRemovalHoldCost` (new `held_removal_oneshot.go`) keeps a held
removal's cost less what the bot's one-shot units pay (`oneShotUnits`,
split out of `oneShotMana` with no change), each one a coloured symbol it
makes or one generic, when `manaAvailable` pays the rest. The Treasure
still pays its part when the removal is cast. It is under the existing
`Config.HoldRemovalMana`, with no new Config field, because `config_*`
belongs to the pricing lane (bot375). For the head to head, a local
measurement-only field (`ZZWipeOneShot`, never committed) gated the
change and was seated as `heuristic-without:ZZWipeOneShot`.

Replaying seed 15350803 with the branch, the bot keeps Starstorm's mana
from round 9 on ("hold up: 6 mana for Starstorm (+9.05) over cast wipe").
The game runs 14 rounds instead of 11, and blc-family-matters still loses.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3066 positions with
this round's three):

| | develop `e017c40f1` | `judged153-1` |
|---|---|---|
| all | 2881 / 3069, **2 new misses** (`judged-92163d83-1700-s0`, `judged-d03e57d2-1634-s3`) | 2883 / 3069, 0 new misses |
| judged | 2452 / 2640 | 2454 / 2640 (186 known misses, `judged-92163d83-1453-s2` included) |

**Head to head for #10296** (`ZZWipeOneShot`, built on the branch): two
seats with the change against two without (one against one heads-up).
Each deal was played in both seatings (two runs with the seats swapped,
same seeds), with `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text`. The tables were picked for X wipes, held removal and
Treasures.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| A: blc-family-matters, lcc-ahoy-mateys, otc-grand-larceny, otc-most-wanted | 15353100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 1 / 1 / 10 |
| B: blc-family-matters, otc-desert-bloom, lcc-blood-rites, mardu-vampires | 15353200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| C: blc-family-matters / lcc-ahoy-mateys | 15353300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| D: blc-family-matters / otc-most-wanted | 15353400–411 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **96** | **48** | **50.0% (40.2–59.8%)** | **1 / 1 / 46** |

There were 0 stalls. The change is rare in games: it fires only when a
held removal's offered cast needs one-shot mana, in the bot's own main
phase.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals, pin `7f9090ce8b6f`):

| | develop `e017c40f1` | `judged153-1` |
|---|---|---|
| wins | 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 / 9 | the same 24 games, the same winners on the same turns |

**Tests:** `TestStrengthSuite` passes with the three positions and the one
ledger file. `TestKeptBesideLeavesTheOneShotItsPart` is a fixed table, not
randomized, and passes with `-count=20`. The full `go test ./...` passed
on develop `e017c40f1`: 101 packages ok, exit 0 (`go test -p 2 -timeout
150m ./...`, local Go 1.27.5; Docker isn't up). With the branch on top, `go test -p 2
./internal/aiseat/... ./internal/botarena/... ./cmd/boteval/...
./internal/docsguard/...` passed (13 packages ok, exit 0). `go vet` is clean,
and `golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/...` reports 0 issues.
