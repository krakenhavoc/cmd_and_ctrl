# A blocker that grows, and a blocker that keeps its counters (#7730, #7726, S75)

`Config.BlockPricesSizeGrowth` (`size_growth.go`, #7730). `blockerLoss`
priced Old Stickfingers at today's 1/1, so a double block on Satya
(3/5) spent it before a face-down Phyrexian Arena, a vanilla 2/2 for
good (`judged-7f2eb85e-772-s3`). A blocker whose size is a count
(`size_counts`) is now charged as the body it grows to over two turns,
one more of what it counts each turn. Old Stickfingers declares
`"graveyard_creature"`. A size that counts a hand is left as it is. `heuristic-without:BlockPricesSizeGrowth` seats
today's heuristic without it.

`Config.BlockChargesWither` (`size_growth.go`, #7726). A blocker that
survives cost nothing in `blockLossValue`, though a wither or infect
attacker's damage stays on it as -1/-1 counters (CR 702.80a, 702.90b),
so the bot blocked Village Pillagers (5/5 wither) with Valgavoth (8/6)
at 12 life when Harsh Mentor could chump it and Valgavoth block Kellogg
(`judged-6d3a0a0e-2449-s3`). The damage the attacker has left after the
kills goes on the survivor it costs most, short of lethal, and that
survivor is charged the share of its `blockerLoss` the counters take of
its toughness. A block needed to survive is still made.
`heuristic-without:BlockChargesWither` seats today's heuristic without
it.
