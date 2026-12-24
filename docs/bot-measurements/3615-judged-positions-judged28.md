# Judged positions, judged28 (#3615, S75)

judged26's method on `feat/bot-r11-judged26-2` (develop `4c0cc390d`,
roll-up 33, plus the queued judged23-1, judged24-1, judged24-2,
judged26-1 and judged26-2). 240 all-heuristic four-seat games on 20 new
lineups shaped like judged26's (ten of two curated or wide decks and two
precons from different sets, five of three and one, five of one and
three), drawn with Python's `random.Random(370000)` and checked against
the 235 lineups listed on #3615 and #6980. Table *t* (1–20) played 12
games at seeds 370000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep
--block-grace 0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face and its art-series rows dropped). No earlier judged
round, nor judged27 (285000 + …) or trigaudit5 (280000 + … and
290000 + …), used these seeds. 0 stalls, 0 draws.

The sample is judged26's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(370022 + t)`). That is
330 windows, 290 from seats that lost. Ten blind passes judged the
sheets, two tables each (judged26's sheet). Two second reviews
re-derived the 31 clear windows the bot got wrong, with its move shown
and the log of the rest of the turn: 21 kept, 6 arguable, 4 where the
judge was wrong (two of them because the bot made the judge's play a
moment later: Reveillark sacrificed and an Eldrazi Spawn sacrificed once
the stack resolved). For a kept miss the accepted moves are the judge's
and the reviewer's together. `suite run` reproduced the in-game pick on
all 319 windows it accepts; the other 11 accept every non-mana move.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged27 misses | judged26 misses | judged24 misses | judged23 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (28, 0) | 36 (90%, 77–96) | 4 (10%) | 25 (62%) | 2% | 15% | 10% | 2% |
| activate | 60 (28, 1) | 57 (95%, 86–98) | 3 (5%) | 51 (85%) | 15% | 10% | 5% | 3% |
| target | 100 (52, 5) | 94 (94%, 88–97) | 6 (6%) | 77 (77%) | 16% | 5% | 13% | 20% |
| block | 40 (14, 1) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 12% | 5% | 8% | 10% |
| attack | 40 (24, 0) | 36 (90%, 77–96) | 4 (10%) | 31 (78%) | 5% | 2% | 2% | 10% |
| pass / hold | 20 (5, 2) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 10% | 5% | 5% |
| choice | 20 (11, 2) | 18 (90%, 70–97) | 2 (10%) | 17 (85%) | 0% | 0% | 0% | 0% |
| land | 10 (9, 0) | 10 (100%, 72–100) | 0 (0%) | 7 (70%) | 10% | 0% | 10% | 10% |
| **all** | **330 (171, 11)** | **309 (94%, 90–96)** | **21 (6.4%, 4–10)** | **259 (78%)** | 10.3% (7–14) | 6.7% (4–10) | 7.9% (5–11) | 10.0% (7–14) |

The arguable count holds the 165 windows the blind passes called
arguable and the 6 clear ones the review set aside. The overall rate,
6.4% (4–10), is judged26's within noise, and its interval overlaps every
round's since judged20, judged27's 10.3% (7–14) included. Attack (10%)
and cast (10%) are the highest kinds. The pin agrees on 78% of windows,
so today's lead is 50 windows; 20 of the 21 misses are shared with the
pin. One miss class is new, #7284 (two attack windows, one fixed below).
The other misses are windows on #6719, #6765, #7146, #7147 (2) and
#7150 (2), and twelve single windows on #3615: Conduit of Worlds' cast
that locked out The Eldest Reborn, a commander chump at 18 life, Thought
Monitor before Chief of the Foundry, a land drop played over Lord
Windgrace's +2 discard at 9 life, an Island played before Growth Spiral,
no Olivia block to trade with Syr Konrad, Agitator Ant's counters on
Stella Lee over a 7/7 flying Shark, a surveil that kept every card with
an empty creature graveyard, a Plains discarded over a fifth Island,
Yuriko held back from a safe attack at 38 life, Kaust attacking instead
of turning a face-down attacker up, and a suspect aimed at a player
about to die.

**In the suite.** 45 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 21 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 17 clear windows only the pin misses, and one
agreement per kind (land has none: its one clear window is a pin miss).
The whole suite is 1745 positions: on the base, today's heuristic passes
1433 and the pin 580.

## The attack reserve counts summoning-sick blockers (#7284)

`Config.ReserveCountsBlockers` (`attack_reserve.go`) has the attack
reserve, which keeps `AttackReserve` (1) bodies home below
`ReserveLife` (25), count the bot's untapped creatures that can block
(not goaded away, not suspected) rather than only the creatures offered
an attack. Off, as the arena's `heuristic-reservebyattackers`, the bot
at 13 life kept Olivia, Opulent Outlaw home beside the summoning-sick
Kamber and Laurine, with no untapped flyer at the table
(`judged-27c82f68-1139-s0`). With it that window passes, and so does
judged18's `judged-2bb3d6df-1041-s2` (Thundermaw Hellkite kept home
beside two face-down creatures). Both leave `known-misses.txt`, and no
other position changes: 1435 of 1745.
`TestTheAttackReserveCountsSummoningSickBlockers` pins the window with
the switch on and off, and its guard: with Kamber and Laurine tapped,
Olivia is the reserve again.

#7284's second window (`judged-d2b2ab61-871-s1`, Shredder, Shadow Master
alone at 17 life) stays a known miss. Dropping the flat reserve whenever
`AttackKeepsBlockers` prices the crack-back passes it, but sends
Kynaios and Tiro, the bot's only blocker at 8 life, at Lord Windgrace in
judged18's `judged-61af93ae-1230-s3`, so that change was not kept; the
issue asks the owner which way to go.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-reservebyattackers`, two creature tables (otc-most-wanted, dimir-ninjas, boros-voltron, mono-white-weenie; mardu-vampires, selesnya-tokens, mkc-deadly-disguise, gruul-counters), both seatings, rotated | 373000–373011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split |
| `boteval strength --tables curated` against the pin, with the change | 373600–373603 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120; pairs 5 / 1 / 6 split |
| the same deals without it (`--current heuristic-reservebyattackers`) | 373600–373603 | 24 | 15 / 9, 62.5% (42.7–78.8), Elo +89; pairs 5 / 2 / 5 split. 21 games are identical, two have the same winner sooner (turns 16 → 12, 15 → 12), and one flips to today's heuristic |

The games cannot tell the fix from noise: the two deals one policy won
in both seatings split one each way. The change is kept because it
removes a clearly wrong decision, and one more known miss, with no
regression in the suite or the games.

## A rock the hand still wants is kept (#7276)

`Config.SpareRockHandNeed` (`spare_rock_hand.go`) asks more of the
spare test in `spareManaSource` (#5085): the bot's other sources must
cover the two dearest cards in hand or the command zone together, and no
mana permanent in hand may be castable in this window. Off, as the
arena's `heuristic-sparerockdearest`, only the dearest card was counted,
and #3615 judged27 found six windows in rounds 4–7 where Mind Stone or
Commander's Sphere was cashed in for a card while the hand still wanted
its mana. With it, three of them pass and leave `known-misses.txt`,
with two earlier windows:
`judged-770c1b56-723-s0` (five lands, three four-drops in hand),
`judged-27e4ee25-938-s2` (Izoni at 6 beside a four-drop),
`judged-d381aa57-1064-s1` (a castable Talisman and Glittering Stockpile)
and, from #7149, `judged-ea9da9bb-1019-s2` (two four-drops next turn)
and `judged-2adbef1a-1361-s2`. `judged-48e4bed4-1210-s3` keeps Mind
Stone but passes instead of casting Thought Vessel, so it stays a miss
for that reason. Two stay misses as they were:
`judged-0625629c-1357-s3`, where seven other sources cover the two
dearest cards (4 + 3) exactly, and `judged-746f15a1-2729-s2`, where the
cost is the instants' mana held this turn, not the hand's want. Suite
1471 → 1476 of 1793, no new miss. `TestARockTheHandStillWantsIsKept`
pins four judged27 windows (no draw with the switch on, the draw off), and
`TestARockIsSpareOnceTheHandIsCovered` the guard: cut the hand to what
the other sources cover and the rock is spare again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sparerockdearest`, `--tables precon` (a Commander's Sphere in every deck), both seatings, rotated | 376000–376007 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 3 / 2 / 43 split |
| `boteval strength --tables curated` against the pin, with the change | 376600–376607 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 3 / 3 / 18 split |
| the same deals without it (`--current heuristic-sparerockdearest`) | 376600–376607 | 48 | 22 / 26, 45.8% (32.6–59.7), Elo −29; 46 of 48 games the same winner, two (table 0, seeds 376601 and 376602, first seating) flip to today's heuristic with the change |

The games cannot tell the fix from noise. The change is kept because it
removes a clearly wrong decision in four judged27 windows and two
older ones, with no regression in the suite or the games.

## A rock in hand must match the mana it holds back (#7412)

`Config.HandRockMatchesMana` (`spare_rock_hand.go`) narrows #7276's
castable-rock gate: a castable mana rock in hand keeps a rock on the
battlefield from reading as spare only when it makes at least as much
mana a turn, so that casting it first can take the old rock's place.
strength9 (#3615) found the gate starting the one M3C flip toward the
21:00Z code that a single changed decision explains. On seed 560004,
second seating, turn 8, m3c-creative-energy had nine other sources. It
held Dreamstone Hedron's "draw three cards" ({C}{C}{C}) for a castable
Commander's Sphere ({C}) that it priced at −0.20 and never cast. It took
Conversion Apparatus's energy instead and drew a turn late, a land drop
short. Replayed with the switch, against the same 21:00Z code, it draws
three there (+3.10). Today's side then wins the deal on turn 13; without
the switch it lost on turn 14. The new position
`spare-rock-3bc6b83a-1342-s3` (area mana) pins the window.
`TestALesserRockInHandHoldsNoDraw` fails with the switch off. #7276's
four judged27 windows (a Talisman or Thought Vessel against a one-mana
rock) and `TestARockIsSpareOnceTheHandIsCovered` pass unchanged.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-handrockanycast`, precon M3C (the deals strength9 traced), both seatings, rotated | 560000–560023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| the same on new M3C deals | 561000–561023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| head to head against `heuristic-handrockanycast`, `--tables precon` | 562000–562007 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 0 / 0 / 48 split |
| `boteval strength --tables precon` against the pin (`7f9090ce8b6f`), with the change | 563000–563003 | 48 | 38 / 10, 79.2% (65.7–88.3), Elo +232; pairs 14 / 0 / 10 split |
| the same deals without it (`--current heuristic-handrockanycast`) | 563000–563003 | 48 | 38 / 10; all 48 games the same winner on the same turn |
| strength suite | | | 1587 / 1847 (develop 1586 / 1846, plus the new position); pin 605; no new miss |

All games ran one at a time per process with `GOMAXPROCS=1` (#7387).
The games cannot tell the switch from noise: every deal was won by the
same deck in both seatings. The change is kept because it removes a
clearly wrong hold with no regression in the suite or the games.

## The attack reserve yields to a certain planeswalker kill (#7284)

`Config.ReserveYieldsToWalkerKill` (`attack_reserve_walker.go`; off is
the arena's `heuristic-reserveoverwalkerkill`; see [bot.md](../bot.md)) is
for judged32's `judged-b48f7045-1194-s2`. At 11 life the bot kept
Malcolm, Keen-Eyed Navigator, its only creature, home while Elspeth,
Sun's Champion was on 1 loyalty behind a tapped board. The attack was
already priced at +2.69 with the crack-back charged; the flat reserve
skipped it first. The position passes and leaves `known-misses.txt`, and
no other position changes: 2053 of 2502 (develop 2052, pin 750).
`judged-61af93ae-1230-s3` (Kynaios) still passes and
`judged-d2b2ab61-871-s1` (Shredder) is still a known miss: the general
question is the owner's. `TestTheAttackReserveYieldsToACertainWalkerKill`
fails with the switch off, and holds the guards: a walker the hit does not
kill, an untapped flying blocker, and 10 life against a swing for 7.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-reserveoverwalkerkill`, three tables with planeswalkers (lcc-ahoy-mateys, jund-landfall, blc-peace-offering, mono-white-weenie; atraxa-superfriends, golgari-reanimator, jund-landfall, selesnya-tokens; otc-most-wanted, blc-family-matters, blc-squirreled-away, atraxa-superfriends), both seatings, rotated, lockstep | 1700000–1700007 | 48 | 23 / 23 and 2 draws, 50.0% (36.1–63.9), Elo +0; pairs 0 / 0 / 23 split and one drawn |

Every deal is an exact mirror, so the games show no gain and no loss: the
window is rare. The two draws are one deal, both seatings, that stalled at
turn 9 on a Liliana, Dreadhorde General choice with no legal move.
