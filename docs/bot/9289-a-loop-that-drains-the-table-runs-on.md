# A loop that drains the table runs on to the win (#9289, S75)

`Config.StopCastLoops`, `StopActivationLoops` (`cast_loop.go`, #7874,
#8241) and `StopOptionalLoops` (`optional_loop.go`) stop a loop only the
bot can stop at 25 casts, activations or "you may" yeses of the same move in
a turn: CR 732.2a leaves the number of iterations to the loop's controller,
and a bot that never says "stop" never ends its turn. They stopped every
loop at 25, including one that was winning. data70's seed 7007407 loop
(Marauding Raptor, Pitiless Plunderer, Skeleton Crew, Oathsworn Vampire cast
from the graveyard) with Zulaport Cutthroat beside it drains each opponent
by 1 each time round, and three opponents at 30 need 30 times round. The
bot stopped at 25 with all of them alive.

With `Config.WinningLoopsRunOn` (on, `winning_loop.go`), past the cap a
capped move is still offered while the loop is making progress, read from
the board alone. Progress means the opponents' remaining life (each alive
opponent's life, floored at 0; a teammate is no opponent) is strictly lower
than when the bot last made the same move this turn, and the bot's own life
is no lower. Every iteration past the cap lowers a whole number that never
goes below 0, so the loop ends; `winningLoopCeiling` (400 in a turn) bounds
it outright. A loop that drains nobody (Skeleton Crew's Pirates alone), drains
the bot as well, or stops draining, stops at the cap as before. Off it is
`heuristic-without:WinningLoopsRunOn`; `BaselineConfig()` turns it off.

Measured in [9289-a-loop-that-drains-the-table-runs-on](../bot-measurements/9289-a-loop-that-drains-the-table-runs-on.md). Tests: `winning_loop_test.go` (each case, the ceiling, the switch) and
`aiseat/winning_loop_game_test.go`, which plays the Zulaport version of the
loop whole-engine with the real catalog: the bot wins in the turn, and with
the switch off it stops at the cap with the game still on.
