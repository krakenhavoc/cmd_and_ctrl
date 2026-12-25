# A double striker's two hits in a block (#3615 blocks1, S75)

`decideBlock` read the damage coming at the bot as each attacker's
`connects`, one hit of its power, so an unblocked double striker counted
half. Aurelia, the Law Above with Embercleave and three others came at
the bot on 23 for 25; it read 14, chumped one attacker and passed a free
block of a 3/3 first striker with Stella Lee (2/4), ending on 3 rather
than 6.

`Config.BlockDoubleStrike` (on, `block_double_strike.go`): in the
desperate test, the life a block saves and the commander-damage track,
an unblocked double striker connects for twice its power (CR 702.4b).
A blocked one with trample connects for twice its power less what its
blockers absorb: its first hit kills them, and its second goes to the
player whole. A blocked one without trample still connects
for nothing. `BaselineConfig()` turns it off; `heuristic-blockonehit`
seats today's heuristic without it.
