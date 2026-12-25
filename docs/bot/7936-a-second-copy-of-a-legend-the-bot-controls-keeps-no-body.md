# A second copy of a legend the bot controls keeps no body (#7936, S75)

`Config.DuplicateLegendCasts` (`legend_duplicate_cast.go`). A legendary
permanent spell whose name a legendary permanent the bot controls already has
loses one of the two to the legend rule (CR 704.5j) as it enters. Such a cast is
priced like #7461's doomed body (`purposeSet.doomedBody`): no lasting body, and
none of the yields a permanent that stays brings. Its enters effect keeps its
price, since it resolves before the legend rule is checked. Copies are #7621's
and #7575's.

In data73 (seed 7307509, turn 6) the bot cast a second Krenko, Mob Boss for 4
mana beside its own untapped one, and the legend rule put one into the
graveyard. `BaselineConfig()` turns it off;
`heuristic-without:DuplicateLegendCasts` seats today's heuristic without it.
[Measurement](../bot-measurements/7936-a-second-copy-of-a-legend.md).
