# Devour counts the tokens its counters make (#9419, S75)

2026-12-28 UTC, develop plus #9393 (`7eb4a4be8c`). Switch:
`Config.DevourCountsCounterRows` (`heuristic/devour_counter_rows.go`, in
`config_permanents.go`; off = `heuristic-without:DevourCountsCounterRows`). On in
`DefaultConfig`, off in `BaselineConfig`.

Where the entering creature has an upkeep row that makes a token for each +1/+1
counter on it, each counter a devour buys is also worth `TokenWeight` a firing
over the two upkeeps `engine_yield.go` counts. Each round of opponents' turns
the devourer has to live through halves it (`counterRowSurvival`, a chosen value,
not a measured one), so a counter earns 0.5 × (0.5 + 0.25) = 0.375.

Mycoloth is the only devour card with such a row. The row's purpose does reach
the bot at the prompt: Mycoloth is on the stack, and the recorded view carries
`fires: your_upkeep` and `tokens_counted: source_plus_one_counters` there.

## The issue's window

`mkc-revenant-recon, lcc-explorers-of-the-deep, blc-squirreled-away, dsc-death-toll`,
seed 9420020, turn 7, replayed on the base. Each 2/2 Wolf token priced −0.60 and
now prices +0.15.

| | Mycoloth eats |
|---|---|
| switch off | nothing |
| switch on | the four Wolves, not Moonstone Eulogist or the commander |

It enters as a 12/12 that makes eight Saprolings an upkeep. The margin is small:
a 3/3 token would still be kept.

## Suite and games

Measured with #9416 and #9420, in
[9420-x-cards-by-mana.md](9420-x-cards-by-mana.md#suite-and-games): the suite is
2773 / 2964 with and without them, and 48 games on against off went 23 / 48
(95% CI 34.5%–61.7%). They check for a large regression only and show no gain.
