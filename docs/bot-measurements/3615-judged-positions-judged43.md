# Judged positions, judged43 (#3615, S75)

judged41's method on develop `70ecc233c` (roll-up 47), on cube and
combat tables. 128 all-heuristic four-seat games on 16 new lineups drawn
with Python's `random.Random(7491500)` and checked against every lineup
named on #6980 and in this file: twelve of four of tapaudit11's 40-card
`ta11c-*` cube decks and four of two cube decks beside two combat
curated decks (mono-red-aggro, gruul-counters, mono-white-weenie,
boros-voltron). Table *t* (1–16) played 8 games at seeds 7491500 +
100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0`, turn
budget 60, `--decision-log-mode all`, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened and its
art-series rows dropped; the cube decks were built into the measuring
binary only). No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged41's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×1.5 for three or more
non-mana moves; at most one window per game and kind; London mulligan
bottoms, trigger orders, combat damage assignment and commander returns
left out), with the combat quota per table: 4 attack, 4 block, 2 target,
1 cast, 1 activate, 1 choice (`random.Random(7491522 + t)`). One
difference: the ×3 for rounds 4–10 read the decision log's `turn` field,
which is not the table's round, so it weighted a different band of each
game. 207 windows were sampled; three did not render and were dropped,
which left 204. Eight blind passes judged them (two tables each), with
the oracle text of every card shown. A second review re-derived the 28
clear windows the bot got wrong, with its move and the rest of the turn
shown: 10 kept, 14 arguable (mostly when to crack a fetch land, and
attacks kept home beside a crack-back) and 4 where the judge was wrong
(the bot made the same attacks or blocks later in the declaration, a
flier attacked a seat with no flier, and a fetch target the hand
already paid for). Three more clear windows whose accepted moves were
every legal move were dropped as trivial. `suite run` reproduced the
in-game pick on all 103 clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 64 (34, 0) | 28 of 30 (93%, 79–98) | 2 | 23 |
| block | 64 (27, 2) | 32 of 35 (91%, 78–97) | 3 | 30 |
| target | 31 (15, 1) | 12 of 15 (80%, 55–93) | 3 | 7 |
| cast | 16 (4, 0) | 11 of 12 (92%, 65–99) | 1 | 10 |
| activate | 14 (8, 1) | 5 of 5 (100%, 57–100) | 0 | 5 |
| choice | 15 (7, 2) | 5 of 6 (83%, 44–97) | 1 | 5 |
| **all** | **204 (95, 6)** | **93 of 103 (90%, 83–95)** | **10 (4.9%, 3–9)** | **80** |

Over all 204 windows the miss rate is 4.9% (3–9), inside judged41's
4.8% (3–9) and judged37's 5.8% (4–9). Over the clear windows it is 10 of
103, 9.7% (5–17), against judged41's 8.8% (5–15). The judges called 95
windows arguable (47%, judged41 40%), most of them combat. Attacks and
blocks miss 5 of 65 clear windows. The pin misses 23 of the 103, 9 of
the 10 misses among them, so today's lead is 13 windows. Four causes are
new: #7447 (backup's counter on an opponent's creature, fixed below),
#7448 (a prevention shield given to an opponent's creature, fixed on
`feat/bot-r11-judged43-2`), #7449 (Foray of Orcs' 2 damage at creatures
it can't kill, 2 windows, open) and #7450 (a lone attacker's double
strike from Squall, SeeD Mercenary not counted, so a lethal Glamer
Spinners stayed home, open). The other misses are evidence on open
issues: #7141 (a chump block at 40 life; no gang block that kills
B'Elanna Torres, Scrapper), #7235 (no free block of a 1/1 token), #6655
(Timber Paladin over a three-Treasure Dockside Extortionist on turn 2)
and #3615 (indestructible Purphoros kept home against an Adeline that
dies blocking it).

| window | kind | seed, table, round (deck) | cause | issue |
|---|---|---|---|---|
| `judged-7b46eadd-2233-s3` | target | 7491604, T1, round 11 (ta11c-08-wr) | Bola Slinger's backup counter on heuristic0's Sludge Monster 6/6 flier, the Slinger being the bot's only creature | #7447 |
| `judged-051f7e10-2480-s1` | block | 7491706, T2, round 16 (ta11c-09-ug) | Gyre Engineer chumps a 5/9 at 40 life | #7141 |
| `judged-cd78457d-2571-s1` | block | 7491805, T3, round 16 (ta11c-16-wur) | Vizier and Blistercoil Weird not added to Yargle's block, which kills B'Elanna 6/6 | #7141 |
| `judged-53f50caf-1389-s3` | target | 7491802, T3, round 7 (ta11c-06-ur) | Foray of Orcs' 2 at Aurora Phoenix 5/3 over Xorn 3/2 | #7449 |
| `judged-0a82d23b-266-s3` | cast | 7492603, T11, round 2 (ta11c-03-rg) | Timber Paladin over Dockside Extortionist for three Treasures | #6655 |
| `judged-1bc0890e-652-s1` | target | 7492703, T12, round 4 (ta11c-06-ur) | Foray of Orcs' 2 at Goldspan Dragon 4/4 over Audacious Infiltrator 3/1 | #7449 |
| `judged-17b51a55-1398-s1` | choice | 7492704, T12, round 7 (ta11c-05-wb) | Vein Ripper's ward paid with Hagra Sharpshooter to keep Elvish Healer's shield on the Ripper | #7448 |
| `judged-1c9d2e24-1607-s1` | attack | 7492804, T13, round 9 (ta11c-10-wub) | Glamer Spinners alone has double strike from Squall: 4 flying at heuristic0 on 3 | #7450 |
| `judged-e22ef33b-1532-s1` | block | 7492901, T14, round 8 (ta11c-18-wbr) | No block of Adeline's 1/1 Human by any of four bigger creatures | #7235; dropped later, the bot already blocks that Human |
| `judged-c7e5ce9f-969-s0` | attack | 7493005, T15, round 6 (mono-red-aggro) | Indestructible Purphoros with Torbran (8 damage) kept home | #3615 |

**In the suite.** 30 more `judged` positions, tagged by kind with a
third tag `miss`, `pin-miss` or `agree`: the 10 misses, with the bot's
move as a reject (each but `judged-7b46eadd-2233-s3` has a
`known-misses.txt` line naming its issue), the 14 clear windows only the
pin misses, and one agreement per kind. The suite is 2229 positions: on
develop `70ecc233c` plus the positions, today's heuristic passes 1857
and the pin 694.

## Backup's counter goes on the bot's own creature (#7447)

`effects.BackupAlso`, the trigger behind every catalog backup creature,
declares its "target creature" clause Beneficial: the +1/+1 counter and
the abilities it grants only help what they pick (CR 702.165a). The
existing `Config.PriceBeneficialPicks` (off in
`heuristic-nobeneficialpicks`) then gives the counter to the bot's own
creature. `judged-7b46eadd-2233-s3` was frozen before the declaration;
its view gets the additive `pick_target.beneficial` flag a live view now
carries, as the help-opp re-capture did above, and it passes (the pin
still puts the counter on Sludge Monster).
`TestBackupClauseIsBeneficial` pins the declaration on Bola Slinger,
Bright-Palm, Soul Awakener and Mirror-Style Master.

| measurement | seeds | games | result |
|---|---|---:|---|
| against the pin on two tables with Bola Slinger's ta11c-08-wr (ta11c-08-wr, ta11c-05-wb, ta11c-14-wug, ta11c-02-br; judged43's T1), both seatings, rotated, lockstep: develop `70ecc233c`, then the branch with both judged43 changes | 7494000–7494015 | 64 | develop 36 / 64, 56.2% (44.1–67.7), Elo +44, pairs 10 / 6 / 16; branch 37 / 64, 57.8% (45.6–69.1), Elo +55, pairs 12 / 7 / 13; 61 games the same winner, 3 different |
| `boteval strength --seeds 8` against the pin, develop then the branch with both judged43 changes | 7494400–7494407 | 48 | 33 / 48 on both, 68.8% (54.7–80.1), Elo +137, pairs 10 / 1 / 13; all 48 games the same winner on the same turn |

The games cannot tell it from noise: a backup creature is two cards in
twenty decks. It is kept because it removes a clearly wrong decision
with no regression in the games or the suite.

## A prevention shield is not given to an opponent (#7448)

`Config.PreventShieldsHelpPick` (bot.md [A prevention shield helps what
it picks](../bot.md#a-prevention-shield-helps-what-it-picks-7448-s75); off
= `heuristic-preventshieldharm`). judged43's choice window
`judged-17b51a55-1398-s1` is Vein Ripper's ward, asked after the bot had
already aimed Elvish Healer's shield at the Ripper, so its frozen board
keeps the shield on the stack and the window stays a known miss. The
activation one step earlier is a new position from the same decision
log, `judged-17b51a55-1393-s1` (tagged `activate`, `prevent-gift`): pass,
shield the bot's own creature, or kill Rakdos Ickspitter with Hagra
Sharpshooter's −1/−1 are accepted, and every shield on an opponent or an
opponent's creature is rejected. Develop and the pin shield the Vein
Ripper; with the switch the bot does not. `TestPreventShieldIsNotGivenToAnOpponent`
pins it with the switch on and off, and `TestPreventShieldLabel` the
wording it reads.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-preventshieldharm` on two tables with Elvish Healer's ta11c-05-wb (ta11c-05-wb, ta11c-08-wr, ta11c-12-brg, ta11c-15-wbg; judged43's T12), both seatings, rotated, lockstep | 7494200–7494215 | 64 | 34 / 64, 53.1% (41.1–64.8), Elo +22; pairs 2 / 0 / 30 split |
| `boteval strength --seeds 8` against the pin, develop then the branch | 7494400–7494407 | 48 | 33 / 48 on both, 68.8% (54.7–80.1), Elo +137; all 48 games the same winner on the same turn |
| strength suite | | 2230 positions | 1858 on the branch against develop's 1857 (the new window), the pin 694, no new miss |

The games cannot tell it from noise: one deck holds the card. It is kept
because it removes a clearly wrong decision, a shield and a sacrificed
creature handed to an opponent, with no regression in the games or the
suite.
