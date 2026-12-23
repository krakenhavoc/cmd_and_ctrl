# Judged positions, judged23 (#3615, S75)

judged22's method on develop `38a03a4e0` (roll-up 29) plus the queued
`feat/bot-r11-judged22-1` (with judged20's and judged21's branches under
it). 240 all-heuristic four-seat games on 20 new lineups shaped like
judged22's (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), drawn with
Python's `random.Random(230000)` and checked against every lineup listed
on #3615. Table *t* (1–20) played 12 games at seeds 230000 + 100·*t* +
*g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60,
escalated decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face). 0 stalls, 0
draws, median game 12 rounds.

The sample is judged22's, with one difference: the ×3 weight meant for
rounds 4–10 was applied to the view's `turn.number` read as a turn count,
so it went to windows in rounds 13 and later instead (the sampler's bug,
found after judging). Every other rule held: windows with two or more
distinct non-mana moves and no two moves sharing a label, ×4 for a seat
that lost and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land
drop (each table sampled with `random.Random(230022 + t)`). That is 330
windows, 286 from seats that lost. Twenty blind passes judged the sheets,
one table each. The 49 clear windows the bot got wrong were re-derived by
a second review with the bot's move shown: 35 kept, 11 arguable, 3 where
the judge was wrong. Two more kept windows are not misses either: the
decision log shows the bot used the free activation the judge wanted
(Steel Overseer, Teferi, Master of Time's +1) later the same turn, in the
end step. That leaves 33 misses. `suite run` reproduced the in-game pick
on 329 of the 330 windows; the one it does not
(`judged-a4ad57e1-2425-s1`) is not a miss.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged22 misses | judged21 misses | judged20 misses | judged19 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (17, 4) | 39 (98%, 87–100) | 1 (2%) | 34 (85%) | 8% | 15% | 12% | 10% |
| activate | 60 (13, 14) | 58 (97%, 89–99) | 2 (3%) | 55 (92%) | 22% | 8% | 12% | 13% |
| target | 100 (30, 8) | 80 (80%, 71–87) | 20 (20%) | 71 (71%) | 8% | 8% | 7% | 12% |
| block | 40 (17, 1) | 36 (90%, 77–96) | 4 (10%) | 40 (100%) | 0% | 5% | 5% | 2% |
| attack | 40 (18, 0) | 36 (90%, 77–96) | 4 (10%) | 33 (82%) | 5% | 10% | 2% | 0% |
| pass / hold | 20 (2, 8) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | 5% | 5% | 0% | 5% |
| choice | 20 (6, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 0% | 5% | 0% |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 7 (70%) | 0% | 10% | 10% | 10% |
| **all** | **330 (104, 41)** | **297 (90%, 86–93)** | **33 (10.0%, 7–14)** | **276 (84%)** | 8.2% (6–12) | 8.2% (6–12) | 7.3% (5–11) | 8.2% (6–12) |

The arguable count holds the 88 windows the blind passes called arguable
and the 16 clear ones the review set aside. The overall rate, 10.0%
(7–14), is inside the last four rounds' intervals, though at the top of
them; the late-round weighting above may account for part of it. Target
picks are the outlier this round: 20 of 100 (20%, 13–29), against 7–12%
in judged19–22. Six of the twenty are graveyard returns priced by
`cardValue` alone (#6699: Meren of Clan Nel Toth and Metamorphosis
Fanatic over a lethal Gray Merchant of Asphodel, Amphin Mutineer left in
the graveyard with Danitha at 28 power, Rot Farm), three are land-or-card
choices (#6764), two land searches (#7184) and two discards (#7177).
Activations fell back to 2 of 60. Blocks rose to 4 of 40, and the pin
got all four right: three of them are #7235 (new): two free blocks
today's heuristic skips and one block by the creature that gains
nothing. 27 of the 33 misses are shared with the pin. One new
issue: #7235. The other misses are windows on #6699, #6764, #6765,
#7147, #7177, #7184 and #7216, and thirteen single windows on #3615.

**In the suite.** 68 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 33 misses, with
the bot's move as a reject (32 have a `known-misses.txt` line; the
Gearhulk window passes with the fix below), the 27 windows only the pin
misses, and one agreement per kind. judged19's
`judged-83f8642e-725-s0` (Evercoat Ursine's hideaway) passes on this base
since judged20's hideaway pricing, so its line leaves
`known-misses.txt`. On develop `01fb93709` (roll-up 30) three earlier
Commander's Sphere known misses (#7149, judged20–22) pass too and leave
it. The whole suite is 1582 positions: today's heuristic passes 1323 and
the pin 552.

## Destroy another target (#6699)

`Config.DestroyAnotherOnly` (`destroy_targets.go`) reads a trigger's or
row's `destroy another target …` as a destroy and nothing else, so
`PriceDestroyIndestructible` (#6699) drops an opposing indestructible
pick from it as it does from `destroy target …`. Off, as the arena's
`heuristic-destroyanotherflat`, Noxious Gearhulk's enters trigger went to
Heliod, Sun-Crowned (`judged-f94b2687-1558-s3`), which it cannot destroy:
no creature left and no life gained, with Archangel of Thune on the same
board. With it that window passes, and no other position changes.
`destroy_another_test.go` pins the window and the label reading with the
switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-destroyanotherflat`, decks golgari-reanimator (Noxious Gearhulk) and mono-white-weenie (Heliod, Sun-Crowned) at alternate chairs, both seatings, rotated | 238000–238015, 238100–238115, 238200–238215, 238300–238315 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0; pairs 0 / 0 / 64 split |
| `boteval strength --tables precon` against the pin, with the change | 238600–238603 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 6 / 4 / 14 split |
| the same deals without it (`--current heuristic-destroyanotherflat`) | 238600–238603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: Gearhulk is in one arena deck,
its trigger resolves once or twice a game, and only an indestructible
creature on the other side changes its pick. Every head-to-head deal was
won by the same deck in both seatings. The change is kept because it
removes a clearly wrong decision with no regression in the suite or the
games.
