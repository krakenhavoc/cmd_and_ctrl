# Judged positions, judged39 (#3615, S75)

judged37's method on develop `3ded33523` (roll-up 45), with precon decks
only. 240 all-heuristic four-seat games on 20 new lineups of four of the
24 precon decks, each from a different Commander set (Bloomburrow, Lost
Caverns, Karlov Manor, Thunder Junction, Duskmourn and Modern Horizons 3
Commander), drawn with Python's `random.Random(7390000)`; none is one of
the six `--tables precon` lineups, and lcc-veloci-ramp-tor was never
drawn. Table *t* (1–20) played 12 games at seeds 7390000 + 100·*t* + *g*,
*g* = 0–11 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all`, turn budget 60, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened to their front
face and its art-series rows dropped). No earlier round used these seeds.
0 stalls, 0 draws, median game 12 rounds.

The sample is judged37's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost (this time
read from the seat's own result: 293 of the 330 windows are from seats
that lost), ×3 for rounds 4–10, ×1.5 for three or more non-mana moves,
at most one window per game and kind, and a quota per table of 5 target,
3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(7390022 +
t)`). London mulligan bottoms, trigger orders and commander returns are
left out. That is 330 windows. Twenty blind passes judged the sheets, one
table each (judged26's sheet). Three second reviews re-derived the 32
clear windows the bot got wrong, with its move shown and the log of the
rest of the turn: 21 kept, 7 arguable and 4 where the judge was wrong (a
double block whose other blocker the judge missed, a Tocasia's Dig Site
surveil whose Whispering Snitch ping made the kill, an Amulet of Vigor
line that ends with the same two permanents, and a Yuma attack the judge
called lethal through two untapped blockers). `suite run` reproduced the
in-game pick on all 330 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged37 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (18, 0) | 19 (86%, 67–95) | 3 (8%) | 17 (77%) | 5% |
| activate | 60 (30, 4) | 20 (77%, 58–89) | 6 (10%) | 17 (65%) | 3% |
| target | 100 (40, 17) | 33 (77%, 62–87) | 10 (10%) | 23 (53%) | 10% |
| block | 40 (18, 6) | 15 (94%, 72–99) | 1 (2%) | 15 (94%) | 8% |
| attack | 40 (23, 1) | 15 (94%, 72–99) | 1 (2%) | 13 (81%) | 0% |
| pass / hold | 20 (9, 0) | 11 (100%, 74–100) | 0 (0%) | 10 (91%) | 0% |
| choice | 20 (6, 2) | 12 (100%, 76–100) | 0 (0%) | 9 (75%) | 10% |
| land | 10 (3, 0) | 7 (100%, 65–100) | 0 (0%) | 7 (100%) | 0% |
| **all** | **330 (147, 30)** | **132 of 153 (86%, 80–91)** | **21 (6.4%, 4–10)** | **111 (73%)** | 5.8% (4–9) |

The arguable count holds the 140 windows the blind passes called
arguable and the 7 clear ones the review set aside; the 4 the judge got
wrong count as clear agreements. "Heuristic agrees" and "pin agrees"
count the 153 clear windows. The overall rate, 6.4% (4–10), is inside
judged37's 5.8% (4–9), judged36's 5.5% (3–8), judged35's 4.5% (3–7),
judged34's 5.5% (3–8) and judged33's 7.6% (5–11). Targets and
activations carry the most (10 of 100, 6 of 60). The pin misses 42 of the
clear windows, so today's lead is 21 windows; 20 of the 21 misses are
shared with it.

Four miss classes are new: #7419 (an untap row at a permanent already
untapped; fixed below), #7420 (Suffer the Past aimed at the bot's own
graveyard; fixed on `feat/bot-r11-judged39-2`), #7421 (Survivor's Med
Kit's undeclared RadAway priced as damage at a player, open) and #7422
(Aurora Shifter copying the bot's legendary commander, its copy wording
not in the view; open). The other misses are windows on #7242 (2),
#7141, #7276, #7381, #7253, #7411, #7331, #6719, #6700, #6655, #7343 (a
Cultivate Forest over the missing Plains, after its fix) and five single
windows on #3615: Hall of Heliod's Generosity returning The Eldest Reborn
in response to Redress Fate, which returns it anyway; Ms. Bumbleflower's
counter on Exploration Broodship over an Exemplar of Light whose draw is
unused; Yuma sacrificing a Canopy Vista over a Desert that makes a Plant;
Ulvenwald Hydra taking Simic Growth Chamber over the Urza's Mine that
completes Tron; and Winter, Cynical Opportunist putting a land onto the
battlefield over Carrion Grub at 9 life.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-0536f2aa-2318-s3` | attack | 7391610, T16, round 3 (m3c-tricky-terrain) | #7381 |
| `judged-0c5ca041-443-s3` | activate | 7391003, T10, round 1 (otc-quick-draw) | #6700 |
| `judged-0dce49f8-1253-s3` | target | 7390110, T1, round 2 (m3c-creative-energy) | #7422 |
| `judged-1a87e343-417-s2` | cast | 7391703, T17, round 1 (m3c-graveyard-overdrive) | #6655 |
| `judged-4e0f3401-2616-s0` | activate | 7390202, T2, round 4 (dsc-miracle-worker) | #3615 |
| `judged-544f4de2-1304-s0` | target | 7391900, T19, round 2 (mkc-deadly-disguise) | #7343 |
| `judged-56f67695-1077-s3` | activate | 7391206, T12, round 2 (m3c-tricky-terrain) | #7276 |
| `judged-58d72452-925-s2` | activate | 7391408, T14, round 2 (blc-squirreled-away) | #7421 |
| `judged-5faebc87-1510-s3` | target | 7390407, T4, round 3 (blc-peace-offering) | #3615 |
| `judged-668cd9fa-909-s0` | cast | 7390910, T9, round 2 (m3c-graveyard-overdrive) | #7420 |
| `judged-7adec31c-825-s0` | target | 7390901, T9, round 2 (mkc-revenant-recon) | #7331 |
| `judged-7bd6bdf4-1205-s2` | target | 7391809, T18, round 2 (dsc-death-toll) | #3615 |
| `judged-7bd6bdf4-748-s0` | activate | 7391809, T18, round 2 (otc-most-wanted) | #7253 |
| `judged-7edd50c5-1208-s2` | target | 7391711, T17, round 2 (m3c-graveyard-overdrive) | #7242 |
| `judged-7f2eb85e-772-s3` | block | 7390805, T8, round 2 (dsc-death-toll) | #7141 |
| `judged-935cfff3-971-s3` | target | 7391706, T17, round 2 (mkc-revenant-recon) | #7242 |
| `judged-a260daac-447-s3` | cast | 7390406, T4, round 1 (m3c-graveyard-overdrive) | #6719 |
| `judged-b99ff3f4-1464-s2` | target | 7390510, T5, round 3 (blc-peace-offering) | #7411 |
| `judged-d5120688-2031-s0` | target | 7390600, T6, round 4 (otc-desert-bloom) | #3615 |
| `judged-d5724ea9-1251-s2` | target | 7391205, T12, round 2 (m3c-tricky-terrain) | #3615 |
| `judged-fb7e8856-1889-s2` | activate | 7390111, T1, round 3 (lcc-explorers-of-the-deep) | #7419 |

**In the suite.** 51 more `judged` positions, tagged by kind with a third
tag, `miss`, `pin-miss` or `agree`: the 21 misses with the bot's move as
a reject (each with a `known-misses.txt` line until a fix removes it),
the 22 clear windows only the pin misses, and one agreement per kind. On
develop `3ded33523` plus the positions today's heuristic passes 1798 of
2156 and the pin 672.

## An untap of a permanent already untapped (#7419)

`Config.IdleUntapPicks` (`untap_permanents.go`) prices an own row whose
whole text untaps one target permanent below passing when every pick is
already untapped ([bot.md](../bot.md#an-untap-of-a-permanent-already-untapped-is-idle-7419-s75)).
Off, as the arena's `heuristic-untapuntapped`, Kiora's Follower untapped
an untapped Chasm Skulker at +0.60 over cracking a Clue at +0.50
(`judged-fb7e8856-1889-s2`). With it that window passes and leaves
`known-misses.txt`, and no other position changes: 1799 of 2156.
`TestKiorasFollowerWindowCracksTheClue` pins the window with the switch
on and off; `TestAnUntapOfAnOwnTappedCreatureKeepsItsPrice` is its guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-untapuntapped`, judged39's T1 and T4 (each with lcc-explorers-of-the-deep, the only precon or curated deck with such a row), both seatings, rotated | 7393000–7393015 on each table | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon --seeds 4` against the pin, with the change | 7394000–7394003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 split |
| the same deals on develop | 7394000–7394003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the row is in one deck, and no
deal went to the same policy in both seatings. The change is kept because
it removes a clearly wrong decision with no regression in the suite or the
games.

## Suffer the Past's card clause exiles (#7420)

Suffer the Past declared only `Answers: graveyard`, so its graveyard card
picks fell to `cardTargetValue`, which reads a card in the bot's own
graveyard as recursion. The bot cast it for X=2 at its own Cultivate and
Sol Ring at +2.90, over X=2 at heuristic1's graveyard (+2.60) and the
pass, for a net-zero drain (`judged-668cd9fa-909-s0`). The card clause now
declares `ExilesFromGraveyard(1, "")`, as Purify the Grave's does, so
`PriceGraveyardExile` (#4559) charges the bot's own card as a cost. It
needs no new Config field: `PriceGraveyardExile` off (inside the arena's
`heuristic-nomanasink`) reads the picks as before. The frozen window
predates the declaration, so it stays in `known-misses.txt`.
`TestSufferThePastIsNotAimedAtItsOwnGraveyard` adds the entry to that
window. With the entry the bot does not aim the spell at itself, and with
the switch off it does again. The suite is unchanged: 1799 of 2156.

| measurement | seeds | games | result |
|---|---|---:|---|
| against the pin on judged39's T9 and T17 (each with m3c-graveyard-overdrive, the only deck with Suffer the Past), both seatings, rotated, with the change | 7395000–7395015 on each table | 64 | 38 / 26, 59.4% (47.1–70.5), Elo +66; pairs 8 / 2 / 22 split |
| the same deals without it (judged39-1) | 7395000–7395015 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44; pairs 7 / 3 / 22 split; 4 games differ |
| `boteval strength --tables precon --seeds 4` against the pin, with the change | 7394000–7394003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 split; 1 game differs from judged39-1, same result |

The games cannot tell the fix from noise (two more wins in 64). It is kept
because it removes a clearly wrong decision with no regression in the
suite or the games.
