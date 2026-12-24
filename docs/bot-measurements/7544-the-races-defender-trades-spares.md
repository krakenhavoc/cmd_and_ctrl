# The race's defender trades a spare blocker for any attacker (#7544)

`Config.RaceDefenderTradesSpares`, described in [bot.md](../bot.md). Each row
is `boteval strength --no-suite --baseline
heuristic-without:RaceDefenderTradesSpares`: today's heuristic against itself
with the switch off, both seatings, 48 games.

| tables | result | deal pairs won both ways (with / without) |
|---|---|---|
| curated, `--seeds 8` | 24 / 48, 50.0% (36.4–63.6), Elo +0 | 0 / 0 |
| precon, `--tables precon --seeds 4` | 23 / 48, 47.9% (34.5–61.7), Elo -14 | 1 / 2 |

**How often it matters.** Asking both configurations every decision of the
first 24 curated games (`--seeds 4`) and the first 24 precon games
(`--seeds 2`), they differed in 7 of at least 12,000 decisions (at least
1,010 windows with an attack on offer), and in 8 of at least 12,000 (at
least 1,164). All were attacks. Most of them come twice, once per seating
of the same deal. The games can't measure a switch this rare.

The suite passes 2281 of 2696 against 2282. `judged-b21546e3-2424-s2` is
lost, none is gained, and `judged-ba78ca9d-1686-s1` stays a miss but no
longer makes the attack its judge rejects. Those figures are from before
roll-up 61; the switch itself has not changed since.

**What the owner accepted** (2026-12-24): the Sage stays home from Lord
Windgrace (a known miss now), and the Swiftfoot Boots stay on Goreclaw at 40
life against one Typhoid Rats (`TestBootsMoveFromGoreclawToBayouGroff`). The
second is close. The race does not count Goreclaw's attack pump, which only
the kill check reads. Adding it in `raceNumbers` did not move the Boots and
broke `TestAttackTriggersCountTowardTheAttack`, so it is not here.

**Not kept: `decideBlock`'s whole rule.** Without the limit that the blocker
is worth less than the attacker, the defender also trades a Bear for a Bear
at a low life total. An earlier draft that did so failed three more pinned
tests (`TestRaceSendsTheSwingThatEndsSoonest`,
`TestRaceCountsACommanderItsControllerCannotRecast`,
`TestRaceKeepsTheReserveHome`) and gained one position
(`judged-9fa3cab9-1337-s1`). It was not measured in games.
