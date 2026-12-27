# A kill counts what its victim's death gives (#8831, #8834, S75)

Two changes to one price, `victimDiesValue` (`victim_dies.go`), which takes
off a kill what the victim's own death gives its controller.

- **#8831:** `Config.PriceVictimCards` (`victim_cards.go`), on in
  `DefaultConfig` and off in `BaselineConfig`. A `self_dies` row's draws cost
  a card each, and its discover a card plus `DiscoverPerMana` for each point
  of N. Dinosaur Egg declares the first counted N, its toughness. Off:
  `heuristic-without:PriceVictimCards`.
- **#8834:** the dies rows that make tokens now declare them. This is catalog
  data with no switch, so only a run against develop shows it.

| run | games | wins | share (95% CI) | suite |
|---|---:|---:|---|---|
| `boteval strength --tables precon --seeds 8` vs the pin `7f9090ce8b6f`, develop `439a0ed510` | 96 | 74 | 77.1% (67.7–84.4%), Elo +211 | 2764 / 2958 |
| the same, with both changes | 96 | 75 | 78.1% (68.9–85.2%), Elo +221 | 2764 / 2958 |

Two of the 96 games went differently, both on the `lcc` table: one changed
winner and one ended a turn later. One game is noise, so this shows no loss
of strength and does not show a gain. The suite's positions store the view a
bot saw, purposes included, so they can't see the new declarations.

**The reported table.** Six games of heuristic self-play on
`m3c-tricky-terrain, dsc-endless-punishment, lcc-veloci-ramp-tor,
blc-peace-offering` (seeds 12320800–12320805, `--lockstep --block-grace 0
--turn-budget 40 --starting-life 40 --oracle-text`), with the switch on and
off. Five have the same length, winner and final life totals. Seed 12320802, the issue's, changes on
turn 11: with the switch off, Ugin, the Ineffable's −3 destroys a 4/7
Dinosaur Egg for a discover 7, and with it on, Pantlaza, Sun-Favored, the
same seat's commander. The issue's own Terminate, on turn 5 of develop
`ab4f50e11`, no longer comes up on today's develop, so a test holds that
board instead.

Tests: `victim_cards_test.go` (the Terminate, a printed discover, a bigger
Egg, a printed draw), `dies_discover_declared_test.go`, and
`dies_tokens_census_test.go`, which finds an undeclared dies row and kills
each declared creature to count the tokens it leaves.
