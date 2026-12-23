# Judged positions, judged21 (#3615, S75)

judged20's method on develop `a27a19a08` (roll-ups 24 and 25). 240
all-heuristic four-seat games on 20 new lineups shaped like judged20's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(175000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 175000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged20's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop.
That is 330 windows, 294 from seats that lost. Ten blind passes judged the
sheets, two tables each. The 43 clear windows the bot got wrong were
re-derived by a second review with the bot's move shown: 27 kept, 10
arguable, 6 where the judge was wrong (three of them read two moves the
mana pays for both as either/or). That leaves 27 misses. `suite run`
reproduced the in-game pick on 328 of the 330 windows; the two it does not
(an Esper Sentinel payment and a Lightning Greaves equip) are not misses.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged20 misses | judged19 misses | judged18 misses |
|---|---:|---|---:|---|---:|---:|---:|
| cast | 40 (13, 0) | 34 (85%, 71–93) | 6 (15%) | 27 (68%) | 12% | 10% | 12% |
| activate | 60 (18, 3) | 55 (92%, 82–96) | 5 (8%) | 51 (85%) | 12% | 13% | 3% |
| target | 100 (22, 10) | 92 (92%, 85–96) | 8 (8%) | 85 (85%) | 7% | 12% | 15% |
| block | 40 (7, 4) | 38 (95%, 83–99) | 2 (5%) | 34 (85%) | 5% | 2% | 5% |
| attack | 40 (11, 3) | 36 (90%, 77–96) | 4 (10%) | 32 (80%) | 2% | 0% | 5% |
| pass / hold | 20 (5, 0) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 5% | 10% |
| choice | 20 (6, 4) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 5% | 0% | 20% |
| land | 10 (0, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | 10% | 10% | 10% |
| **all** | **330 (82, 24)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **272 (82%)** | 7.3% (5–11) | 8.2% (6–12) | 10% (7–14) |

On judged17's mix of kinds the rate is 8.3%. Five rounds in a row now sit
between 7% and 10%. Attacks rose to 4 of 40 (two of them mana creatures
sent for a point of damage, #7191, and one a missed commander-damage kill)
and casts to 6 of 40; targets held at 8%. The blind passes called fewer
windows arguable (82, against 151 in judged20), so more windows reached
the second review. 24 of the 27 misses are shared with the pin. Two new
issues: #7190 (Winter, Cynical Opportunist's delirium picks, fixed below)
and #7191 (mana creatures attacking for 1). The other misses are windows
on #6724, #7149, #7150, #7140, #6719, #7099, #6767, #7184 and #7148, and
six single windows on #3615.

**In the suite.** 69 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 27 misses, with
the bot's move as a reject (25 have a `known-misses.txt` line; the two
Winter windows pass with the fix below), the 34 windows only the pin
misses, and one agreement per kind. The whole suite is 1371 positions:
today's heuristic passes 1178 and the pin 516.

## Winter's delirium picks (#7190)

`Config.PriceExilePuts` (`exile_put.go`) prices both of Winter, Cynical
Opportunist's end-step picks by the permanent they put: the exile pick as
the best permanent among the named cards less 0.05 for each card exiled,
and the put, whose prompt now declares the battlefield, at the take floor
plus `cardValue`, with a 0/0 that has an {X} cost at the floor. Off, as the
arena's `heuristic-exileputflat`, the exile is a graveyard take that sums
every named card, which exiled a nine-card graveyard where three cards held
the same Nightmare Shepherd (`judged-b68c3f9c-1039-s1`), and the put keeps
choose_cards' flat price, which put Walking Ballista as a 0/0 over
Demolisher Spawn (`judged-74c8f391-1827-s2`). Both pass, and no other
suite position changes. `TestHeuristicWinterExilesLittleAndPutsTheBestPermanent`
(aiseat) drives the real card and pins the exile question's wording.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-exileputflat`, each policy holding dsc-death-toll (Winter) and dsc-jump-scare, rotated | 178000–178015, 178100–178115, 178200–178215, 178300–178315 | 64 | 42 / 22, 65.6% (53.4–76.1), Elo +112; with Winter, 35 wins on, 12 off |
| `boteval strength --tables precon` against the pin, with the change | 178600–178603 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58; pairs 6 / 2 / 16 split |
| the same deals without it (`feat/bot-r11-judged20-1`) | 178600–178603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; 46 games identical, one DSC game the same winner a turn sooner, one DSC game flipped to the pin |

The head to head beats noise: Winter's delirium triggers at every end
step of a seat holding a four-type graveyard, so the whole-graveyard
exile cost the off seats their graveyard each turn. Against the pin the
change moves only DSC-table games, one each way in winner or turn.
