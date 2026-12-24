# A poke does not spend held removal (#6700, S75)

`Config.HoldRemovalThroughPokes` (`poke_attack.go`, described in
[bot.md](../bot.md#held-removal-and-a-poke-6700-s75)): an attack at the bot
lets held instant creature removal go only when the life the hit takes is
priced above `PassThreshold`, or the hit does more than its damage.

Two judged positions pass with it and miss without it
(`TestRemovalIsNotSpentOnAPoke`): `judged-199558c5-208-s2` (Infernal Grasp at a
1/1 Goldvein Hydra, 40 life, turn 2) and `judged-c8e108c7-284-s1` (#6719,
Cyclonic Rift at a 2/1 Skymarcher Aspirant, 39 life).

Commit `48c633c439` plus this change, 2026-12-24 UTC, a current Scryfall
dump with its `reversible_card` printings flattened, against
`heuristic-without:HoldRemovalThroughPokes`, both seatings, rotated, lockstep,
turn budget 60, Wilson 95% intervals.

| run | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| curated tables | 670000–670011 | 72 | 35 / 37, 48.6% (37.4–59.9), Elo −10 | 0 current, 1 baseline, 35 split |
| curated tables | 671000–671011 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 | 0 / 0, 36 split |
| both curated batches | | 144 | 71 / 73, 49.3% (41.3–57.4) | 0 / 1, 71 split |
| wide tables | 672000–672011 | 48 | 21 / 20 of 41 decided, 51.2% (36.5–65.7), Elo +8 | 1 / 1, 18 split, 4 with a draw |
| strength suite | | 2635 positions | 2170, against 2168 with the switch off; no other answer changes | |

The games cannot tell the change from noise. The window is rare: a traced
build held a cast worth making (priced above `PassThreshold`, no better pick)
at 2 creatures in the 72 games of the second curated batch and at 6 in the 48
wide games. All three curated tables and both wide ones hold decks with cheap
instant removal (Swords to Plowshares, Path to Exile, Infernal Grasp, Doom
Blade, Assassin's Trophy). The one curated deal lost both ways was not shown
to turn on the switch.

Seven wide games had no winner, all on the table with group-hug and
dimir-ninjas. The five stalls replayed with the reason printed are all the
same prompt: Liliana, Dreadhorde General's −9 offers a seat with a large board
no legal set to keep (#7521, whose fix this base does not have). Four of the
five stall on the same turns with the switch off for every seat, and the two
draws of seed 672000 are draws there too. The fifth (672004, one seating) has a winner there:
the switch changed the game and it then reached that prompt.

The switch is kept for the clearly wrong spend it removes, with no regression
in the suite. The removal is only held: in the end step before the bot's turn
it can still go at the same small creature.
