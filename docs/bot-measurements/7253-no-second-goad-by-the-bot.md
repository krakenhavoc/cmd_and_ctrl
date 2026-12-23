# No second goad by the bot (#7253, S75)

`Config.GoadSkipsGoaded` (`goad_regoad.go`; off = `heuristic-regoad`), rebuilt from judged25's RETURNED `feat/bot-r11-judged25-2`. judged25's `judged-7dd0826f-3023-s1` (seed 263600, otc-most-wanted, round 16: Laurine sacrifices a Mercenary to goad Nelly Borca again) is in the suite and passes, and judged23's `judged-061a0ad8-2520-s2` (Laurine spends the last Blood on an already goaded Zinnia) passes now, so its known-miss line goes. `TestTheBotDoesNotGoadACreatureItAlreadyGoaded` fails with the switch off. Measured on develop `70ecc233c` (roll-up 47) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-regoad`, otc-most-wanted (Laurine) with mkc-blame-game, dimir-ninjas and lcc-ahoy-mateys | 725300–725331 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, develop then the branch | 743000–743003 | 48 | 24 / 24 → 23 / 25, 47.9% (34.5–61.7), Elo −14; 47 games the same winner on the same turn, 1 flip to the pin (MKC table, 743003) |
| the MKC table (Nelly Borca, Agitator Ant) against the pin, develop then the branch | 744000–744007 | 16 | 10 / 6 both; all 16 the same winner (15 on the same turn) |
| strength suite | | 2200 positions | 1838 on the branch against develop's 1836 on 2199 (the new window and the judged23 one), the pin 687, no new miss |

The games cannot tell it from noise: the one flip against is matched by a replay of that lineup alone at 743003, where the branch wins both seatings and develop one. It is kept because it removes a clearly wrong decision with no regression in the suite.

## A modal fight bullet is priced by who survives (#7456)

`Config.PriceFightBullets` (`fight_bullets.go`) prices a chosen mode's
"Target creature you control fights target creature you don't control"
bullet as the fight (see [bot.md](../bot.md)). Off, as the arena's
`heuristic-fightbulletflat`, data48's 7481302 B (table 13, turn 6) priced
Dromoka's Command's sacrifice plus a fight at +8.07 whether Wingmate Roc
3/4, Tireless Provisioner 3/2 or Prosperous Innkeeper 1/1 fought the 5/5
Steelbane Hydra. The bot sent the Roc, which died. With it, the three
fights are priced below the sacrifice plus a counter on the Roc (+3.10),
which the bot casts. `TestALosingFightBulletIsNotRemoval` pins that board
with the switch on and off, and `TestAWinningFightBulletKeepsItsPrice` pins
a fight the bot wins and a counter bullet that grows its fighter first.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-fightbulletflat`: `ta11c-14-wug` (Dromoka's Command) at three tables, `dsc-jump-scare` (Inscription of Abundance) at two | 7485000 + 100·table, 16 deals | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5, pairs 1 / 0 / 63 |
| data48's four tables that hold those decks, against the pin, switch on and off | 7480000, 7480800, 7481200, 7481300 (12 deals each) | 96 | 58 / 38 both, 60.4% (50.4–69.6); 90 games the same winner, 3 flips each way, all six at Dromoka's Command and each pick sound |
| `boteval strength --seeds 8` against the pin, switch on and off | 1000–1007 | 48 | 25 / 23 both; all 48 games the same winner on the same turn |
| strength suite, switch on and off | | 2305 | 1910 both (pin 708), no new miss |

The cards are rare, so the games cannot tell the fix from noise. It is kept
because it removes a clearly wrong pick, a fight that loses the bot's
creature and kills nothing priced as removal, with no regression in games
or the suite. A whole-spell fight (Prey Upon) is not read: its two clauses
look like those of a bite that does not declare `bites`.
## A counter saves an engine's yield (#7204)

`Config.CounterReadsYield` (`counter_threat.go`, `yieldFor` in
`opposing_yield.go`; see [bot.md](../bot.md) and
[ADR 0243](../decisions/0243-what-an-opponents-draw-pays.md)) adds what a
permanent's declared firing rows will yield to what countering a spell at it
is worth, and Consecrated Sphinx declares `{fires: opponent_draw, draws: 2}`.
Off, as the arena's `heuristic-counterbodyonly`, the just-cast Sphinx is a
4/6 flier and Doom Blade takes it with a free Force of Negation in hand
(170015 A, turn 5). `TestForceOfNegationSavesConsecratedSphinx` rebuilds that
window and pins it with the switch on and off, and for the same body without
the row. The strength suite keeps its known misses, no more and no fewer.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-counterbodyonly`, two tables with esper-control's Sphinx: esper-control, simic-ramp, mono-black-aristocrats, izzet-spellslinger; esper-control, gruul-counters, boros-voltron, mono-black-aristocrats; both seatings, rotated | 1500000–1500005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |

The declaration is on both sides of that run. The games cannot tell the
switch from noise: no deal reached a different winner. It is kept because it
fixes a clearly wrong pass with no regression in games or the suite.

These games, #7080's below and the 16 against the pin ran before a slip in
the same change was fixed: `yieldFor` counted a "whenever you attack" payoff
for a seat with no creature when any seat had one. Both sides of each head to
head had it. `TestOpposingYieldCountsAttacksOnlyBesideItsControllersCreature`
pins the fix; the games were not replayed.

## Foods feed a life-gain payoff (#7080)

`Config.FoodFeedsLifePayoffs` (`food_life.go`; see [bot.md](../bot.md)) counts
the bot's Foods as life-gain events and prices eating one by what the event
pays. Off, as the arena's `heuristic-foodlifeblind`, Gourmand's Talent's
level 2 with two Foods and no other life gain is the flat 0.50.
`TestGourmandsLevelTwoCountsFoods` pins the level's price and
`TestEatingAFoodIsPricedByItsPayoff` the Food's: unchanged with nothing to
feed, dearer when it makes a Raccoon, and kept once this turn's Raccoon is
made or before level 2 is gained. The strength suite does not change.

Ten logged games of one policy in all four chairs (blc-peace-offering,
blc-animated-army, blc-squirreled-away, blc-family-matters, seeds
1520000–1520009), before and after:

| | switch off | switch on |
|---|---:|---:|
| windows offering Gourmand's Talent's level 2 | 52 | 48 |
| of those, with a Food-shaped token on the bot's board | 10 | 7 |
| level 2 taken | 1, at 0.50 | 2, at 8.70 and 4.35 |
| Foods eaten for a Raccoon | 0 | 2 |
| Foods eaten at the flat 0.50 | 7 | 7 |

The tokens eaten for a Raccoon were Landers the Talent had made Foods. One of
the ten games had another winner. The Foods eaten at the flat price were
eaten by both policies, with no life-gain payoff on the board; in two of
those games it also held Savvy Hunter, whose "Sacrifice two Foods: Draw a card" would
rather have kept them.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-foodlifeblind`: the table above; blc-peace-offering, blc-squirreled-away, mono-red-aggro, esper-control; both seatings, rotated | 1510000–1510005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| the same, the first table alone | 1540000–1540011 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 1 / 0 / 11 split |
| against the pin, with #7204's switch too: esper-control, simic-ramp, mono-black-aristocrats, izzet-spellslinger; the first table | 1530000–1530003 | 16 | 9 / 7, 56.2% (33.2–76.9), Elo +44; pairs 2 / 1 / 5 split |
| the same deals on develop `377680745` | 1530000–1530003 | 16 | 9 / 7, Elo +44: the same winner in all 16 |
