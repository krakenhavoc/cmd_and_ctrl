# Judged positions, judged19: the round after #7131 (#3615, S75)

judged18's method on develop `42a4048f4` (#7131 merged), with fresh games.
240 all-heuristic four-seat games on 20 new lineups, drawn the way
judged18 drew them (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), with
Python's `random.Random(149000)` and checked against every earlier judged
lineup on #3615. Table *t* (1–20) played 12 games at seeds 149000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened). 0 stalls, 0 draws,
median game 13 rounds.

The sample is judged18's: windows with two or more distinct non-mana
moves and no two moves sharing a label, weighted ×4 for a seat that lost,
×3 for rounds 4–10 and ×1.5 for three or more non-mana moves, at most one
window per game and kind, and per table 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and 1 land on odd tables: 330
windows, 295 of them from seats that lost. A cast or activate window
needs an empty stack *and* no stack item: six windows first drawn with
the bot's own trigger or activation on the stack were redrawn. One blind
judge per table saw judged18's sheet. Second reviewers re-derived the 37
clear windows the bot got wrong, with its move shown: 29 kept, 3
arguable, 5 where the judge misread the board (three were double blocks
the judge took for single ones). Two more were marked arguable where the
call was close. `suite run` reproduced the in-game pick on all 330.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged18 | judged17 |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (19, 0) | 36 (90%, 77–96) | 4 (10%) | 31 (78%) | 12% | 8% |
| activate | 60 (25, 3) | 52 (87%, 76–93) | 8 (13%) | 50 (83%) | 3% | 8% |
| target | 100 (35, 14) | 88 (88%, 80–93) | 12 (12%) | 80 (80%) | 15% | 25% |
| block | 40 (13, 7) | 39 (98%, 87–100) | 1 (2%) | 38 (95%) | 5% | 5% |
| attack | 40 (30, 0) | 40 (100%, 91–100) | 0 (0%) | 29 (72%) | 5% | 2% |
| pass / hold | 20 (6, 0) | 19 (95%, 76–99) | 1 (5%) | 16 (80%) | 10% | 3% |
| choice | 20 (8, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 20% | 5% |
| land | 10 (4, 1) | 9 (90%, 60–98) | 1 (10%) | 9 (90%) | 10% | 0% |
| **all** | **330 (140, 31)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **271 (82%)** | 10% | 9% |

New issues: #7146 (Skullclamp's draws), #7147 (a pick from a revealed set
takes the weaker card), #7148 (player picks blind to who gains), #7149
(Commander's Sphere sacrificed while its mana is needed), #7150 (free
value passed over on the bot's own turn). The other misses are windows on
#7099, #6699, #6765 and #7061, and two on #3615.

**In the suite.** 68 more `judged` positions: the 27 disagreements with
the bot's move as a reject (25 in `known-misses.txt`), the 33 windows only
the pin misses, and one agreement per kind. Seven judged18 lines are
dropped from `known-misses.txt`: develop now passes them.

## Skullclamp's draws (#7146)

`Config.PriceClampDraws` (`clamp_draws.go`, `heuristic-noclampdraws`
without it). Skullclamp's rows declare no purpose, so its equip had the
flat activation price, or `idleEquipMove` when it moved off a creature.
Now an equip that puts its new host's toughness at 0 (the Equipment's
static "Attached creature gets +a/−b" row against the host's toughness
less its marked damage), on an Equipment with a "Draw N cards" trigger,
is priced as `drawsValue` of those cards less `sacrificeLoss` of the
creature. A commander is never clamped. `judged-d4e01848-832-s1` and
`judged-792813ba-1903-s0` now pass, and no other position changes.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-noclampdraws`: precon OTC, precon DSC and wide table 2 (every deck but one holds Skullclamp), both seatings of each deal, seeds 151500–151531 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0; pairs 3 / 3 / 90 split |
| `boteval strength --tables precon` against the pin, with the change | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16 |
| the same deals on develop `42a4048f4` | 48 | the same: every game the same winner on the same turn |
| strength suite | 1,301 positions | 1,123 (judged 758 / 936), the pin 498; with the switch off 1,121 |

The games cannot tell it from noise: a clamped creature is a small edge,
and the draws re-randomise the rest of the game. The fix is kept because
it removes a clearly wrong decision with no regression in games or the
suite. What #7146 still has: the first equip of an unattached clamp
still prices a big host flat over an elf (`judged-d4e01848-821-s1`), a
clamp on a creature a later sacrifice kills (`judged-fe3289e2-1638-s2`),
and a chump block's death draw (`judged-d4e01848-1784-s1`).
