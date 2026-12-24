# Judged positions, judged22 (#3615, S75)

judged21's method on develop `26468e061` (roll-up 26) plus the queued
`feat/bot-r11-judged21-1` (Winter's picks and judged20's hideaway). 240
all-heuristic four-seat games on 20 new lineups shaped like judged21's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(195000)` and checked against every lineup listed on #3615.
Table *t* (1–20) played 12 games at seeds 195000 + 100·*t* + *g*, *g* =
0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face, name included).
0 stalls, 0 draws, median game 11 rounds.

The sample is judged21's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2 cast,
2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop
(each table sampled with `random.Random(195022 + t)`). That is 330
windows, 293 from seats that lost. Twenty blind passes judged the sheets,
one table each. The 35 clear windows the bot got wrong were re-derived by
a second review with the bot's move shown: 27 kept, 6 arguable, 2 where
the judge was wrong (a {0} equip that can move again, and a Temple Bell
still usable at the end step). That leaves 27 misses. `suite run`
reproduced the in-game pick on all 330 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged21 misses | judged20 misses | judged19 misses |
|---|---:|---|---:|---|---:|---:|---:|
| cast | 40 (17, 1) | 37 (92%, 80–97) | 3 (8%) | 33 (82%) | 15% | 12% | 10% |
| activate | 60 (18, 3) | 47 (78%, 66–87) | 13 (22%) | 41 (68%) | 8% | 12% | 13% |
| target | 100 (39, 4) | 92 (92%, 85–96) | 8 (8%) | 84 (84%) | 8% | 7% | 12% |
| block | 40 (13, 8) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | 5% | 5% | 2% |
| attack | 40 (24, 0) | 38 (95%, 83–99) | 2 (5%) | 33 (82%) | 10% | 2% | 0% |
| pass / hold | 20 (8, 1) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | 5% | 0% | 5% |
| choice | 20 (2, 6) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 5% | 0% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 10 (100%) | 10% | 10% | 10% |
| **all** | **330 (123, 23)** | **303 (92%, 88–94)** | **27 (8.2%, 6–12)** | **275 (83%)** | 8.2% (6–12) | 7.3% (5–11) | 8.2% (6–12) |

On judged17's mix of kinds the rate is 6.7%. On the round's own mix, six
rounds in a row now sit between 7% and 10%. Activations rose to 13 of 60 (22%,
13–34): three mana rocks sacrificed for a card while the hand needs their
mana (#7149, a fix queued), two Skullclamp draws left unused (#7146), and
three instant-speed activations spent in the bot's own main phase (#7217,
new). Blocks, choices and land drops had no miss. 25 of the 27 misses are
shared with the pin. Two new issues: #7216 (token-copy picks, fixed below)
and #7217. The other misses are windows on #7149, #6764, #7146, #7184,
#6665, #6699, #6700, #6719, #6770, #7099 and #7183, and five single
windows on #3615.

**In the suite.** 65 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 27 misses, with
the bot's move as a reject (26 have a `known-misses.txt` line; the Satya
window passes with the fix below), the 30 windows only the pin misses, and
one agreement per kind. The whole suite is 1436 positions: today's
heuristic passes 1220 and the pin 526.

## Token-copy picks (#7216)

`Config.PriceTokenCopyPicks` (`copy_pick.go`) prices a trigger's pick
among the bot's own permanents for a token copy by the copies it makes:
each candidate's board value as an untapped body without its counters,
twice for "or two if it's a" one of its subtypes, as a tiebreak under
`OwnPermanentTarget`. A copy of a legendary permanent adds nothing (the
legend rule). Off, as the arena's `heuristic-copypickflat`, every
candidate keeps the flat price and the first offer wins: Satya copied
Ledger Shredder over Wurmcoil Engine at 4 life
(`judged-727b229f-1458-s3`). With it that window passes, and so do three
earlier known misses: judged21's Hazel Treasure over a Squirrel
(`judged-b8c63973-1844-s3`), and judged18's Hazel Insect over a Beast
(`judged-0246f065-846-s0`) and Satya copy of Overclocked Electromancer
(`judged-b18bb6c1-2024-s2`). judged18's Echoing Assault window
(`judged-b75645cb-1126-s0`) still misses: it no longer copies the
legendary Bello but takes Echoing Assault over Alchemist's Talent. No
other position changes. `copy_pick_test.go` pins the Satya and Hazel
windows with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-copypickflat`, decks m3c-creative-energy (Satya) and blc-squirreled-away (Hazel) at alternate chairs, both seatings, rotated | 198000–198031 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 4 / 3 / 25 split |
| `boteval strength --tables precon` against the pin, with the change | 198600–198603 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 9 / 2 / 13 split |
| the same deals without it (`--current heuristic-copypickflat`) | 198600–198603 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; 45 games identical, one M3C game flipped to today's, two end a turn later with the same winner |

The games cannot tell the fix from noise: a token-copy pick comes up a few
times a game on two decks. The fix is kept because it removes a clearly
wrong decision with no regression in the suite or the games.
