# Judged positions, judged158 (#3615, S75)

24 all-heuristic **four-seat** Commander games on develop `b247a3a9a`
(roll-up 197). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's
`reversible_card` printings were flattened to their front face, its
art-series rows were dropped, and its doubled `X // X` names were cut to
one. The tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 158). No earlier round used seeds 1581xxxx–1586xxxx.
All 24 games ended `last_standing`, with 0 stalls, 0 rejected moves and 0
fallbacks across 52,697 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 15810000–003 | dimir-ninjas, golgari-reanimator, mkc-deep-clue-sea, lcc-veloci-ramp-tor | golgari-reanimator 2, lcc-veloci-ramp-tor 2 | 9–13 |
| F2 | 15820000–003 | dsc-death-toll, blc-squirreled-away, group-hug, otc-quick-draw | dsc-death-toll 3, otc-quick-draw 1 | 11–15 |
| F3 | 15830000–003 | blc-peace-offering, dsc-endless-punishment, mkc-blame-game, lcc-blood-rites | lcc-blood-rites 2, dsc-endless-punishment 1, mkc-blame-game 1 | 9–13 |
| F4 | 15840000–003 | m3c-eldrazi-incursion, m3c-tricky-terrain, lcc-explorers-of-the-deep, dsc-jump-scare | lcc-explorers-of-the-deep 2, m3c-tricky-terrain 1, dsc-jump-scare 1 | 9–13 |
| F5 | 15850000–003 | atraxa-superfriends, otc-grand-larceny, blc-animated-army, otc-desert-bloom | otc-desert-bloom 2, atraxa-superfriends 2 | 11–16 |
| F6 | 15860000–003 | mardu-vampires, selesnya-tokens, m3c-graveyard-overdrive, dsc-miracle-worker | m3c-graveyard-overdrive 2, selesnya-tokens 1, mardu-vampires 1 | 12–20 |

## Method: decisive turns

As judged157 did: for each game the decisive turns are each losing seat's
last two rounds and the winner's last round. That is 2,441 priced
windows. Three scans picked windows to read in full, with the board, the
deciding seat's hand and command zone, every seat's life, the top prices
and the turn's log:

1. a pass while a real move was priced above +4, with no hold or wait as
   the reason;
2. a pick more than 4 below the window's top price, with no plan or hold
   as the reason;
3. every block window where the unblocked attackers' power was at least
   the defender's life and the pick was no block.

They flagged 17 windows (13 from the first two, 4 from the third). Beside
them, every one of the 72 seat deaths was read from its last two rounds:
what killed it, its hand, its untapped mana, its last move of its own,
and three more checks: a seat whose last move of its own took its own
life, an attack whose stated crack-back was beaten before the seat's next
turn, and a kill line (`lethal line`, `for the kill`) whose target lived.
`boteval redecide` replayed every window explained below, and each replay
matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10344** (new, tier 2): Professor Onyx's +1 on 1 life loses the game | `judged-fcf20302-1880-s2`. Seed 15830001 (F3, game 2), round 9, seq 1880. dsc-endless-punishment on 1 life, with Valgavoth (10/10), Psychosis Crawler and 9 untapped lands, activated Professor Onyx's +1 ("You lose 1 life…", +0.90, moved before the plan's casts by `LoyaltyBeforeCast`) and lost at 0. The row declared only the two cards it mills (#10152); the life is the ability's effect, not a cost, so nothing priced it | **fixed** (`feat/bot-r11-judged158-1`) |
| **#10348** (new, tier 3): Beast Within at the smaller attacker, and 15 trample from Worldspine Wurm kills the bot | Seed 15840000 (F4, game 1), round 12, seq 2093. m3c-eldrazi-incursion on 18 life, Ulalek (2/5) untapped, attacked by Worldspine Wurm (15/15 trample), Experiment Twelve (8/8) and a 2/2, with a 6-counter Walking Ballista at home. Beast Within at Experiment Twelve (+9.01); at the Wurm it was −6.43 (`PriceVictimDies` takes off its three 5/5 death tokens). The Wurm hit for 15 and the Ballista pinged the last 3. Killing the Wurm leaves it on 10 | filed, needs a call on the in-combat removal price (#7089's owner decision, `BestPickInCombat`) |

That's 2 wrong windows from 2 causes in 24 games (0.08 a game), both in
four-seat games. The rate is in line with judged151–157.

**Looked at, not filed:**
- **Seed 15860000 (F6), round 10.** mardu-vampires on 26 life with no
  creatures cast Path to Exile at an attacking Pyrogoyf (+8.82) over the
  home Ulvenwald Hydra (+13.52), taking 6 of 12 off. `BestPickInCombat`'s
  ratio (2×, with the damage saved added) keeps an attacker pick against
  a home pick less than twice its price: that is the measured policy.
- **Seed 15840001 (F4), round 6.** dsc-jump-scare held Beast Within "for an
  opponent's turn", then spent all its mana on Mulch, a face-down Hooded
  Hydra and Stratus Dancer. It died the next round to 39 damage from three
  seats, which one Beast Within would not have stopped. The hold-up price
  is #10146's.
- **Seed 15840002 (F4), round 12.** dsc-jump-scare on 31 life killed a seat
  and swung the rest of its team. Its own Archetype of Imagination gave its
  creatures flying, and an opponent's Whiptongue Hydra (from a hidden hand)
  destroyed all of them. Not foreseeable.
- **Seed 15830003 (F3), round 7.** blc-peace-offering on 1 life voted snitch
  in Prisoner's Dilemma and died to 8 when everyone snitched. Snitch was the
  only vote that could leave it alive.
- **Seed 15810000 (F1), round 7.** golgari-reanimator's kill line read
  "Gray Merchant of Asphodel kills heuristic0 (1 to spare)", but the attack
  then killed heuristic3 (9 life) and hit heuristic2. A kill either way, the
  cheaper one.
- **Seed 15810001 (F1), round 13.** dimir-ninjas died at 1 life to a Greater
  Good drain loop holding Mana Drain and Negate: counterspells can't answer
  activated abilities.
- Strong plays: Infernal Grasp at an attacking 12/12 trample Ghalta over a
  home Lumra on 15 life (seed 15810001); Greater Good's drain-out of every
  opponent (seed 15810001); a lethal Marshal's Anthem with multikicker
  (seed 15850003).

## The fix

**#10344, `feat/bot-r11-judged158-1`.** `Purpose.ControllerLosesLife` was
refused off an any-player row and three trigger kinds. It is now allowed
on an activated row of the controller's own, where it is the life one
activation loses its activator. New `own_row_life.go`, under the new
`Config.ChargeOwnRowLife` (`config_life.go`, beside `ChargeOwnCastLife`):
an own battlefield row's declared life comes off the activation's price at
`LifeCostValue`, and a row whose loss is the bot's last life is
`suicideValue`. Declared on Professor Onyx's +1 and on the other
battlefield rows that print "you lose N life": Ob Nixilis Reignited's +1,
Ob Nixilis of the Black Oath's −2, Lolth's 0, Cryptbreaker, Moriok
Replica, Greta, Grasping Shadows, Malakir Soothsayer and Metalspinner's
Puzzleknot. Graveyard rows (Faerie Dreamthief, Unwilling Ingredient,
Fleshless Gladiator), Kaya's 0 (no purpose yet) and the counted losses
(Bloodletter Quill, Netherborn Altar, Jack-in-the-Mox) are left as they
were.

Replaying seed 15830001's window with the Onyx row carrying the catalog's
new purpose, the bot casts Ayara, First of Locthwain (which gains it a
life) instead. In this round's 24 games Onyx's +1 was activated 5 times:
at 42, 32 and 33 life, at 5, and the fatal one at 1.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3078 positions
with this branch's one):

| | `judged158-1` | `judged158-1`, `heuristic-without:ChargeOwnRowLife` | develop `b247a3a9a` (3078 positions) |
|---|---|---|---|
| all | **2893 / 3079, 0 new misses** | 2892 / 3079, 1 new miss (`judged-fcf20302-1880-s2`) | 2892 / 3078, 0 new misses |
| judged | 2463 / 2649 | 2462 / 2649 | 2462 / 2648 |

There are 186 known misses in each, unchanged.

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `b247a3a9a` and `judged158-1`
play **the same 24 games, with the same winners on the same turns**.
That's 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 /
9.

**Head to head for #10344** (`heuristic-without:ChargeOwnRowLife`): two
seats with the change against two without (one against one heads-up).
Each deal was played in both seatings (two runs with the seats swapped,
same seeds), with `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text`, on tables with the two Professor Onyx decks
(dsc-endless-punishment, which also has Ob Nixilis Reignited, and
dsc-death-toll).

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| A: dsc-endless-punishment, dsc-death-toll, lcc-blood-rites, blc-peace-offering | 15803100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| B: dsc-endless-punishment / dsc-death-toll | 15803200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **48** | **24** | **50.0% (36.4–63.6%)** | **0 / 0 / 24** |

In every deal the same chair won in both seatings, with 0 stalls: the
change was inert there. It fires only when one of the rows is activated
at a life where its loss matters, which in this round's 24 games was 2 of
the 5 Onyx activations (at 5 and at 1 life). Neither run can show a gain at
this size, and neither shows a regression.

**Tests:** the full `go test ./...` passed on develop `b247a3a9a`, 101
packages ok, exit 0 (`go test -p 2 -timeout 170m ./...`, local Go
1.27.5, since Docker isn't up). On the branch, `go test
./internal/aiseat/... ./internal/botarena/... ./cmd/boteval/...
./internal/docsguard/... ./internal/protocol/... ./internal/cards/...`
passed. The three new tests (`TestOnyxPlusIsNotTheBotsLastLife10344`,
`TestOnyxPlusAtACommanderTotal10344`,
`TestOwnRowLifeChargeGrowsAsLifeFalls10344`) are fixed tables, not
randomized, and pass with `-count=20`. `go vet` is clean on the touched
packages, and `golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/ ./internal/cards/effects/` reports 0 issues
(the `game` and `protocol` edits are comments). The branch merges cleanly
with develop `ce4d4651c` (roll-up 198) and with the queued `trig200-1`,
`trig200-2`, `bot385-1`, `bot385-2`, `tests-client-1`, `eng19-1`,
`data188-1`, `look46-1` and `perf14-1`.
