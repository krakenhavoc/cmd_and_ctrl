# A flicker spares the teammate's creatures (#9691, S75)

2026-12-28 UTC, develop `bbb8a0a290` plus #9479's commit and this change. Switch:
`Config.TappedFlickers` (`heuristic/tapped_flicker.go`, in `config_permanents.go`; off =
`heuristic-without:TappedFlickers`). On in `DefaultConfig`, off in `BaselineConfig`.
#9479's `PriceTapSpells`, which ships off, was on for both sides of these runs.

## Cause

The issue's game replays move for move (seed 12012506), but both Storm Crows were
**tokens**. The flicker did not return them tapped, it lost them for good (CR 111.7). The
+0.40 was the flat price of a pump on the bot's side: `flickerValue` knew only the bot's
own permanents. The teammate's nontoken creature was worth 0, and so was an opponent's.

| window of 12012506 | off | on |
|---|---|---|
| turn 6, first main phase | the teammate's Storm Crow (+0.40) | pass |
| turn 7, first main phase | the teammate's Storm Crow (+0.40) | pass |

Both are fixtures. They pass because no tap opened a better attack there. With the switch
on, the replayed game saves the teammate's Ms. Bumbleflower from an opponent's Reality
Shift on turn 7 (+2.38), and the same team wins on turn 9 instead of 12.

A first version read the teammate's own trigger targeting its creature as an opponent's
removal, and flickered Ms. Bumbleflower for nothing in one arena game. That is fixed and
has a test, and the runs below are from after it.

## Tests

`tapped_flicker_test.go` and `tapped_flicker_window_test.go`. With the switch forced off
every test fails.

## Strength suite

2789 of 2978 before and after, the same misses, 0 new. It holds no team tables, so it only
shows that nothing else moved.

## Head to head

Two-Headed Giant, a team on against a team off, `--rotate --lockstep --block-grace 0
--turn-budget 40`, each deal played with the policies both ways round, 0 stalls:

| table | seeds | games | switch on | 95% CI |
|---|---|---:|---:|---|
| `m3c-creative-energy`, `m3c-eldrazi-incursion`, twice (a Displacer in all four decks) | 9691200-223 | 48 | 24 (50.0%) | 36.4%-63.6% |
| the issue's four decks | 9691000-011 | 24 | 12 (50.0%) | 31.4%-68.6% |
| the same, `m3c-creative-energy` for `dsc-death-toll` | 9691100-111 | 24 | 12 (50.0%) | 31.4%-68.6% |
| the issue's four decks | 12012500-511 | 24 | 12 (50.0%) | 31.4%-68.6% |

In every deal the same chairs won both ways round, so the switch decided no game. In the
last three tables it changed no Displacer pick either, so only the first is a test of it:

| Displacer activations, first table | off | on |
|---|---:|---:|
| at the teammate's token | 3 | 0 |
| at an opponent's untapped creature, not a token | 0 | 2 |
| at an opponent's token | 6 | 6 |
| at the bot's own creature | 1 | 0 |

That shows no regression, and no gain. The tally rows name `e49fbb7fffdb`, a local commit
made before the three changes were split, which is not in the history.
