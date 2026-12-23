# Judged positions, judged34 (#3615, S75)

judged30's method on develop `9f9f2949a` (roll-up 40). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged30's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(840000)` and checked against the 437 lineups listed on
#3615, #6980 and this file; none repeats. Table *t* (1–20) played 12
games at seeds 840000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep
--block-grace 0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened to
their front face and its art-series rows dropped). No earlier round used
these seeds. 0 stalls, 0 draws.

The sample is judged30's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(840022 + t)`). Trigger
orders, commander returns and mulligans are left out. That is 330
windows, 300 from seats that lost. Ten blind passes judged the sheets
(two tables each). Three second reviews re-derived the 25 clear windows
the bot got wrong, with its move shown and the log of the rest of the
turn: 18 kept, 5 arguable, 2 where the judge was wrong (heuristic2's
empty board was Teferi's Protection, and the Llanowar Elves the judge
wanted was cast after combat). For a kept miss the accepted moves are
the judge's and the reviewer's together. `suite run` reproduced the
in-game pick on 161 of the 162 clear windows; the other is a Lightning
Greaves equip that the runner's loop breaker (CR 732) turned into a pass
in the game, and the pass is an accepted move.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged33 misses | judged32 misses | judged31 misses | judged30 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (18, 1) | 37 (92%, 80–97) | 3 (8%) | 33 (82%) | 2% | 5% | 18% | 2% |
| activate | 60 (22, 8) | 55 (92%, 82–96) | 5 (8%) | 49 (82%) | 8% | 13% | 7% | 3% |
| target | 100 (51, 8) | 95 (95%, 89–98) | 5 (5%) | 89 (89%) | 13% | 8% | 8% | 6% |
| block | 40 (16, 3) | 37 (92%, 80–97) | 3 (8%) | 37 (92%) | 8% | 0% | 0% | 0% |
| attack | 40 (24, 0) | 38 (95%, 83–99) | 2 (5%) | 38 (95%) | 0% | 8% | 5% | 2% |
| pass / hold | 20 (10, 4) | 20 (100%, 84–100) | 0 (0%) | 19 (95%) | 0% | 0% | 5% | 0% |
| choice | 20 (6, 2) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | 15% | 10% | 0% | 5% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 0% | 0% | 10% | 0% |
| **all** | **330 (149, 26)** | **312 (95%, 92–97)** | **18 (5.5%, 3–8)** | **294 (89%)** | 7.6% (5–11) | 7.0% (5–10) | 7.0% (5–10) | 3.3% (2–6) |

The arguable count holds the 142 windows the blind passes called
arguable and the 7 clear ones the review set aside. The overall rate,
5.5% (3–8), is inside the intervals of judged30 to judged33, so the round
cannot be told from them; it is the second lowest since judged25. The
target kind falls to 5% from judged33's 13%. Activations and casts carry
the most (5 and 3): two Commander's Sphere sacrifices for a card in
rounds 4–5 with the mana still needed (#7276), and the two Carrion Feeder
and Echoing Assault kills left on the table (#6724). The pin misses 41
of the 162 clear windows, 15 of the 18 misses among them, so today's lead
is 23 windows. Two classes are new: #7351 (fixed below) and #7352 (a
Ninja hard-cast in the main phase with ninjutsu open, owner question).
The other misses are windows on #6724 (2), #7141 (2: Enduring
Curiosity's free trade not taken, Valgavoth blocking into wither), #7276
(2), #7331 (2: surveils that keep H.E.R.B.I.E. over Mirko's free return
and Ancient Stone Idol over Necromancy), #6765, #7147, #7148 (Archon of
Cruelty's edict at the seat with a token rather than the seat whose only
creature is its commander), #7332 (Solemn Simulacrum held home from
Kaito on 2 loyalty) and #7342 (`feat/bot-r11-judged33-2` may fix it),
and three single windows on #3615: Sinister Starfish held when convoke
still paid Pile On, Elvish Rejuvenator taking a Forest over Urza's Tower
with an everything-counter Island out, and a block that saved Tezzeret on
2 loyalty at 13 life against Yuriko and Satoru.

**In the suite.** 46 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 18 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), 20 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1751 positions: on develop
`9f9f2949a` (roll-up 40) plus the positions, today's heuristic passes 1478
and the pin 590.

## A hit trigger needs a player (#7351)

`Config.AttackPricesHitTriggers` (`attack_hit_triggers.go`) adds, to an
attack at a player that connects, what the attacker's own "deals combat
damage to a player" triggers are worth, and charges an attack at a
planeswalker the most those triggers would pay at an opponent it could
attack instead (CR 120.3c: damage to a planeswalker is not damage to a
player). Off, as the arena's `heuristic-hitblind`, Yuriko, the Tiger's
Shadow took 1 of Nissa, Who Shakes the World's 8 loyalty through
`urgentWalkerAttack` (+7.03, the −8 put back a turn) when neither
opponent had a blocker and heuristic2 was on 9
(`judged-02a5dffd-1664-s1`). With it the near-ultimate attack no longer
clears the pass bar and Yuriko goes at heuristic2: 1479 of 1751, no other
position changes. `TestYurikoHitsAPlayerOverAPlaneswalker` pins the
window with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-hitblind`, two tables with Yuriko and the Ninjas (dimir-ninjas, atraxa-superfriends, mono-black-aristocrats, lcc-blood-rites; dimir-ninjas, mono-blue-artifacts, otc-grand-larceny, orzhov-aristocrats), both seatings, rotated | 843000–843015 on each table | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin | 843600–843603 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 10 / 2 / 12 split |
| the same deals with the switch off (`--current heuristic-hitblind`) | 843600–843603 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; all 48 games have the same winner on the same turn |

The games cannot tell the fix from noise: it changes one target choice,
for a creature with a hit trigger, when a planeswalker is also open.
The change is kept because it removes a clearly wrong decision with no
regression in the suite or the games.
