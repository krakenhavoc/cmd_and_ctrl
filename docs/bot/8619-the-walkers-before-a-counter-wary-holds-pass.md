# The walkers before a counter-wary hold's pass (#8619, S75)

`Config.CounterHoldActivatesLoyalty` (`counter_wary_activate.go`, read in
`counter_wary.go`; in `config_bodies.go`; off in `BaselineConfig` and as
`heuristic-without:CounterHoldActivatesLoyalty`).

**What was wrong.** `WaryOfOpenCounters` (#7978, ADR 0246) holds a key spell for
a later turn when an opponent may hold a counter. It looks for another cast to
make in the key spell's place, and passes when there is none. A loyalty ability
isn't a cast, so the pass ended the main phase with every walker unused, and a
loyalty ability can only be activated in that window (CR 606.3). In seed 2051103,
heuristic1 held The Eternal Wanderer against a 67% risk on turns 14, 15, 16, 18
and 19. Each time it passed with Oko, Thief of Crowns' +1 (up to +7.66), Karn,
the Great Creator's +1 (+1.10) and Teferi, Time Raveler's +1 (+0.90) on offer.

**What it does now.** A hold that would pass first takes the best loyalty
activation priced over `PassThreshold`. The reason is the hold's, followed by
`<activation> first`. The next window asks the hold again, so each walker is used
in turn before the pass. No counterspell answers an activation, so the risk the
hold plays around doesn't bear on it. A cast alternative (bait, or a cast instead
of the key spell) still comes first, as before.

`counter_wary_activate_test.go` pins it on #7978's table with a walker's +1
added: the hold passes with the switch off and takes the +1 with it on.

Measured in [../bot-measurements/8614-8619-loyalty-activations-a-turn-lost.md](../bot-measurements/8614-8619-loyalty-activations-a-turn-lost.md).
