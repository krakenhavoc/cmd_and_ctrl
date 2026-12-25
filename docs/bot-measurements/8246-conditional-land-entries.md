# Conditional land entries the bot already has fields for (#8246, bot124)

bot124 (#3615, round 11 A) audited utility lands and land drops. It used the same
16 games and local audit decks as
[#8239](8239-a-fetch-land-is-worth-the-land-it-finds.md): develop `4b7e45a1b`, seeds
12400000–003, 12400100–103, 12400200–203 and 12400300–303. A catalog census
found 110 land rows with an entry replacement and no entry metadata. This change
stamps the groups that fit a field the heuristic already reads (the five AFR
creature lands, Thran Portal, Shifting Woodland, Monumental Henge), and gives the
ten bond lands a field of their own. See
[`../bot/8246-conditional-land-entries-the-bot-already-has-fields-for.md`](../bot/8246-conditional-land-entries-the-bot-already-has-fields-for.md).

| measurement | result |
|---|---|
| projection test (`protocol/land_entry_conditional_view_test.go`), through each real catalog row | Den of the Bugbear, Hall of Storm Giants, Hive of the Eye Tyrant, Lair of the Hydra and Cave of the Frost Dragon cross as `land_entry_other_lands_at_most: 1`, Thran Portal as 2, Shifting Woodland and Monumental Henge as their land type, Morphic Pool and Bountiful Promenade as `land_entry_opponents_at_least: 2`. Each crossed with no entry before |
| unit test (`bond_land_entry_test.go`) | with nothing to cast, the tapped land goes now and Morphic Pool waits (the back-out spends the Pool). With a two-drop waiting, the Pool is played. Heads-up, the Pool enters tapped and the Island is played |
| head to head on `Config.BondLandEntry`, two on and two off, both seatings, T1 (`audit-jund-lands, audit-selesnya-lands, audit-dimir-lands, audit-mardu-lands`), seeds 12420000–002, 12420100–103, 12420200–203 and 12420300–303, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, on develop `4b7e45a1b` | on 15 / 30, 50.0% (Wilson 33.2–66.8). In all 15 deals the same chair won both seatings, 13 deals played out the same game, and 0 stalled. Seed 12420003 isn't counted: its first seating ran 40 minutes, and the second was killed for memory |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `2850c6081` vs the branch | both 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls. 23 of 24 games are the same; table 0's swapped seed 1003 has the same winner two rounds later |
| strength suite | 2645 / 2856 on both, with 0 new misses |

The head to head measures only the bond-land switch. The AFR, Thran Portal and
one-type stamps are catalog data that both sides read through the existing
fastland and checkland fields, so it can't measure those. They're kept because
the bot read lands of known entry as unknown, and nothing regressed.
