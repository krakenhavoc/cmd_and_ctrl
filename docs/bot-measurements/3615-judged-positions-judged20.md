# Judged positions, judged20 (#3615, S75)

judged19's method on develop `a27a19a08` (roll-ups 24 and 25). 240
all-heuristic four-seat games on 20 new lineups, shaped like judged18's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(150000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 156000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged19's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target (a `pick_target`,
`choose_cards` or `search_library` prompt), 3 activate, 2 cast, 2 block,
2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop. That is
330 windows, 293 from seats that lost. A window whose record has no `seq`
(one that committed nothing) is skipped. Eight blind passes judged the
sheets. The 33 clear windows the bot got wrong were re-derived by a second
review with the bot's move shown: 24 kept, 8 arguable, 1 where the judge
was wrong. That leaves 24 misses. `suite run` reproduced the in-game pick
on every window it accepts but one, `judged-6946637d-905-s3` (Lightning
Greaves' free equip, passed in the game and taken by the frozen view),
which therefore has no `known-misses.txt` line.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged19 misses | judged18 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (21, 1) | 35 (88%, 74–95) | 5 (12%) | 30 (75%) | 10% | 12% |
| activate | 60 (27, 2) | 53 (88%, 78–94) | 7 (12%) | 54 (90%) | 13% | 3% |
| target | 100 (44, 16) | 93 (93%, 86–97) | 7 (7%) | 88 (88%) | 12% | 15% |
| block | 40 (16, 3) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 2% | 5% |
| attack | 40 (30, 0) | 39 (98%, 87–100) | 1 (2%) | 30 (75%) | 0% | 5% |
| pass / hold | 20 (5, 6) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) | 5% | 10% |
| choice | 20 (6, 5) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 20% |
| land | 10 (2, 2) | 9 (90%, 60–98) | 1 (10%) | 10 (100%) | 10% | 10% |
| **all** | **330 (151, 35)** | **306 (93%, 89–95)** | **24 (7.3%, 5–11)** | **277 (84%)** | 8.2% (6–12) | 10% (7–14) |

On judged17's mix of kinds the rate is 7.0%. Target picks fell again, to
7% (3–14), and three of their seven misses are one cause, Evercoat
Ursine's hideaway (below). 16 of the 24 misses are shared with the pin.
Two new issues: #7183 (activations that only cost: Hourglass of the Lost
at X = 0, a Glass-Cast Heart token into the bot's own Marauding Raptor)
and #7184 (land searches that ignore the entry cost and the colour
needed). The other misses are windows on #7147, #7148, #7149, #7150,
#6765, #6719, #6770, #7141 and #6763, and five single windows on #3615.

**In the suite.** 69 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 24 misses, with
the bot's move as a reject (20 have a `known-misses.txt` line; the three
hideaway windows pass with the fix below, and the Greaves window does not
reproduce), the 37 windows only the pin misses, and one agreement per
kind. The whole suite is 1302 positions: today's heuristic passes 1134
and the pin 505.

## A hideaway hides its best free play (#7147)

`Config.PriceHideawayPicks` (`hideaway_pick.go`) prices a hideaway's
face-down exile as the free play the hidden card becomes: a nonland card
at what it resolves into plus `SpellPerMana` per mana saved, a land at
the take floor. Off, as the arena's `heuristic-hideawaysearch`, the pick
keeps the library tutor price (`searchValue`), which hid a Mountain over
Kalonian Hydra (`judged-61e186dc-1686-s0`), Woe Strider over Rolling
Hamsphere (`judged-e19d2389-1857-s3`) and Jacked Rabbit over Kalonian
Hydra (`judged-3e45ec18-681-s0`). All three pass, and no other suite
position changes. The prompt declares no destination, so the rule keys on
`effects.Hideaway`'s question, and `TestHeuristicHidesTheSpellNotTheLand`
(aiseat) drives a real hideaway to pin it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-hideawaysearch`, the BLC and DSC precon tables (every arena deck with a hideaway card) | 158500–158523 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 1 / 0 / 47 split |
| `boteval strength --tables precon` against the pin, with the change | 158600–158603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals on develop | 158600–158603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a hideaway resolves a few times
a game at most, and the hidden card is played only when its condition is
met. The change is kept because it removes a clearly wrong decision with
no regression in the suite or the games.
