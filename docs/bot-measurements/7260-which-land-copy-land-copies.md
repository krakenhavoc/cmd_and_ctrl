# Which land Copy Land copies (#7260, S75)

`Config.PriceCopiedLand` ([bot.md](../bot.md#which-land-copy-land-copies-7260-s75))
prices a copied land as the bot's own. Head to head against
`heuristic-copylandflat`, `boteval strength --no-suite --seeds 6 --seed
726000` on two tables with both decks that hold Copy Land
(m3c-tricky-terrain, m3c-creative-energy, m3c-eldrazi-incursion,
m3c-graveyard-overdrive; and m3c-tricky-terrain, m3c-creative-energy,
lcc-blood-rites, otc-most-wanted), lockstep, rotation, turn budget 60, no
stalls: 12 of 24, 50.0% (31.4–68.6), all 12 deals split. The land audit found
one such window in 36 games, so games were not expected to tell it apart. The
switch is kept for the decision it corrects: `copy_land_test.go` rebuilds the
audit's board and hand (seed 250201, turn 7), and
`TestHeuristicCopyLandReadsTheRealLands` plays the real card; both fail with
the switch off. The suite has no new miss.
