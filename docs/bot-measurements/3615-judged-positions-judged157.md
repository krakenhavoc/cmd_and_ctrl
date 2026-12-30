# Judged positions, judged157 (#3615, S75)

40 all-heuristic **four-seat** Commander games on develop `66850eb96`
(roll-up 194). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's 35
`reversible_card` printings were flattened to their front face, its 2,411
art-series rows were dropped, and its 27 doubled `X // X` names were cut
to one. The tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 157). No earlier round used seeds 1570xxxx: judged153
to judged156 played 1535xxxx, 1541xxxx, 1555xxxx and 1560xxxx. All 40 games
ended `last_standing`, with 0 stalls, 0 rejected moves and 0 fallbacks
across 89,348 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 15700100–103 | dimir-ninjas, otc-grand-larceny, mkc-revenant-recon, blc-family-matters | one each | 13–19 |
| F2 | 15700200–203 | blc-family-matters, m3c-eldrazi-incursion, otc-grand-larceny, m3c-tricky-terrain | blc-family-matters 3, m3c-tricky-terrain 1 | 9–14 |
| F3 | 15700300–303 | mkc-blame-game, lcc-explorers-of-the-deep, mkc-deadly-disguise, otc-grand-larceny | lcc-explorers-of-the-deep 2, mkc-blame-game 1, otc-grand-larceny 1 | 10–16 |
| F4 | 15700400–403 | lcc-ahoy-mateys, blc-family-matters, lcc-veloci-ramp-tor, azorius-counters | blc-family-matters 3, lcc-veloci-ramp-tor 1 | 9–14 |
| F5 | 15700500–503 | golgari-reanimator, selesnya-tokens, dsc-jump-scare, lcc-ahoy-mateys | lcc-ahoy-mateys 2, golgari-reanimator 1, dsc-jump-scare 1 | 11–15 |
| F6 | 15700600–603 | mardu-vampires, group-hug, mkc-revenant-recon, blc-family-matters | mardu-vampires 3, mkc-revenant-recon 1 | 9–17 |
| F7 | 15700700–703 | lcc-veloci-ramp-tor, m3c-graveyard-overdrive, m3c-creative-energy, otc-quick-draw | lcc-veloci-ramp-tor 3, m3c-graveyard-overdrive 1 | 8–13 |
| F8 | 15700800–803 | dsc-miracle-worker, lcc-explorers-of-the-deep, dsc-death-toll, m3c-eldrazi-incursion | dsc-miracle-worker 3, lcc-explorers-of-the-deep 1 | 10–16 |
| F9 | 15700900–903 | blc-peace-offering, lcc-explorers-of-the-deep, lcc-blood-rites, blc-family-matters | lcc-explorers-of-the-deep 2, lcc-blood-rites 1, blc-family-matters 1 | 9–14 |
| F10 | 15701000–003 | mkc-blame-game, m3c-tricky-terrain, m3c-creative-energy, group-hug | mkc-blame-game 2, m3c-creative-energy 1, m3c-tricky-terrain 1 | 12–14 |

## Method: decisive turns

For each game, the decisive turns are each losing seat's last two rounds
and the winner's last round. Every priced window of those turns (2,331)
was listed
with the deciding seat's life, its pick and price and its three best
alternatives. Forced windows, trigger orders and passes with nothing above
+1 were dropped. Three scans then picked windows to read in full, with the
board, the deciding seat's hand and command zone, every seat's life, the
top twelve prices and the turn's log:

1. a pass while a real move was priced above +4, with no hold or wait as
   the reason;
2. a pick more than 4 below the window's top price, with no plan or hold
   as the reason;
3. every block window where the unblocked attackers' power was at least
   the defender's life and the pick was no block (or no more blocks).

The scans flagged 102 windows: 97 from the first two and 5 from the
third. 70 of the 97 carried a hold, wait, plan or land-drop reason
(instants and flash creatures held for an opponent's turn, waits for the
main phase in upkeep and draw, ninjutsu holds, second-main-phase wipes)
and were judged on that reason. The other 32 were read in full, and so
were 31 decisive turns
read end to end against what a strong player would do (cast, hold,
attack, block, target, tap). Where a pick needed explaining, `boteval
redecide` replayed it, and every replay matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10330** (new, tier 2): a damage division hands an opponent's Wrathful Raptors the damage that kills the bot | `judged-5d2b2c0e-2313-s3`. Seed 15700501 (F5, game 2), round 15, seq 2313. dsc-jump-scare on 5 life swung its team at lcc-ahoy-mateys (30). Curator Beastie (9/9) was blocked by Dire Fleet Daredevil, Otepec Huntmaster and Wrathful Raptors. Of the two divisions on offer it put 5 on the Raptors (+14.98) over 5 on the Daredevil (+14.26), as both kill two blockers. The Raptors dealt the 5 back to its face and it died in that combat. The other division hands back 2 | **fixed** (`feat/bot-r11-judged157-1`) |
| **#10335** (new, tier 2): held Path to Exile is spent on an attacker the bot's untapped 2/8 holds for free | `judged-783ea7d2-1548-s1`. Seed 15700600 (F6, game 1), round 8, seq 1548. group-hug on 10 life had held Path for Legion Lieutenant (+23.52) for a turn. When blc-family-matters attacked it with Steelburr Champion (6/6), it cast Path at the Champion (+6.52) in declare attackers, while Kynaios and Tiro of Meletis (2/8, untapped) could block it and live. The attacker's own decision read "blocked at a loss (bounces off)". The vampire attack killed the seat the next turn | **fixed** (`feat/bot-r11-judged157-2`) |

That's 2 wrong windows from 2 causes in the 31 decisive turns read in
full, both in four-seat games: 0.05 a game, the same as judged151 to
judged156.

**Looked at, not filed:**
- **Seed 15700102 (F1), round 14.** blc-family-matters on 15 life,
  heads-up against dimir-ninjas on 4, swung Zinnia (6/6) alone into five
  untapped creatures as a two-turn race ("0 now + 8 next turn ≥ their 4
  life; crack-back 3 < my 15"). A flashed Wan Shi Tong (10/10) ate it,
  and the Ninjas' next swing (Higure's unblockable, a ninjutsu Silent-Blade
  Oni) killed the seat. The crack-back model doesn't read Higure's
  activated evasion, and Wan Shi Tong was in a hidden hand. Kept home,
  Zinnia would have blocked. Arguable: the race had a real kill next turn.
- **Seed 15700401 (F4), round 9.** azorius-counters on 2 life swung its
  team, then Austere Command killed every creature on both sides. Rain
  of Riches was countered, and fourteen Citizen tokens made after the wipe
  killed it. With 19 cards in hand there were other lines, but none
  clearly better against a 15/15 and ten bodies.
- **Seed 15700402 (F4), round 8.** azorius-counters on 3 life, attacked
  for 12: Path to Exile at Cordial Vampire (6/6), Valley Floodcaller with
  flash, Dragonlord Ojutai blocks Goldspan Dragon, Floodcaller blocks the
  Daredevil, Dawn's Truce. It survived on 3. A strong line.
- **Seed 15700903 (F9), round 6, and seed 15700100 (F1), round 18.**
  Riot Control after blocks against lethal swings (21 at 12, 24 at 15).
  Correct.
- **Seed 15700200 (F2), round 9.** Calamity of Cinders convoked by tapping
  the bot's own seven creatures, so its 6 damage to each untapped creature
  killed only the opponents'. Priced only +0.98, but a good play.
- **Seed 15700503 (F5), round 7.** Deadly Rollick at Zimone (+8.64) over
  Temur War Shaman (+14.03), in response to Inscription of Abundance's
  fight on the bot's creature. Exiling the fighter, a commander with 11
  damage on the bot, was the better target.
- **Seed 15700201 (F2), round 9.** Azlask's pump in the second main phase
  (+0.50) is a mana sink after combat. Pointless but harmless: Abrade
  stayed payable.
- **Seed 15700301 (F3), round 15.** lcc-explorers on 7 life swung three
  creatures and died to exactly 7 from a flier and an unblockable
  creature. No blocker it kept home could have stopped either.

## The fix

**#10330, `feat/bot-r11-judged157-1`.** `damageKillsValue`
(`damage_kills.go`, #6901, `Config.DamageByKills`) priced a division only
by the blockers it kills. #6610's `reflected_damage.go` reads
`ReflectsDamageOf` for the bot's own reflectors only. So damage the bot
assigned to an opponent's Dinosaur under Wrathful Raptors (or Dragon under
Wrathful Red Dragon) was free. New `damage_reflect_back.go`, under the new
`Config.DamageReflectBack` (`config_answers.go`, beside
`DamageLordShrink`): each opponent row that declares `ReflectsDamageOf`
charges the amount the division deals its controller's creatures of that
subtype, once per row, at the bot's face (the opponent picks the target).
That total comes off at the life price (`LifeCostValue`), and a division
whose total is the bot's last life is refused (`suicideValue`). Nothing is
charged at a bot that can't be dealt damage or targeted. Replaying seed
15700501, the 5-to-Raptors division is refused and the 2-to-Raptors one is
charged 2 life (+9.22).

**#10335, `feat/bot-r11-judged157-2`.** `HoldInstantRemoval`
(`hold_removal.go`, #6596) lets held removal go at a pick in combat with
the bot (`inCombatWithMe`). In declare attackers that released Path at
the Champion and nowhere else, so the Champion was the best pick left.
Bisecting every `Config` switch on the logged window found it: with
`HoldInstantRemoval` off the pick is Legion Lieutenant. New
`held_attacker_hold.go`, under the new `Config.HeldAttackerKeepsRemoval`
(`config_answers.go`, beside `CombatOverHoldsRemoval`), with one call in
`holdsRemovalOpening`. On an opponent's turn an attacker at the bot is no
release when the bot's own creature holds it. Before blocks, that means an
untapped creature of the bot blocks it and lives (`blockerDies`), each
matched to one attacker, biggest first, never a menace or double-strike
attacker. After blocks, it means only the bot's surviving blockers block
it and nothing tramples over. Replaying seed 15700600, the bot passes
with "hold for an opponent's turn: Cast Path to Exile targeting Legion
Lieutenant (+23.52)". Of the 21 windows in this round's games where the bot
cast removal at an attacker on an opponent's turn, 5 had an untapped
creature that could block the attacker and live. Replayed, only this one
changes: the other four casts aren't held casts.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3071 positions
with each branch's own one):

| | `judged157-1` | `judged157-1`, `heuristic-without:DamageReflectBack` | `judged157-2` | `judged157-2`, `heuristic-without:HeldAttackerKeepsRemoval` |
|---|---|---|---|---|
| all | **2885 / 3072, 0 new misses** | 2884 / 3072, 1 new miss (`judged-5d2b2c0e-2313-s3`) | **2885 / 3072, 0 new misses** | 2884 / 3072, 1 new miss (`judged-783ea7d2-1548-s1`) |
| judged | 2455 / 2642 | 2454 / 2642 | 2455 / 2642 | 2454 / 2642 |

There are 187 known misses in each, unchanged. Develop's code misses both
new positions: both picks are the logged ones, and each position's
`at_capture` records it.

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `66850eb96`, `judged157-1` and
`judged157-2` play **the same 24 games, with the same winners on the same
turns**. That's 14 / 24, 58.3% (38.8–75.5%), Elo +58 (−79 to +196), pairs
3 / 1 / 8.

**Head to head for #10330** (`heuristic-without:DamageReflectBack`): two
seats with the change against two without (one against one heads-up).
Each deal was played in both seatings (two runs with the seats swapped,
same seeds), with `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text`, on tables with the two Wrathful Raptors decks
(lcc-veloci-ramp-tor, lcc-ahoy-mateys).

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| A: lcc-veloci-ramp-tor, lcc-ahoy-mateys, mkc-deadly-disguise, dsc-jump-scare | 15703100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| B: lcc-ahoy-mateys, blc-animated-army, lcc-veloci-ramp-tor, selesnya-tokens | 15703200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| C: lcc-veloci-ramp-tor / golgari-reanimator | 15703300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| D: lcc-ahoy-mateys / dsc-jump-scare | 15703400–411 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **96** | **48** | **50.0% (40.2–59.8%)** | **0 / 0 / 48** |

In every deal the same chair won in both seatings: the change was inert.
It fires only when the bot's attacker is blocked by a creature an
opponent's reflecting row covers. In this round's 40 games that was 1 of
62 damage-assignment windows, the judged one.

**Head to head for #10335** (`heuristic-without:HeldAttackerKeepsRemoval`),
the same way, on tables with group-hug (Kynaios and Tiro) and
azorius-counters (Path to Exile, Swords to Plowshares) against
mardu-vampires. The run is on `judged157-2` at `7a7388f5c`, whose code is
its head's.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| E: group-hug, mardu-vampires, azorius-counters, blc-family-matters | 15703500–511 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| F: azorius-counters / mardu-vampires | 15703600–611 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **48** | **24** | **50.0% (36.4–63.6%)** | **0 / 0 / 24** |

This change was inert in those deals too, with 0 stalls in either head to
head. Neither run can show a gain at this size, and neither shows a
regression.

**Tests:** the full `go test ./...` passed on develop `66850eb96`, 101
packages ok, exit 0 (`go test -p 2 -timeout 170m ./...`, local Go 1.27.5,
since Docker isn't up). On each branch, `go test ./internal/aiseat/...
./internal/botarena/... ./cmd/boteval/... ./internal/docsguard/...`
passed. On `judged157-2` that took a change to
`TestAChipAttackLetsNoHeldRemovalGo`: its "a 1/1 the bot blocks" case
blocks with a 0/4 Wall that lives, which the new switch now holds too, so
the test turns that switch off and still measures `HoldThroughChip`
alone. The new tests (`TestDivisionKeepsTheRaptorsOffTheBotsLastLife`,
`TestReflectedBackCountsTheDinosaursDamage`,
`TestPathIsKeptFromAnAttackerKynaiosHolds`,
`TestAnAttackerNothingHoldsStillReleasesPath`) are fixed tables, not
randomized, and pass with `-count=20`. `go vet` is clean, and
`golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/...` reports 0 issues on each branch. The two
branches merge cleanly with each other and with the queued
`judged155-1`, `judged155-2`, `look44-1` and `judged156-1`.
