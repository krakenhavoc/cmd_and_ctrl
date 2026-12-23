# Judged positions, judged37 (#3615, S75)

judged36's method on develop `e9c640130` (roll-up 43). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged36's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's `random.Random(975000)`
and checked against the lineups named on #3615, #6980 and this file. Table
*t* (1–20) played 12 games at seeds 975000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0 --decision-log`, turn budget 60,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped).
No earlier round used these seeds. 0 stalls, 0 draws, median game 13
rounds.

The sample is judged36's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×3 for rounds 4–10, ×1.5 for three or
more non-mana moves, at most one window per game and kind, and a quota per
table of 5 target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1
choice and, on odd tables, 1 land drop (each table sampled with
`random.Random(975022 + t)`). London mulligan bottoms, trigger orders and
commander returns are left out. That is 330 windows. **One departure:**
the ×4 weight for a seat that lost was applied with a seat-mapping slip
(it read another seat's result), so it weighted no real outcome; 214 of
the 330 windows are from seats that lost, against 296 to 313 in earlier
rounds. Twenty blind passes judged the sheets, one table each (judged26's
sheet). Three second reviews re-derived the 30 clear windows the bot got
wrong, with its move shown and the log of the rest of the turn: 19 kept, 8
arguable and 3 where the judge was wrong (a Walking Ballista ping that
traded one counter for Faerie Mastermind, a Deadly Dispute held past
combat, and a Skullclamp move with one spare mana). For a kept miss the
accepted moves are the judge's and the reviewer's together, except
`judged-101c2ead-1851-s3`, whose Skullclamp was a creature, so no equip
does anything and the accepted move is the pass (#7400). `suite run`
reproduced the in-game pick on 327 of the 330 windows; the three it did
not are all misses (two kept, one arguable) where today's heuristic takes
an accepted move, and are left out of the suite.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged36 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (23, 0) | 15 (88%, 66–97) | 2 (5%) | 13 (76%) | 8% |
| activate | 60 (32, 4) | 22 (92%, 74–98) | 2 (3%) | 19 (79%) | 5% |
| target | 100 (61, 5) | 24 (71%, 54–83) | 10 (10%) | 21 (62%) | 4% |
| block | 40 (16, 4) | 17 (85%, 64–95) | 3 (8%) | 15 (75%) | 0% |
| attack | 40 (19, 1) | 20 (100%, 84–100) | 0 (0%) | 17 (85%) | 10% |
| pass / hold | 20 (8, 0) | 12 (100%, 76–100) | 0 (0%) | 10 (83%) | 5% |
| choice | 20 (4, 4) | 10 (83%, 55–95) | 2 (10%) | 9 (75%) | 10% |
| land | 10 (6, 0) | 4 (100%, 51–100) | 0 (0%) | 3 (75%) | 10% |
| **all** | **330 (169, 18)** | **124 of 143 (87%, 80–91)** | **19 (5.8%, 4–9)** | **107 (75%)** | 5.5% (3–8) |

The arguable count holds the 161 windows the blind passes called arguable
and the 8 clear ones the review set aside; the 3 the judge got wrong count
as clear agreements. "Heuristic agrees" and "pin agrees" count the 143
clear windows. The overall rate, 5.8% (4–9), is inside judged36's 5.5%
(3–8), judged35's 4.5% (3–7), judged34's 5.5% (3–8), judged33's 7.6%
(5–11) and judged32's 7.0% (5–10). Targets carry the most (10 of 100,
after 4 in judged36), and attacks have none. The pin misses 36 of the
clear windows, so today's lead is 17 windows; 15 of the 19 misses are
shared with it.

Three miss classes are new: #7399 (Liliana, Dreadhorde General's +1 taken
over her −9 on 11 loyalty, twice; fixed below), #7400 (an animated
Skullclamp equipped again and again, though it falls off; fixed on
`feat/bot-r11-judged37-2`) and #7401 (a sacrifice or keep pick that gives
up the engine for a token: Emeria Angel under Promise of Loyalty,
Stridehangar Automaton to The Eldest Reborn; open). The other misses are
windows on #7141 (3), #7150 (2, one not reproduced), #7362, #7242, #7205,
#6764 (Spirit-Sister's Call's sacrifice prompt read as an unrecognised
choice), #7367 (not reproduced) and four single windows on #3615: Betor's
counters on Jegantha over Dragonlord Dromoka, Meren returning Ghalta to
hand where Liliana's −3 wants it in the graveyard, Lamentation's trigger
at Cankerbloom over Atraxa, and Winter, Cynical Opportunist putting
Titania onto the battlefield over the Metamorphosis Fanatic that would
return her too.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-0d62238d-1811-s2` | target | 976205, T12, round 10 (wubrg-dragons) | #3615 |
| `judged-101c2ead-1312-s2` | activate | 975203, T2, round 6 (simic-ramp) | #7367 (not reproduced, left out) |
| `judged-101c2ead-1851-s3` | target | 975203, T2, round 9 (dimir-ninjas) | #7400 |
| `judged-15383311-1401-s3` | choice | 976810, T18, round 7 (dsc-death-toll) | #3615 |
| `judged-1c6863e6-1288-s2` | choice | 975908, T9, round 7 (dsc-miracle-worker) | #6764 |
| `judged-1e56464e-1816-s0` | block | 975306, T3, round 11 (selesnya-tokens) | #7141 |
| `judged-24ff9a25-2367-s0` | activate | 975606, T6, round 10 (mono-white-weenie) | #7150 (not reproduced, left out) |
| `judged-38b22dfb-1723-s1` | target | 975507, T5, round 9 (blc-family-matters) | #7401 |
| `judged-3fdbfb9d-2062-s0` | cast | 976006, T10, round 11 (atraxa-superfriends) | #7399 |
| `judged-401bbda2-1038-s2` | target | 975302, T3, round 6 (golgari-reanimator) | #3615 |
| `judged-5581fc41-1075-s0` | cast | 975508, T5, round 6 (mkc-revenant-recon) | #7150 |
| `judged-856e1482-1591-s3` | target | 975401, T4, round 8 (lcc-blood-rites) | #3615 |
| `judged-96eff614-1519-s2` | target | 976404, T14, round 8 (dsc-jump-scare) | #7362 |
| `judged-9cefac22-1270-s3` | block | 975802, T8, round 7 (boros-voltron) | #7141 |
| `judged-a1378976-1649-s1` | target | 977011, T20, round 10 (atraxa-superfriends) | #7399 |
| `judged-cda17709-1743-s2` | target | 975605, T6, round 10 (mono-blue-artifacts) | #7401 |
| `judged-d32a21ac-1795-s0` | target | 975501, T5, round 11 (group-hug) | #7242 |
| `judged-e1855174-1447-s3` | block | 976003, T10, round 8 (mkc-deadly-disguise) | #7141 |
| `judged-f00883cd-1647-s0` | target | 975811, T8, round 10 (boros-voltron) | #7205 |

**In the suite.** 46 more `judged` positions, tagged by kind with a third
tag, `miss`, `pin-miss` or `agree`: the 17 reproduced misses with the
bot's move as a reject (each with a `known-misses.txt` line), the 21 clear
windows only the pin misses, and one agreement per kind. On develop
`e9c640130` plus the positions today's heuristic passes 1615 of 1892 and
the pin 614; rebased on develop `b9f16aaa3` (roll-up 44), 1716 of 2037 and
the pin 649. Every judged37 miss still misses there.

## Liliana's −9 and a keep-one-of-each sweep (#7399)

The −9 declared nothing, so it was priced at its nine loyalty and lost to
the +1's Zombie (0.9 against −3.1 and −10.9). The row now declares
`sweep: {matches: all_permanents, how: sacrifice, opponents_only, partial,
keeps_one_of_each_type}`, as Liliana of the Veil's −6 declares its pile
split, and with `Config.PriceKeepOneOfEach` (`keep_one.go`) the sweep
takes every permanent but each opponent's most valuable permanent of each
type. Without the switch a `partial` sweep takes half of each permanent:
that already finds the −9 against wide boards, but it also fires the −9
into two lands, a 2/2 and a 1/1 a seat, where it takes one land and one
1/1 each and leaves Liliana on 2 (`TestLilianaUltimateIntoSmallBoardsWaits`).
The two judged positions were frozen without the declaration, so they
stay known misses; `TestLilianaUltimateStripsWideBoards` is their shape.
Close #7399 when a later round re-captures a Liliana window that passes.

**The re-capture (bot19).** 64 all-heuristic games on this branch with
atraxa-superfriends at four tables (seeds 7399000–7399015, 7399100–,
7399200– and 7399300–, `--rotate --lockstep --block-grace 0
--decision-log`, the same dump) offered the −9 twice, and the bot took it
both times. `judged-acdca82c-2427-s0` (seed 7399008, round 12,
atraxa-superfriends against mardu-vampires and m3c-eldrazi-incursion) is
the window #7399 describes: Liliana on 9, the bot on 45 life beside
Atraxa, heuristic1 with ten creatures (Yahenni 17/17, Edgar Markov 9/9)
and heuristic3 with two and a Thran Dynamo. The −9 is accepted (a land
drop first is harmless) and the +1, the −4 and the pass are rejected,
tagged `agree`: the pin takes the −9 too, because it reads the same
declaration. With the row's declaration removed, as develop sends it,
today's heuristic and the pin both make the +1's Zombie there. The other
offer was a game against one opponent with a lethal Tezzeret line beside
it, and is not in the suite.

**Measured.** Head to head against `heuristic-keeponeflat` on two tables
with Liliana, Dreadhorde General (atraxa-superfriends, mardu-vampires,
selesnya-tokens, m3c-eldrazi-incursion; atraxa-superfriends,
mkc-deadly-disguise, dsc-death-toll, izzet-spellslinger), both seatings,
rotated, seeds 978000–978015 and 978100–978115, 64 games: 32 / 64, 50.0%
(38.1–61.9), Elo +0, pairs 0 / 0 / 32 split. Liliana was cast in 12 of
the 64 games, and every deal went to the same deck in both seatings. Both
arms read the new declaration, so these games
measure the switch alone. Against the pin, `boteval strength --tables
precon --seeds 4`, seeds 980000–980003, with both judged37 switches
(judged37-2's build), 48 games: 25 / 48, 52.1% (38.3–65.5), Elo +14,
pairs 3 / 2 / 19; develop `e9c640130` on the same deals is identical game
for game (no precon plays Liliana). The suite is 1716 / 2037 on develop
`b9f16aaa3` plus the positions, the same as without the change (pin 649),
with no position changed. The games
cannot tell; the change is kept for the clearly wrong decision it
removes, with no regression in games or the suite.

## An Equipment that is a creature is not equipped (#7400)

An opponent's Karn, the Great Creator made the bot's Skullclamp a 1/1,
and with an empty hand the bot equipped it onto Ledger Shredder three
times that turn and again in `judged-101c2ead-1851-s3`. Each equip
resolved and the Skullclamp fell off at once: CR 301.5c says an Equipment
that's also a creature can't equip a creature unless it has reconfigure,
and the engine unattaches it as a state-based action (CR 704.5n). With
`Config.IdleEquipWhileCreature` (`equip_creature.go`) such an equip is
priced below passing, before the clamp's kill-for-draws and haste prices.
The window passes and leaves `known-misses.txt`;
`TestAnAnimatedEquipmentIsNotEquipped` is its board cut down.

**Measured.** Head to head against `heuristic-equipascreature` on judged37's
table 2 (dimir-ninjas, blc-squirreled-away, m3c-graveyard-overdrive,
simic-ramp) and a table with Karn and Skullclamp (atraxa-superfriends,
dimir-ninjas, mono-blue-artifacts, mardu-vampires), both seatings,
rotated, seeds 979000–979015 and 979100–979115, 64 games: 32 / 64, 50.0%
(38.1–61.9), Elo +0, pairs 0 / 0 / 32 split. Against the pin (seeds
980000–980003, both judged37 switches): 25 / 48, Elo +14, identical game
for game to develop. Suite 1717 / 2037 against judged37-1's 1716 (pin
649): `judged-101c2ead-1851-s3` passes, and no other position changes.
**`Config.StopTargetLoops`** (`target_loop.go`, #7392;
`heuristic-targetloops` turns it off). Found by data42: on cube deal
1042215 (tapaudit11's `ta11c-02-br`, `ta11c-06-ur`, `ta11c-15-wbg` and
`ta11c-19-urg`, built into the measuring binary only), Stolen Identity
copied an opponent's Venser, Fervent Forger. Every Venser token's enter
trigger then copied that same Venser again, and both seatings ran out the
10-minute wall: the pin's seat in seating A, today's in seating B.
Lockstep, rotation, `BlockGrace` off, turn budget 60.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-targetloops`, the same table | 1042900–1042915 | 32 | 16 / 15 / 1 stall, 51.6% (34.8–68.0), Elo +11 | 0 / 0, 16 split |
| data42's table against the pin, develop then the branch | 1042200–1042215 | 32 | 19 / 10 / 3 stalls → 19 / 11 / 2 | 31 of 32 games the same winner on the same turn |
| `boteval strength --seeds 8` against the pin, develop and the branch | 1000–1007 | 48 | 28 / 48 on both, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split; all 48 games the same |
| strength suite | | | 1586 / 1846 on develop and with the change (pin 604), the same results position by position | |

The head to head's one stall (1042906 A) is the switch-off seat in the
same loop. On the pin table, 1042215 B now ends on turn 16. The games
cannot tell the switch apart, because the window is rare. It is kept
because it removes a stall. `TestAVenserTokenStopsCopyingTheSameVenser`
fails with the switch off.
**`Config.FightRowsReadEnrage`** (`own_fight_row.go`, #7406;
`heuristic-enrageunread` turns it off, on `feat/bot-r11-data41-1`).
Found by data41 (#3615): #7274's `FightRowsHarmOwn` read no payoff in
Ripjaw Raptor's "Enrage: draw a card", so Wayta, Trainer Prodigy passed
every fight beside it (LCC 1041020 B, turn 4). Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Lockstep, rotation, `BlockGrace` off, turn budget 60, measured on
develop `e9c640130`.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-enrageunread`: the LCC precon table, and lcc-veloci-ramp-tor, m3c-graveyard-overdrive, mkc-blame-game, dsc-death-toll | 1042000–1042023 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| data41's LCC table against the pin, same deals | 1041000–1041031 | 64 | 33 / 64 with the change, 32 / 64 on develop; 63 games have the same winner, and 1041020 B moves to today's bot | |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58, on develop and with the change, game for game | 7 / 3, 14 split |
| strength suite | | | 1586 / 1846 on develop and with the change (pin 604); no new miss | |

The window is rare; the switch is kept for the clearly wrong pass it
removes. `TestWaytaFightsRipjawRaptorForItsEnrage` fails with it off.
