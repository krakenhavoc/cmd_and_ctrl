# Delve paid with cards nothing uses (#7318, S75)

`Config.DelveSavesMana` (see bot.md, after **Delve**) came from
`judged-078ef0df-2808-s0` (seed 680103, turn 16, esper-control): Treasure
Cruise paid with {7}{U}, thirteen cards the bot could not use in its
graveyard, and Negate, two mana rocks and Loran in hand. It now delves seven.
`TestTreasureCruiseDelvesPosition` pins the window and
`delve_saves_test.go` the cases on either side of it. Runs: two tables,
esper-control and izzet-spellslinger (both hold Treasure Cruise and Dig
Through Time) with blc-animated-army and mono-blue-artifacts, and with
m3c-creative-energy and dsc-jump-scare; lockstep, rotation, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-delveflat` | 792000–792005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; all 12 pairs split |
| `heuristic` vs `heuristic-pinned` | 792100–792105 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120; deal pairs 5 / 1 / 6 split |
| `heuristic-delveflat` vs `heuristic-pinned`, same deals | 792100–792105 | 24 | 16 / 8, the same 24 winners (23 on the same turn) |

Strength suite with it: 1436 of 1645, pin 573, no new miss. The games
cannot tell the switch from noise. It is kept for the decision it fixes.
