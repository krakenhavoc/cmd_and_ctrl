# A castable rock makes the land surplus (#6768, S75)

`judged-2bbd079a-1393-s0` (judged17, izzet-spellslinger, round 8):
Frantic Search's discard of two from Talisman of Creativity,
Thermo-Alchemist and a Mountain, with six lands out and the land drop
used. The Mountain kept `DiscardLandFloor` (2.50), because six sources
and no other land in hand stay below `RampWantCap`, and both spells went.
The Talisman, castable with the lands Frantic Search untaps, is the
seventh source. `Config.RockCoversLand` (`surplus_land.go`,
`castableRock`) counts a mana rock in hand whose mana value the bot's
sources pay as one more source in `landsCoverCap`, so the Mountain is a
surplus land and goes first. The position passes and leaves
`known-misses.txt`. `rock_covers_land_test.go` pins it, and checks that
the land keeps its floor below the cap. Off in `heuristic-rocksnoland`.

Measured on `feat/bot-r11-judged17-1` (`432ae3711`, on develop
`7e6c6e377`) plus this change, then rebased onto develop `ae5257a38`
(roll-up 18, which carries judged17-1), 2026-12-21 UTC, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals, no stalls.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-rocksnoland`, curated A–C | 112100–112123 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 | 1 current, 0 baseline, 71 split |
| `boteval strength` against the pin, curated A–C | 112200–112207 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 8 current, 2 pinned, 14 split |
| the same deals, `heuristic-rocksnoland` against the pin | 112200–112207 | 48 | 30 / 18, the same; every game the same winner, one on another turn | 8 / 2, 14 split |
| strength suite | | 1128 positions | 988, the base branch 987, no new miss; the pin 474. After the rebase onto `ae5257a38`: 992 of 1132, develop 991 | |

Noise in games; the change is kept for the judged discard it fixes.
