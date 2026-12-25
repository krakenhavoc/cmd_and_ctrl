# Life bars as a share of the starting life (#7192, S75)

`BlockChumpLife` (8) and `Weights.DangerLife` (10) were absolute totals
tuned for a 40-life Commander table, where 8 is a fifth of the starting
life. At a 20-life duel it is two fifths, so most of a Standard game was
played "desperate": in 120 Standard self-play games the bot chumped 62
times with 5 or more life to spare after taking the hit, throwing an
attacker away to save two or three points.

With `Config.ScaleLifeToStart` (on, `start_life.go`; the owner's decision
of 2026-12-22 on #7192) each bar is the same share of the table's starting
life (`settings.starting_life`) that it is of 40, rounded half up: a
20-life seat chumps at 4 and feels danger under 5, a 30-life seat uses 6
and 8, and a 40-life table, or a view without settings, keeps 8 and 10.
`DangerLife` carries the life curve with it (`MarginalLife`,
`LifeCostValue`, the crack-back's `lifeLossCost`), and the same switch
scales the bars defined by it or by the same 40-life share:
`BlockCardTradeLife` (20), `phyrexianLifeFloor` (10) and
`doomedOutletLifeAfter` (10). `FinishLife` and `ConcedeLife` (3),
`LifeFloor` (1) and `doomedOutletMaxLife` (2) stay absolute: they measure
a burn spell's reach or a single payment, not a share of the game.
`BaselineConfig()` turns it off; `heuristic-fixedlife` seats today's
heuristic with the absolute bars.

`Config.ScaleReserveLife` (on) scales `ReserveLife` (25) the same way,
under `ScaleLifeToStart`: the bot keeps `AttackReserve` bodies home below
13 at a 20-life table rather than from its first turn. It changes
attacks rather than blocks, so it has its own switch;
`heuristic-fixedreserve` seats today's heuristic without it.
