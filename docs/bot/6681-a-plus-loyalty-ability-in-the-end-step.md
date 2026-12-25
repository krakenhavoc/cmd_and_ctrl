# A plus loyalty ability in the end step (#6681, S75)

A loyalty ability may be activated once per turn (CR 606.3), so the
activation a turn offers is gone when the turn ends. Teferi, Master of
Time may activate his on any player's turn, and in 48 decision-logged
games the bot used one on an opponent's turn only in an upkeep (4 times)
and in 0 of 18 opponents' end steps: his +1 loot is priced at 1.00, under
`InstantThreshold`, and ADR 0126 §5's leftover bar is for moves that cost
only mana and taps. With `Config.LoyaltyInEndStep` (on,
`loyalty_eot.go`), a loyalty ability that adds loyalty and costs nothing
else needs only `LeftoverThreshold` in an end step with an empty stack,
the last window in which the turn's activation is still there; the
reason says `loyalty activation this turn`. A minus ability keeps the
normal bar. `BaselineConfig()` turns it off; `heuristic-noloyaltyeot`
seats today's heuristic without it.
