# A mana reserve counts a Signet beside the source that feeds it (#9941, S75)

The mana keep (`keep_mana.go`) prices the sources a cast should leave untapped. It left
every filter out of its sources, a Signet among them, because a filter makes nothing
without mana of its own. In seed 14711201 (four-seat T12), round 6, seat 0, the plan was
Aminatou, Veil Piercer {1}{W}{U}{B} → Mirrormade {1}{U}{U}, from Glacial Fortress,
Command Tower, Dimir Signet, two Swamps and two Plains. Without the Signet, Mirrormade's
reserve came up one {U} short beside Aminatou, so the plan reserved nothing, and
Aminatou's payment could spend both blue lands.

With `Config.KeepCountsFilters` (`keep_mana_filter.go`), a filter whose input is one
generic mana is a source. It pays a coloured symbol only, and only together with a
feeder that the same reserve takes at the same price, so the enumerator locks the pair
whole or not at all. The feeder is spare mana the reserve already holds (Sol Ring's
second {C}, a bounce land's second colour), or else the least flexible free source
that isn't a filter. A filter never pays the generic part, where two lands pay as much
as a Signet and its land. Mirrormade now keeps a blue land, the Signet and a land to
feed it, and Aminatou is paid from the rest. A filter land's coloured input
(`PlanFilterLands`) is still left out.

#9941's other board, Runic Armasaur → Vorel of the Hull Clade, needs Sol Ring tapped for
the first cast with its second {C} floated for the next. A keep locks a source whole, so
it can't do that. That's a choice for the engine's auto-tapper, filed as #10161.

`heuristic-without:KeepCountsFilters` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9941-a-reserve-counts-a-signet-beside-its-feeder.md).
