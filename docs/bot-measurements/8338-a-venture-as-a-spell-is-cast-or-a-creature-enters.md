# A venture as a spell is cast or a creature enters (#8338)

`Config.PriceVentureCastTriggers`, bot205, develop `831d5b612` (roll-up 123) plus
the branch, 2026-12-27 UTC, with the `work/s82-cards` dump, `GOMAXPROCS=1`.

No arena deck plays Varis, Silverymoon Ranger, Radiant Solar or any other venture
card, so no game can show the switch. `venture_cast_triggers_test.go`'s positions
are the evidence.

`boteval strength --tables curated --seeds 4 --parallel 1` against the pin
`7f9090ce8b6f`: 15 / 24, 62.5% (42.7–78.8%), Elo +89, pairs 4 / 1 / 7 split,
0 stalls. That is identical to develop `831d5b612` game for game (24 of 24: the
same winner on the same turn). The suite is 2754 / 2950 on both, with 0 new misses.
