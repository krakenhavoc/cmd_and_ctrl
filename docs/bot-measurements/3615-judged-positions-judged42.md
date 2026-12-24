# Judged positions, judged42 (#3615, S75)

judged39's method on develop `2bdd60e58` (roll-up 46), with precon decks
only. 240 all-heuristic four-seat games on 20 new lineups of four of the
24 precon decks, each from a different Commander set, drawn with Python's
`random.Random(7481000)`; none is one of the six `--tables precon`
lineups or a judged39 table. Table *t* (1–20) played 12 games at seeds
7481000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened to
their front face and its art-series rows dropped). No earlier round used
these seeds. 0 stalls, 0 draws, median game 12 rounds.

The sample is judged39's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost (287 of the 330
windows), ×3 for rounds 4–10, ×1.5 for three or more non-mana moves, at
most one window per game and kind, and a quota per table of 5 target, 3
activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(7481022 +
t)`). London mulligan bottoms, trigger orders and commander returns are
left out. That is 330 windows. Ten blind passes judged the sheets, two
tables each (the board, hands, graveyards, commander damage, the stack,
the choice's source, the last 30 log lines, the moves without mana taps
and the oracle text of every card in view). Two second reviews re-derived
the 45 clear windows the bot got wrong, with its move shown and the log of
the rest of the turn: 32 kept, 7 arguable and 6 where the judge was wrong
(among them a Karn +1 that kills an opponent's Everflowing Chalice as a
0/0, a block beside a Rogue token that was already blocking, and a
Master of the Pearl Trident copy whose islandwalk made the kill).
`suite run` reproduced the in-game pick on all 153 clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged39 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (17, 1) | 19 of 22 (86%, 67–95) | 3 (8%) | 15 (68%) | 8% |
| activate | 60 (31, 9) | 10 of 20 (50%, 30–70) | 10 (17%) | 7 (35%) | 10% |
| target | 100 (48, 12) | 25 of 40 (62%, 47–76) | 15 (15%) | 10 (25%) | 10% |
| block | 40 (10, 9) | 20 of 21 (95%, 77–99) | 1 (2%) | 19 (90%) | 2% |
| attack | 40 (16, 3) | 18 of 21 (86%, 65–95) | 3 (8%) | 16 (76%) | 2% |
| pass / hold | 20 (8, 4) | 8 of 8 (100%, 68–100) | 0 (0%) | 6 (75%) | 0% |
| choice | 20 (5, 2) | 13 of 13 (100%, 77–100) | 0 (0%) | 11 (85%) | 0% |
| land | 10 (1, 1) | 8 of 8 (100%, 68–100) | 0 (0%) | 8 (100%) | 0% |
| **all** | **330 (136, 41)** | **121 of 153 (79%, 72–85)** | **32 (9.7%, 7–13)** | **92 (60%)** | 6.4% (4–10) |

The arguable count holds the 129 windows the blind passes called
arguable and the 7 clear ones the review set aside; the 6 the judge got
wrong count as clear agreements. The overall rate, 9.7% (7–13), is the
highest since judged33 but overlaps judged39's 6.4% (4–10) and judged33's
7.6% (5–11). Activations and targets carry 25 of the 32 misses, and most
of the activation misses are one shape: an undeclared row at the flat
`ActivateBase` that spends mana the hand needed (Nephalia Drownyard twice,
Phyrexian Reclamation, Tocasia's Dig Site and Mastery of the Unseen with a
counterspell held, Benthic Biomancer's adapt over a castable Cold-Eyed
Selkie, Ozolith's counter on itself). The pin misses 61 of the 153 clear
windows, 31 of the 32 misses among them, so today's lead is 29 windows.

Three miss classes are new: #7437 (a destroy row's sacrifice cost read
as an effect, so Seal of Cleansing went at an indestructible Thassa;
fixed below), #7438 (Whisperwood Elemental sacrificed with nothing
threatening it, two windows; fixed on `feat/bot-r11-judged42-2`) and
#7439 (Mimic Vat activated with no card exiled with it; open). The other
misses are windows on #7242 (3 discard picks: the only Island, Ulvenwald
Hydra over Anger with a Mountain out, a Swamp over a Forest Titania
replays), #6770 (3), #6655 (4), #7420 (a Suffer the Past at its own
graveyard, which `feat/bot-r11-judged39-2` fixes for new games), #7422
(Benthic Anomaly copying Gemrazer over Pantlaza), #7381, #7332, #7141,
#6719 and twelve single windows on #3615.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-0373f8f3-1810-s2` | activate | 7481602, T6, round 11 (dsc-jump-scare) | #7438 |
| `judged-143c9467-610-s0` | target | 7482310, T13, round 4 (otc-quick-draw) | #6655 |
| `judged-14a6038e-1834-s1` | target | 7482409, T14, round 10 (dsc-death-toll) | #7242 |
| `judged-14a6038e-621-s0` | activate | 7482409, T14, round 4 (mkc-deep-clue-sea) | #3615 |
| `judged-187c1d3e-1088-s1` | target | 7481905, T9, round 7 (mkc-revenant-recon) | #6770 |
| `judged-1c616c15-1656-s0` | target | 7481500, T5, round 9 (mkc-blame-game) | #7437 |
| `judged-1d81f8a9-1496-s2` | target | 7481302, T3, round 10 (m3c-graveyard-overdrive) | #7420 |
| `judged-204aadcf-2078-s3` | block | 7481706, T7, round 10 (blc-animated-army) | #7141 |
| `judged-2eb709a2-589-s1` | cast | 7482003, T10, round 4 (dsc-miracle-worker) | #6655 |
| `judged-399f079e-532-s0` | activate | 7482104, T11, round 4 (mkc-deep-clue-sea) | #3615 |
| `judged-42c4382e-1797-s0` | target | 7482309, T13, round 9 (m3c-graveyard-overdrive) | #7242 |
| `judged-520d49c6-507-s1` | target | 7481901, T9, round 4 (mkc-revenant-recon) | #7242 |
| `judged-5707d650-1445-s3` | target | 7482009, T10, round 8 (dsc-miracle-worker) | #6719 |
| `judged-5a261eed-1970-s1` | activate | 7482803, T18, round 11 (mkc-deadly-disguise) | #7438 |
| `judged-5f1c08d8-1349-s3` | target | 7482406, T14, round 7 (blc-peace-offering) | #3615 |
| `judged-64736e7c-1923-s1` | attack | 7481106, T1, round 10 (m3c-creative-energy) | #7381 |
| `judged-66ef9675-857-s3` | activate | 7483000, T20, round 5 (blc-squirreled-away) | #3615 |
| `judged-6900c381-1341-s3` | activate | 7482605, T16, round 8 (mkc-revenant-recon) | #6770 |
| `judged-6d22fb27-1708-s1` | activate | 7481410, T4, round 8 (lcc-explorers-of-the-deep) | #3615 |
| `judged-803493ee-2548-s2` | activate | 7481100, T1, round 15 (blc-squirreled-away) | #3615 |
| `judged-90083d92-1256-s3` | attack | 7483007, T20, round 6 (dsc-death-toll) | #7332 |
| `judged-982a753d-1523-s0` | activate | 7482300, T13, round 9 (mkc-blame-game) | #6770 |
| `judged-9ee8978a-780-s1` | cast | 7481811, T8, round 5 (m3c-eldrazi-incursion) | #6655 |
| `judged-b299375a-1676-s1` | target | 7481301, T3, round 9 (m3c-graveyard-overdrive) | #3615 |
| `judged-ba78ca9d-1686-s1` | attack | 7482004, T10, round 8 (otc-quick-draw) | #3615 |
| `judged-c5e5ca43-668-s1` | cast | 7483011, T20, round 4 (m3c-tricky-terrain) | #6655 |
| `judged-e2e0dba4-706-s3` | target | 7481903, T9, round 5 (mkc-revenant-recon) | #3615 |
| `judged-e950a20d-1124-s1` | target | 7482805, T18, round 6 (blc-squirreled-away) | #3615 |
| `judged-ea036c30-1680-s2` | target | 7481707, T7, round 9 (m3c-eldrazi-incursion) | #7422 |
| `judged-ea036c30-2047-s1` | activate | 7481707, T7, round 10 (lcc-veloci-ramp-tor) | #7439 |
| `judged-ed701d2a-1511-s1` | target | 7481804, T8, round 9 (lcc-ahoy-mateys) | #3615 |
| `judged-f7132d57-1226-s2` | target | 7482700, T17, round 8 (lcc-ahoy-mateys) | #3615 |

**In the suite.** 70 more `judged` positions, tagged by kind with a third
tag, `miss`, `pin-miss` or `agree`: the 32 misses with the bot's move as
a reject (each with a `known-misses.txt` line until a fix removes it),
the 30 clear windows only the pin misses, and one agreement per kind. On
develop `2bdd60e58` plus the positions today's heuristic passes 1806 of
2175 and the pin 672.

## A destroy row's cost is not what it does to its pick (#7437)

`Config.DestroyLabelSkipsCost` (`destroy_targets.go`) reads #6699's
destroy-only label without its cost, the text before the first ": "
([bot.md](../bot.md), beside #6699's `PriceDestroyIndestructible`).
Off, as the arena's `heuristic-destroyreadscost`, Seal of Cleansing's
"Sacrifice this enchantment: Destroy target artifact or enchantment." was
never destroy-only, and the bot sacrificed it at an indestructible Thassa,
God of the Sea at +10.84 (`judged-1c616c15-1656-s0`). With it that window
passes and leaves `known-misses.txt`, and no other position changes: 1807
of 2175. `TestSealOfCleansingSparesIndestructibleThassa` pins the window
with the switch on and off; `TestDestroyOnlyLabelSkipsTheCost` holds the
label reading.

## A creature's own undeclared sacrifice row pays for it (#7438)

`Config.ChargeCreatureSelfSacrifice` (`creature_self_sacrifice.go`)
charges an untargeted row with no priced purpose that sacrifices its own
nontoken creature for the creature, scaled by `dyingAnyway`, as #7079
charges a granted row. Off, as the arena's `heuristic-freecreaturesac`,
Whisperwood Elemental was sacrificed at the flat +0.50 in its own second
main with no sweep in sight (`judged-0373f8f3-1810-s2`) and in answer to a
stun (`judged-5a261eed-1970-s1`). With it both windows pass and leave
`known-misses.txt`, and no other position changes: 1809 of 2175.
`TestWhisperwoodWindowsKeepTheElemental` pins both windows with the switch
on and off; `TestWhisperwoodIsSacrificedOnlyIntoASweep` keeps the
sacrifice into a Wrath, and `TestATokensOwnSacrificeRowKeepsTheProxy`
leaves a token at the flat price.
