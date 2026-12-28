# A Labyrinth leaves other seats' blocks alone (#9469, S75)

2026-12-28 UTC, develop `bbb8a0a290` plus #9479's and #9691's commits and this change.
Switch: `Config.CombatRemovalSparesTheirBlocker` (`heuristic/combat_removal_blocker.go`, in
`config_attack.go`; off = `heuristic-without:CombatRemovalSparesTheirBlocker`). On in
`DefaultConfig`, off in `BaselineConfig`. #9479's `PriceTapSpells`, which ships off, was on
for both sides of these runs.

## Cause

As the issue says: `combatRemovalElsewhere` (#8302) lets every creature that isn't attacking
through at its removal price. **The issue's window no longer comes up.** Its command, seeds
13570400-403, plays the same games on develop, with the switch on and with it off. In 13570402
seat 2 now uses the Labyrinth on turn 7 while attackers are declared, at Pyrogoyf (+10.96),
and no window of the four games offers it another fight's blocker.

The issue's board, modelled as a unit position (a 6/7 blocked by a chump), was +3.18 and is
now declined. A game from the head to head below had the same fault, and is the fixture: on
turn 12 seat 3 attacks seat 0, and seat 1 takes a face-down 2/2 of seat 0's out of its
block (+4.02). With the switch on it passes.

| a 6/7 at another opponent | life | off | on |
|---|---:|---:|---:|
| blocked by a 2/3 or a 2/9 | any | +3.18 / +5.34 | declined |
| with trample, blocked by a 2/3 it kills | 29 | +3.18 | declined |
| with trample, blocked by a 2/9 | 29 | +5.34 | +2.30 |
| the same, lethal once the blocker is gone | 6 | +5.34 | +27.30 |

## Tests

`combat_removal_blocker_test.go` and `combat_removal_blocker_window_test.go`. With the switch
forced off they fail, except `TestLabyrinthKeepsTheBotsOwnFights`, the guard that an attacker
at the bot, a blocker of the bot's or its teammate's attacker, and the bot's own blocker
keep their price.

## Strength suite

2789 of 2978 before and after, the same misses, 0 new.

## Head to head

`mkc-blame-game`, `mkc-deadly-disguise`, `mkc-deep-clue-sea`, `mkc-revenant-recon` (all four
hold a Labyrinth), two on and two off, seeds 9469000-047, `--rotate --lockstep --block-grace
0 --turn-budget 40`, one seating, 0 stalls: **27 / 48, 56.2% (42.3%-69.3%)**.

The choice is rare. Of 14 Labyrinth activations one was at another fight's blocker, by a
seat with the switch off, and only 6 windows offered one. So the games show no regression
and nothing more.

The tally row names `45d8df2d16d3`, a local commit made before the three changes were split,
which is not in the history.
