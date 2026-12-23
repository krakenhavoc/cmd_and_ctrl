# A land search reads the commander out and the lands in hand (#7184, S75)

`Config.SearchColorsAhead` ([bot.md](../bot.md#a-land-search-reads-the-commander-out-and-the-lands-in-hand-7184-s75))
fixes two judged22 searches of #7184 in a Lord Windgrace deck:
`judged-4f508dcf-739-s2` (Rampant Growth took a Swamp) and
`judged-54c718ea-736-s0` (Earthbender Ascension took a Forest). Both take
the Mountain now and leave `known-misses.txt`. `search_colors_test.go`
pins them, plus a hand-only case that is unchanged. Runs: the queued
`judged22-1` branch with `acts3-1` merged in, plus the change. `boteval
strength`, lockstep, rotation, turn budget 60, the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchcolorsnow`, curated and wide | 186000–186015 | 160 | 81 / 79, 50.6% (43.0–58.3), Elo +4; deal pairs 4 / 3 / 73 split |
| `heuristic` vs `heuristic-pinned`, curated | 186100–186103, 186200–186207 | 72 | 43 / 29, 59.7% (48.2–70.3), Elo +68 |
| `heuristic-searchcolorsnow` vs `heuristic-pinned`, same deals | 186100–186103, 186200–186207 | 72 | 43 / 29, 59.7% (48.2–70.3), Elo +68 |

70 of the 72 pin games have the same winner both ways. Strength suite
on that base: 1225 of 1436 against 1223, the pin 526 on both. Rebased on
develop `6d270a474` (roll-up 31), where judged22's positions are not yet
in: 1249 of 1449 against develop's 1248 (`judged-54c718ea-736-s0`
passes). No other position changes its answer. The games don't tell the change apart
from noise; it is kept for the two decisions it fixes.
