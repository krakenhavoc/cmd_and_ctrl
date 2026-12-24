# A searched shockland and a basic for next turn (#7184, S75)

`Config.SearchLandFit` ([bot.md](../bot.md#a-searched-shockland-pays-for-its-life-and-a-basic-counts-next-turn-7184-s75))
fixes the two judged20 land searches of #7184: `judged-6946637d-1115-s3`
(Watery Grave over Underground Sea) and `judged-ab85b87b-617-s0` (an
Island over the Forest Kynaios and Tiro needs). Both leave
`known-misses.txt`; `search_land_fit_test.go` pins them and a shockland
still taken over a basic of one of its colours. Runs: the `judged20-1`
branch (`959cc2a6b`) plus the change, `boteval strength`, lockstep,
rotation, turn budget 60, curated tables, the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchlandflat` | 171000–171015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; deal pairs 3 / 2 / 43 split |
| `heuristic` vs `heuristic-pinned`, the change | 171100–171107 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; pairs 10 / 1 / 13 |
| `heuristic-searchlandflat` vs `heuristic-pinned`, same deals | 171100–171107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154; pairs 11 / 1 / 12 |

38 of the 48 pin games end the same way both runs. Strength suite: 1136
of 1302 against 1134 without the change, the pin 505 on both, and no
other position changes its answer. The change is kept for the two
decisions it fixes; the games do not tell it apart from noise.
