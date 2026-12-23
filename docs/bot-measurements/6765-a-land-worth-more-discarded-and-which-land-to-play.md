# A land worth more discarded, and which land to play (#6765)

`Config.DiscardLandBeforeDrop` (`discard_land_first.go`; off =
`heuristic-landbeforediscard`) makes Lord Windgrace's +2 before the land
drop when the land is spare or can be played from the graveyard. Six
which-land switches (`land_choice.go` and `LandTwoTurnsMore`; all off =
`heuristic-oldlandchoice`) are described in [bot.md](../bot.md). Felidar
Retreat, Retreat to Emeria and Ob Nixilis, the Fallen now declare a
landfall payoff, so `LandfallPayoffFirst` casts them before the land.
`discard_land_first_test.go` and `suite/issue6765_declared_test.go` hold
each switch on and off, and the hands whose land drop must not wait.

Measured on develop `3fbdfe47d` plus the change: lockstep, rotation,
`BlockGrace` off, turn budget 60, both seatings of 16 deals a table.

| measurement | seeds | games | result |
|---|---|---:|---|
| against `heuristic-landbeforediscard`: jund-landfall, simic-ramp, selesnya-tokens, otc-desert-bloom | 6765000–6765015 | 32 | 16 / 16; the same chair won all 16 deals |
| against `heuristic-oldlandchoice`: azorius-counters, lcc-ahoy-mateys, gruul-counters, lcc-blood-rites | 6765100–6765115 | 32 | 16 / 16; the same chair won 15 of 16 deals |
| strength suite | | 2502 positions | 14 known misses pass (ten of #6765's 16), no new miss |

The games are too few to show a gain, only no harm. The discard rule fired
five times, and the land drop was still made that turn each time. On the
second table no seat of either policy with a land on offer ended its turn
without playing one. On the first, all such turns were simic-ramp's, at
about the same count with the switch on (10) and off (11). Eight of that
table's 32 games hit the decision log's size cap, so their late turns are
not in those counts.

**Frozen views refreshed.** 245 positions gain, additively as in the
help-opp re-capture, what a live view sends today: the `landfall_payoff`
on Felidar Retreat's and Ob Nixilis's rows (with the row itself on a
graveyard card that had none; no position shows Retreat to Emeria), and
`land_entry_basics_at_least: 2` on the five battle lands. Only the zones
and library searches that send a purpose are touched, never `final_board`
or another prompt's options. No label, board or gate changes. Four more
known misses pass (`judged-5ba7b0b8-1129-s1`, `judged-1f80ae5e-2048-s0`,
`judged-d5b862da-874-s0`, and #3615's `judged-e4d27b79-1549-s3`), and no
position newly misses: the suite is 2067 of 2502. Ob Nixilis's window
passes on the declaration even with `LandfallPayoffFirst` off.
