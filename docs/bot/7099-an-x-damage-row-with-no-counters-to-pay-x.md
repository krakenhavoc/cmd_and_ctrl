# An X-damage row with no counters to pay X (#7099, S75)

`Config.ZeroXDamageIsEmpty` (`empty_activations.go`'s `zeroXDamageOnly`).
An activated row of the bot's own that only deals X damage, with X paid by
removing counters of a kind its source holds none of, can only deal 0. It
is priced as an empty activation, below the pass, beside #7183's zero-X
row that gives up its source. The same row with counters on its source,
or a row that does more than the damage, is priced as before.

In #3615 judged40 (`judged-24e92ca6-1324-s0`) Arcbound Javelineer, its
modular counter gone, tapped to deal 0 damage to Bola Slinger attacking
another seat, priced +2.50 as a removal pick. `BaselineConfig()` turns it
off, and `heuristic-zeroxdamage` seats today's heuristic without it.
