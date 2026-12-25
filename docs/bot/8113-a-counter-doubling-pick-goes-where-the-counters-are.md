# A counter-doubling pick goes where the counters are (#8113, S75)

Strixhaven Rivalry's chaos ("double the number of each kind of counter on any
number of target permanents you control") priced every target at the flat pick,
so the first set won: a Forest and a once-countered Llanowar Elves beside Cazur,
Ruthless Stalker with five (data87, seed 8087102). `Config.PriceDoubleCounterPicks`
(`double_counter_pick.go`) reads the clause's wording ("double the number of each
kind of counter", "double the counters", as Deepglow Skate's says too) and prices a
pick by what doubling adds on each target. +1/+1 counters on the bot's own
creature are priced at `counterHostGain`, as the same counters put there would be.
Every other counter is a flat half of `Weights.Power` apiece: loyalty and the rest
help their controller, and −1/−1 counters hurt it. On an opponent's permanent each
is priced the other way round. A permanent with no counters adds nothing.

The sets themselves came in battlefield order. A multi-slot `pick_target` walks
them only up to `MaxExpansionPerSource`, so Nelly Borca, the one creature with
counters on a sixteen-permanent board, was never offered. When the sets don't all
fit, `legal` now ranks the candidates through `Options.OrderTargets` first, as a
cast's targets are ranked. A harmful clause keeps the engine's order.
`BaselineConfig()` turns the pricing off;
`heuristic-without:PriceDoubleCounterPicks` seats today's heuristic without it.
