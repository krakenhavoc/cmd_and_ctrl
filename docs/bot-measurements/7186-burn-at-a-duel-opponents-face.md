# Burn at a duel opponent's face (#7186, S75)

`Config.DuelFaceBurnReach` (`duel_burn.go`, `heuristic-earlyfaceburn`
without it). Tests that fail with it off:
`TestDuelCastsItsOneDropOverFaceBurn` (gr-gr seed 200119's turn-one
Burst Lightning over Fanatical Firebrand) and
`TestDuelDoesNotBurnTheFaceOverAManaCreature` (gr-og 200105's Llanowar
Elves); `TestDuelBurnsTheFaceInReach` and `TestFaceBurnReachIsForDuelsOnly`
hold what it leaves alone.

The arena has no Standard table, so the games are Standard 1v1 through
`botarena.Play` with `Lists` and `StartingLife: 20` (the draft decks'
path): the curated Standard decks `standard-goblin-rush` (gr, which holds
Burst Lightning) and `standard-overgrowth` (og), from the `work/s82-cards`
dump, lockstep, `BlockGrace` off, turn budget 40, each seed played in both
seatings, develop `a27a19a08` plus the change, 2026-12-22 UTC, no stalls:

| run | seeds | games | today's seat wins | deal pairs won both ways (today's / old) |
|---|---|---:|---|---|
| Goblin Rush mirror | 201000–201039 | 80 | 45 / 80, 56.2% (45.3–66.6) | 6 / 1, 33 split |
| today's Goblin Rush against the old Overgrowth | 201000–201039 | 80 | 20 / 80, 25.0% (16.8–35.5) | |
| today's Overgrowth against the old Goblin Rush | 201000–201039 | 80 | 61 / 80, 76.2% (65.9–84.2) | |
| the three together | | 240 | 126 / 240, 52.5% (46.2–58.7), Elo +17 | |
| Overgrowth mirror (no burn: the control) | 201000–201039 | 80 | 40 / 80, every deal split | 0 / 0 |
| `boteval strength --seeds 8` against the pin, curated tables | 1000–1007 | 48 | 30 / 48, 62.5% (48.4–74.8), Elo +89 | 8 / 2, 14 split |
| the same, develop `a27a19a08` | 1000–1007 | 48 | 30 / 48: all 48 games the same winner on the same turn | 8 / 2, 14 split |
| strength suite | | 1,233 positions | 1085 on both, the pin 489, no new miss | |

Goblin Rush won 20 of 80 against Overgrowth with the change and 19 of 80
without it: the matchup is Overgrowth's either way. In the mirror the
change's seat won both seatings of 6 deals to the old pricing's 1. The
games are within noise; the change is kept for the 48 wrong casts it
removes, with no regression against the pin or in the suite. Four-seat
games reach it only once one opponent is left, and none of the 48 did.
`opening_roll_pin_test.go`'s two-seat seed 31 is re-pinned by hand: its
battle-deck Lightning Bolt at a seat on 40 life is no longer cast (move
38), the first 37 moves identical.
