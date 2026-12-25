# Haste anthems declare their grant (#8294)

bot131, develop `f7b774095` (after roll-up 94 and #8296) plus the branch,
2026-12-25 UTC, with the `work/s82-cards` dump and its 35 `reversible_card`
printings flattened.

The change is catalog data, which every seat reads, so there is no `Config`
switch and no `heuristic-without:` contestant to play against. No curated,
wide or precon arena deck plays Fervor, Fires of Yavimaya, Hammer of Purphoros,
Temur Ascendancy, Urabrask the Hidden, Maelstrom Wanderer or Madrush Cyclops,
so no arena game can change.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: 15 / 24, 62.5%
(42.7–78.8), Elo +89, identical to develop game for game. The suite is 2665 /
2870, as develop, with 0 new misses. `kill_lines_6724_test.go`'s "haste" and
"nothing declared" cases are the price the declarations reach, and
`team_haste_grant_declared_test.go` pins the seven declarations.
