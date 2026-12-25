# Hydroid Krasis's half-X draw (#7138, S75)

Hydroid Krasis's cast trigger ("you gain half X life and draw half X
cards, round down each time") declared nothing, so the cast was priced by
its X/X body alone and the bigger X always looked better. In seed 124803
(#7124's closeout1 audit) simic-ramp cast it for X=20 at a 22-card
library with a full hand, discarded twelve at cleanup and decked two
rounds later at 73 life. The card now declares `draws_is_x` and
`gain_life_x` with `halves_x`, and with `Config.PriceHalfXDraws` (on)
`draw_value.go` counts half the announced X, rounded down, as cards, so
the hand room (`PriceDrawRoom`) and the library horizon
(`DrawsKeepHorizon`, `library_horizon.go`) see them. `BaselineConfig()`
turns it off; `heuristic-krasisbody` seats today's heuristic without it.
