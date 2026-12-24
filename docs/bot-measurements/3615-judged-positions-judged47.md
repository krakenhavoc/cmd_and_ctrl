# Judged positions, judged47 (#3615, S75)

judged45's method on develop `ce1af8167` (roll-up 53), on cube and
combat tables. 128 all-heuristic four-seat games on 16 new lineups drawn
with Python's `random.Random(7565000)`: twelve of four of tapaudit11's
40-card `ta11c-*` cube decks and four of two cube decks beside two combat
curated decks (mono-red-aggro, gruul-counters, mono-white-weenie,
boros-voltron, wubrg-dragons). Table *t* (1–16) played 8 games at seeds
7565000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace
0`, turn budget 60, `--decision-log-mode all`, `GOMAXPROCS=1` per game
for #7387, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened and its art-series rows dropped;
the cube decks were built into the measuring binary only). No earlier
round used these seeds. 0 stalls, 0 draws.

The sample is judged45's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind;
mulligans, trigger orders, combat damage assignment and mana picks left
out), with the combat quota per table: 4 attack, 4 block, 2 target, 1
cast, 1 activate, 1 choice (`random.Random(7565022 + t)`). 208 windows.
Eight blind passes judged them (two tables each), with the oracle text
of every card in view. A second review re-derived the 16 clear windows
the bot got wrong, with its move, its reason and the rest of the round
shown: 10 kept, 1 arguable (Defiler of Instinct cast a turn early for 3
life) and 5 where the judge was wrong. In one of those the judge read
Frontier Warmonger's menace onto a lethal swing, but Tishana's
Tidebinder had taken the Warmonger's abilities. In another the bot made
the judge's Ickspitter ping one step later. In two more the bot's block
was half of a double block that kills the attacker, and in the fifth
Jewel Thief already had damage marked. `suite run` reproduced the
in-game pick on all 208 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 64 (40, 2) | 18 of 22 (82%, 61–93) | 4 | 16 |
| block | 64 (29, 9) | 24 of 26 (92%, 76–98) | 2 | 24 |
| target | 32 (12, 1) | 18 of 19 (95%, 75–99) | 1 | 15 |
| cast | 16 (10, 0) | 6 of 6 (100%, 61–100) | 0 | 6 |
| activate | 16 (8, 2) | 5 of 6 (83%, 44–97) | 1 | 5 |
| choice | 16 (6, 0) | 8 of 10 (80%, 49–94) | 2 | 9 |
| **all** | **208 (105, 14)** | **79 of 89 (89%, 81–94)** | **10 (4.8%, 3–9)** | **75** |

Over all 208 windows the miss rate is 4.8% (3–9), inside judged45's
3.4% (2–7) and judged43's 4.9% (3–9). Over the clear windows it is 10 of
89, 11.2% (6–19), against judged45's 6.2% (3–12) and judged43's 9.7%
(5–17). Attacks carry the most (4 of 22 clear). The pin misses 14 of the
89 clear windows, 8 of the 10 misses among them. Five causes are new:
#7498 (a sacrifice pick gives up Ainok Bond-Kin, Treebeard's first
strike), #7499 (Scalding Salamander's attack-trigger sweep not read in
its target), #7500 (a stun at 2 life pays Vein Ripper's ward with a
sacrifice whose death drains the bot), #7501 (Smothering Tithe declined
for a cast the bot then doesn't make) and #7502 (a chump of a 5/5 over an
even trade at 12 life). The Fire-Field Ogre window is #7413's and is
fixed below. The others are evidence on open issues: #7150 (B'Elanna's
{2} left unused postcombat), #6610 (Phyrexian Souleater's pumps paid in
life reach a seat on 15), #7235 (Aurelia 7/7 lifelink skips a free
block of a 1/1 token) and #3615 (at 1 life under Havoc Festival, dead
before its next turn, no all-in attack).

| window | kind | seed, table, round | cause | issue |
|---|---|---|---|---|
| `judged-228645fa-1549-s2` | attack | 7565204, T2, round 10 | dead before its next turn under Havoc Festival, no all-in for Raph & Leo's second combat | #3615 |
| `judged-2cef1910-1484-s1` | activate | 7565505, T5, round 9 | B'Elanna's {2} left unused with Ionize still payable | #7150 |
| `judged-539f16f6-1304-s3` | choice | 7565500, T5, round 8 | Kaya's Guile takes Ainok Bond-Kin over a vanilla 2/2 | #7498 |
| `judged-9fa3cab9-1337-s1` | attack | 7565607, T6, round 7 | Shaman and Souleater kept home where Phyrexian pumps reach a seat on 15 | #6610 |
| `judged-eb7fca4d-1025-s3` | attack | 7565601, T6, round 6 | Scalding Salamander at a seat its trigger can't clear | #7499 |
| `judged-76e76d36-1566-s3` | target | 7565800, T8, round 8 | stun on Vein Ripper at 2 life, its ward's sacrifice drains the bot | #7500 |
| `judged-b0b81a40-684-s1` | choice | 7565904, T9, round 4 | Smothering Tithe declined for Seize the Spoils, then nothing cast | #7501 |
| `judged-cb763da2-1393-s0` | block | 7566105, T11, round 7 | The Third Doctor chumps a 5/5 over trading with a 3/2 at 12 life | #7502 |
| `judged-0bdd883b-895-s3` | attack | 7566300, T13, round 5 | Fire-Field Ogre kept home by a race at a seat on 2 | #7413 |
| `judged-5fd531cc-1117-s0` | block | 7566503, T15, round 7 | no free Aurelia block of a 1/1 token | #7235; dropped later, the bot already blocks that Human |

**In the suite.** 22 more `judged` positions, tagged by kind with a
third tag `miss`, `pin-miss` or `agree`: the 10 misses, with the bot's
move as a reject (each but `judged-0bdd883b-895-s3` has a
`known-misses.txt` line naming its issue), the 6 clear windows only the
pin misses, and one agreement per kind. The suite is 2498 positions: on
develop `ce1af8167` plus the positions, today's heuristic passes 2039
and the pin 750.

## A race sends an attacker that forces a block it survives (#7413)

`Config.RaceSendsForcingExtras` (`race_forcing_extra.go`): once a
committed race or attrition plan has declared its swing, an attacker
outside it attacks the plan's seat when the swing's damage plus its own
kills the seat unless it is blocked, no blocker there kills it
(first strike read) and the bot's life stays above the plan's crack-back
plus the biggest opposing power (see
[bot.md](../bot.md#a-race-sends-an-attacker-that-forces-a-block-it-survives-7413-s75)).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-racekeepsforcers` on judged47's T13 (mono-red-aggro, gruul-counters, ta11c-06-ur, ta11c-11-ubr) and T16 (ta11c-02-br, ta11c-18-wbr, mono-white-weenie, mono-red-aggro), both seatings, rotated, lockstep | 7567000–7567015, 7567100–7567115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split (an exact mirror) |
| `boteval strength --seeds 8` against the pin, develop `ce1af8167` then the branch | 7568000–7568007 | 48 | 31 / 48 on both, 64.6% (50.4–76.6), Elo +104; the same wins on every table and every deck |

`judged-0bdd883b-895-s3` passes and has no known-misses line (2040 /
2498, develop 2039, pin 750); no other position changes.
`TestRaceSendsAnOgreThatForcesABlockItSurvives` fails with the switch
off; `TestRaceKeepsAnOgreAFirstStrikeBlockerKills` (the Hydra given first
strike) and judged40's `TestRaceStillKeepsABlockableExtraHome` are the
guards. The games cannot tell it from noise. It is kept because it
removes a clearly wrong decision with no regression in the games or the
suite.
