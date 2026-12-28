# A steal its row says is brief (#9417, S75)

`Config.DeclaredThreatensAreBrief` (`threaten_declared.go`). Taking a creature from
an opponent this turn's attack already kills buys nothing if the steal lasts, since
the creature leaves with its owner, so `StealLeavesWithOwner` (#7022) prices it at 0.
It told a lasting steal by its label: "gain control of" with no "until end of turn".

Hideous Taskmaster's label is "gain control of up to one creature each opponent
controls". With opponents at 3 and 1 life, every creature of theirs and "no target"
scored 0.00, so the first listed won: a tapped Kiora's Follower over an untapped
Aberrant 6/6, and a tapped Jolrael 1/2 over an untapped Wildsear 6/6.

The rows of Hideous Taskmaster and Molten Primordial now declare a threaten
(`TargetPurpose.Threatens`), and with the switch that declaration is read before the
label. `PriceThreatens` (#7025) then prices each pick by the swing it adds. Both build
their clauses as they trigger, one for each opponent, so the catalog's check lets such
a row declare a threaten, as it does a return to hand.

The labels stay as they are: they are the rows' names in saved games. A row that
declares nothing is still read by its label. `BaselineConfig()` turns the switch off;
`heuristic-without:DeclaredThreatensAreBrief` seats today's heuristic without it.
Games: [bot-measurements/9417](../bot-measurements/9417-a-steal-its-row-says-is-brief.md).
