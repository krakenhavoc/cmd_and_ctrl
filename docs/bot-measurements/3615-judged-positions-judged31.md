# Judged positions, judged31 (#3615, S75)

judged29's method on develop `ff841eeed` (roll-up 36). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged29's (ten of two curated
or wide decks and two precons from different sets, five of three and one,
five of one and three), drawn with Python's `random.Random(680000)` and
checked against the lineups listed on #3615 and #6980, judged30's included.
Table *t* (1–20) played 12 games at seeds 680000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped). No earlier round used these seeds. 0 stalls, 0
draws.

The sample is judged29's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(680022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 276 from
seats that lost. Nine blind passes judged the sheets (board, oracle text in
view, combat assignments, the seat's own pending choice, the last 30 log
lines, the moves without mana taps), two or three tables each. Three
second reviews re-derived the 39 clear windows the bot got wrong, with its
move shown and the log of the rest of the turn: 23 kept, 9 arguable, 7
where the judge was wrong (among them a Sheoldred the judge missed, a Myr
Battlesphere attack that was lethal anyway, a Greaves equip made later in
the turn and a Cactus Preserve that also makes green). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on 323 of the 324 windows it accepts (the
other 6 accept every move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged30 misses | judged29 misses | judged28 misses | judged27 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (13, 0) | 33 (82%, 68–91) | 7 (18%) | 29 (72%) | — | 2% | 10% | 2% |
| activate | 60 (22, 2) | 56 (93%, 84–97) | 4 (7%) | 53 (88%) | — | 2% | 5% | 15% |
| target | 100 (41, 12) | 92 (92%, 85–96) | 8 (8%) | 89 (89%) | 6% | 10% | 6% | 16% |
| block | 40 (19, 0) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | — | 8% | 5% | 12% |
| attack | 40 (16, 0) | 38 (95%, 83–99) | 2 (5%) | 38 (95%) | — | 2% | 10% | 5% |
| pass / hold | 20 (7, 5) | 19 (95%, 76–99) | 1 (5%) | 19 (95%) | — | 5% | 0% | 0% |
| choice | 20 (10, 5) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | — | 0% | 10% | 0% |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | — | 10% | 0% | 10% |
| **all** | **330 (129, 24)** | **307 (93%, 90–95)** | **23 (7.0%, 5–10)** | **294 (89%)** | 3.3% (2–6) | 5.5% (3–8) | 6.4% (4–10) | 10.3% (7–14) |

The arguable count holds the 113 windows the blind passes called arguable
and the 16 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window the review kept. The overall rate, 7.0% (5–10), is
inside judged29's 5.5% (3–8) and judged28's 6.4% (4–10), above judged30's
3.3% (2–6) with overlapping intervals, and below judged27's 10.3% (7–14).
Casts carry the most misses this round (7 of 40), four of them a choice
between two castable cards. Five miss classes are new: #7314 (a +1/+1
counter pick named by its trigger summary, fixed below), #7315 (a "becomes
a copy of" pick priced flat, fixed on `feat/bot-r11-judged31-2`), #7316
(combat damage divided onto cheap blockers over the opposing commander, two
windows), #7317 (a creature cast blind to the enter triggers it fires, Gemcutter
Buccaneer beside Coercive Recruiter) and #7318 (Treasure Cruise for full mana
over delve). The other misses are windows on #7242 (2), #6655, #7146, #7207,
#6765, #6719, #7147, #6770 and #7150, and seven single windows on #3615:
Gemcutter Buccaneer over Skysovereign, Garruk's −3 on a token over its 0,
Loran tapped in its own main phase with seven cards in hand, Ranger-Captain
of Eos over Elspeth, Sun's Champion's −3, two free attacks skipped (an
indestructible Giggling Skitterspike, Bello's indestructible Rain of Riches)
and Cactus Preserve animated with the last mana and never attacking.

**In the suite.** 50 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 23 misses, with the bot's move as a
reject (each has a `known-misses.txt` line naming its issue until a fix
removes it), the 19 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1636 positions: on develop `ff841eeed` plus the
positions, today's heuristic passes 1390 and the pin 573.

## A +1/+1 counter pick its trigger summary names (#7314)

`Config.CounterPickReadsSummary` (`counter_picks.go`) reads #7098's
undeclared +1/+1 counter pick from a trigger summary without "put": Heliod,
Sun-Crowned's "— a +1/+1 counter on target creature or enchantment". Off, as
the arena's `heuristic-countersummaryblind`, every own permanent kept the
flat `OwnPermanentTarget` (0.400 each) and the first offer won: Heliod, at
devotion 3 and so not a creature, took its own counter over Adeline,
Resplendent Cathar (`judged-3d3e5064-2213-s1`). With it the pick is priced
by what the counter adds (Adeline 0.510, a Cat 0.429, Heliod 0.400), the
window passes and leaves `known-misses.txt`, and no other position changes:
1391 of 1636. `TestHeliodsCounterGoesOnAdelineNotOnHeliod` pins the window
with the switch on and off, and `TestCounterSummaryWording` the wording: a
removed or a −1/−1 counter is not read.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-countersummaryblind`, two tables with mono-white-weenie (Heliod): with dsc-endless-punishment, azorius-counters and esper-control; with mono-blue-artifacts, blc-animated-army and lcc-ahoy-mateys; both seatings, rotated | 682000–682011, 682100–682111 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| `boteval strength --tables precon` against the pin, with the change | 682600–682603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same deals without it (`--current heuristic-countersummaryblind`) | 682600–682603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: Heliod is one card in one curated
deck and the trigger needs a life gain. The change is kept because it
removes a clearly wrong decision with no regression in the suite or the
games.

## A "becomes a copy of" pick by the body it copies (#7315)

`Config.PriceBecomeCopyPicks` (`copy_pick.go`) prices a pick among the bot's
own permanents whose source becomes a copy of it (Sunfrill Imitator's
"become a copy of another target Dinosaur you control") as #7286's
`PriceTokenCopyPicks` prices a token copy: by the picked body without its
counters, and nothing for a legendary one. Off, as the arena's
`heuristic-becomecopyflat`, every candidate kept the flat price and the
Imitator copied Ripjaw Raptor (4/5) over Wakening Sun's Avatar (7/7) while
attacking into an empty board (`judged-7edad8b7-2084-s0`). With it the window
passes and leaves `known-misses.txt`, and no other position changes: 1392 of
1636. `TestSunfrillImitatorCopiesTheAvatar` pins the window with the switch
on and off, and `TestBecomeCopyWording` the wording.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-becomecopyflat`, two tables with lcc-veloci-ramp-tor (Sunfrill Imitator): with azorius-counters, m3c-graveyard-overdrive and gruul-counters; with golgari-reanimator, boros-voltron and mono-green-stompy; both seatings, rotated | 683000–683011, 683100–683111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables precon` against the pin, with both judged31 changes | 682600–682603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same deals without this one (`--current heuristic-becomecopyflat`) | 682600–682603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the Imitator is one card in one
precon. The change is kept because it removes a clearly wrong decision with
no regression in the suite or the games.
