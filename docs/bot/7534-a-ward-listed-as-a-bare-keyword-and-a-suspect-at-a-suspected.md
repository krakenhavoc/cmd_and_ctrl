# A ward listed as a bare keyword, and a suspect at a suspected creature (#7534, S75)

#6896's `PriceUnpaidWard` drops a trigger's pick at a ward the bot can't pay,
and #7275's `ward_cast.go` does the same for a cast. In a game view, though, a
warded permanent's `Abilities` carries the bare keyword `ward` and its cost is
on the "Ward {N}" row. `wardCost` stopped at the keyword with an empty cost,
which reads as payable. In judged48 (seed 7585302) Nelly Borca's suspect went
at Octavia, Living Thesis (ward {8}) with every land tapped, and the ward
countered it. With `Config.WardCostReadsRow` (`ward_targets.go`), a bare
keyword does not end the search and the cost comes from the row.

The same window's next pick was an Ape that was already suspected. A suspected
permanent can't become suspected again (CR 701.60d), and Nelly's "goad all
suspected creatures" goads it whatever she picks. With
`Config.SuspectSkipsSuspected`, a suspect pick at an opposing creature that is
already suspected is worth nothing. `BaselineConfig()` turns both off;
`heuristic-wardkeywordonly` and `heuristic-resuspects` seat today's heuristic
without each.
