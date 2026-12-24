# A cast that needs a land of a type (#7442)

`Config.CastNeedsLandTypes` (`cast_land_types.go`): a cast whose purpose
declares `needs_land_types` is declined while the bot controls no land with
one of them. In data49's seed 7490216 B, turn 4, March from Velis Vel was
cast with two Islands and a Forest. `cast_land_types_test.go` holds that
board, which fails with the switch off, and the boards where the cast keeps
its price: Urza's lands, one Desert, a Gate that is also an Island.
`heuristic-landlesscasts` seats the switch off. No games were run for it.
