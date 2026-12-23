# Judged positions, judged40 (#3615, S75)

judged29's method on develop `3ded33523` (roll-up 45), pointed at cube
decks and combat. 128 all-heuristic four-seat games on 16 new lineups
drawn with Python's `random.Random(7400500)`: 12 of four of tapaudit11's
40-card `ta11c-*` cube decks and 4 of two cube decks and two curated ones.
Table *t* (1–16) played 8 games at seeds 7400500 + 30·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated
decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened). The cube decks were built into
the measuring binary only, under the Commander format as in data33–43.
No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged29's, with the quota moved onto combat: windows with
two or more distinct non-mana moves and no two moves sharing a label, ×4
for a seat that lost, ×3 for rounds 4–10, ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 4
attack, 4 block, 2 target, 1 cast, 1 activate and 1 choice (each table
sampled with `random.Random(7400522 + t)`). That is 208 windows, 187 from
seats that lost. Eight blind passes judged the sheets (board with P/T,
counters and who attacks or blocks what, oracle text in view, the seat's
hand, the stack, commander damage, the last 30 log lines, the moves
without mana taps), two tables each. A second review re-derived the 4
clear windows the bot got wrong, with its move and reason shown: 3 kept, 1
arguable (Prosperous Innkeeper added to a swing at a seat with two 1-power
blockers, a trade the blind pass called a loss). `suite run` reproduced
the in-game pick on all 208 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged37 | judged36 | judged33 |
|---|---:|---|---:|---|---:|---:|---:|
| attack | 64 (49, 2) | 14 of 15 (93%, 70–99) | 1 (1.6%) | 13 (87%) | 0% | 10% | 0% |
| block | 64 (36, 8) | 27 of 28 (96%, 82–99) | 1 (1.6%) | 27 (96%) | 8% | 0% | 8% |
| target | 32 (20, 1) | 11 of 12 (92%, 65–99) | 1 (3.1%) | 10 (83%) | 10% | 4% | 13% |
| cast | 16 (7, 1) | 9 of 9 (100%, 70–100) | 0 (0.0%) | 9 (100%) | 5% | 8% | 2% |
| activate | 16 (10, 7) | 6 of 6 (100%, 61–100) | 0 (0.0%) | 6 (100%) | 3% | 5% | 8% |
| choice | 16 (7, 3) | 9 of 9 (100%, 70–100) | 0 (0.0%) | 8 (89%) | 10% | 10% | 15% |
| **all** | **208 (129, 22)** | **76 of 79 (96%, 89–99)** | **3 (1.4%, 0–4)** | **73 (92%)** | 5.8% (4–9) | 5.5% (3–8) | 7.6% (5–11) |

The arguable count holds the 128 windows the blind passes called arguable
and the one clear window the review set aside. At 62% it is higher than in
any earlier round (judged37 169 of 330, judged36 114, judged33 142):
most windows are now attacks and blocks, and the judges called most
combat windows close. So the overall
rate, 1.4% (0–4), is below judged33–37's 4.5–7.6% with intervals that
barely overlap, but it is not a like-for-like number. Counted over the
clear windows alone it is 3 of 79, 3.8% (1–11), against judged37's 19 of
143 (13%), judged36's 18 of 188 (10%) and judged33's 25 of 188 (13%). Attacks and blocks, the focus of this round, miss 2 of 128.
The pin misses 6 of the clear windows, 3 of the misses among them, so
today's lead is 3 windows.

One miss class is new: #7413 (a committed race or attrition plan keeps
every attacker outside its swing home, two windows, the first fixed
below). The other two misses are windows on #7099 (Arcbound Javelineer
tapped with no counter left to deal X = 0 damage, fixed on
`feat/bot-r11-judged40-2`) and #7141 (a block that adds Frenzied Devils
to Deathbloom Ritualist's block on Dralnu, Lich Lord, whose damage is
a sacrifice of that many permanents). Ten more windows the bot played
differently from the judge were arguable; three of them are the same
#7413 shape (a free attack at a low seat skipped: Firewing Phoenix with
no flier across, Ludevic at a seat on 5 with no creatures).

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-3062907e-1217-s3` | attack | 7400680 + g, T6, round 7 (seat 3) | An attrition plan sent Gisa and Glamer Spinners; Phoenix of Ash, decayed and unable to block, stayed home with no untapped flier across the table. Blind pass: arguable; the review called it clear and the suite holds it as a miss. | #7413 |
| `judged-ed97f330-1181-s2` | attack | 7400860 + g, T12, round 6 (seat 2) | A race plan made only of a goaded Bird at a seat on 3 kept Rendmaw (5/5 menace) and Bolg (5/5) home against three blockers that cannot stop all of them, crack-back 6 against 33. | #7413 |
| `judged-24e92ca6-1324-s0` | target | 7400680 + g, T6, round 7 (seat 0) | Arcbound Javelineer, its modular counter gone, tapped to deal X = 0 damage to Bola Slinger attacking another seat (+2.50). | #7099 |
| `judged-fe0de35c-1867-s3` | block | 7400770 + g, T9, round 12 (seat 3) | Done blocking with Frenzied Devils free, where adding it to the block on Dralnu, Lich Lord (damage to Dralnu is a sacrifice of that many permanents) takes six of the attacker's permanents, not three. | #7141 |

**In the suite.** 13 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 4 misses above (`judged-3062907e-1217-s3`
included, on the review's call), with the bot's move as a reject (each has a
`known-misses.txt` line naming its issue until a fix removes it), the 3
clear windows only the pin misses, and one agreement per kind. The whole
suite is 2118 positions: on develop `3ded33523` plus the positions,
today's heuristic passes 1777 and the pin 669.

## A race still sends a free attacker that is no reserve (#7413)

`Config.RaceSendsFreeExtras` (`race_free_extra.go`): once a committed race
or attrition plan has declared its swing, an attacker that can't block or
has vigilance, and that no creature at the defending seat can block,
attacks too (see
[bot.md](../bot.md#a-race-still-sends-a-free-attacker-that-is-no-reserve-7413-s75)).

| run | games | result |
|---|---:|---|
| head to head against `heuristic-racekeepsextras`: judged40's table 6 (ta11c-10-wub, ta11c-08-wr, ta11c-05-wb, ta11c-06-ur, the Gisa and Phoenix of Ash table) and a white cube table (ta11c-15-wbg, ta11c-00-wu, ta11c-14-wug, ta11c-13-wrg), both seatings, seeds 7402000–7402015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; deal pairs 0 / 0 / 32 split |
| against the pin, `boteval strength --tables precon --seeds 4`, seeds 7402200–7402203, with both judged40 switches (judged40-2's build) | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16. Develop `3ded33523` on the same deals: identical game for game |

`judged-3062907e-1217-s3` passes and leaves `known-misses.txt`
(1778 / 2118); no other position changes. `TestRaceSendsAFreeAttackerThatCantBlock`
fails with the switch off; `TestRaceStillKeepsABlockableExtraHome` is the
guard (#7413's second window stays open).

## An X-damage row with no counters to pay X (#7099)

`Config.ZeroXDamageIsEmpty` (`empty_activations.go`): a row of the bot's
own that only deals X damage, with X paid by removing counters its source
holds none of, is an empty activation (see
[bot.md](../bot.md#an-x-damage-row-with-no-counters-to-pay-x-7099-s75)).

| run | games | result |
|---|---:|---|
| head to head against `heuristic-zeroxdamage`: the two judged40 tables with Arcbound Javelineer's ta11c-10-wub (ta11c-11-ubr, ta11c-02-br, ta11c-17-ubg, ta11c-10-wub; ta11c-10-wub, ta11c-08-wr, ta11c-05-wb, ta11c-06-ur), both seatings, seeds 7402100–7402115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; deal pairs 0 / 0 / 32 split |
| against the pin, `boteval strength --tables precon --seeds 4`, seeds 7402200–7402203, with both judged40 switches | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 5 / 3 / 16. Develop on the same deals: identical game for game |

`judged-24e92ca6-1324-s0` passes and leaves `known-misses.txt`
(1779 / 2118, against judged40-1's 1778); no other position changes.
`TestZeroXDamageWithNoCountersPasses` fails with the switch off;
`TestZeroXDamageOnlyReadsTheCounters` is the guard.

## A tutor's pick reads the board (#7411, S75)

`Config.TutorReadsBoard` (`tutor_board.go`; off is the arena's
`heuristic-tutorflat`) corrects the price of a card named out of a library
search or look by what the board needs. It discounts removal with nothing
to hit and a mana dork or rock the bot has no use for. It charges a
removal's returned body, and credits an X drain that kills a seat. The tests
are judged38's three windows (#3615): `TestDiabolicTutorTakesTheKillOverIdleRemoval`
(seed 1382003, game `2e1b3885`, seq 3335: Exsanguinate over Utter End
against two empty boards, 15 Swamps and Y'shtola),
`TestTransmuteTakesTheAnswerOverSpareRamp` (seed 1380902, `152dd73e`,
seq 834: Mana Drain over Ornithopter of Paradise) and
`TestOjutaiTakesTheCleanRemoval` (seed 1381010, `07d9ad78`, seq 896:
Swords to Plowshares over Rapid Hybridization). Each fails with the switch
off, and each has a guard: a Grave Titan to answer keeps Utter End, and a
bot short of mana keeps the Ornithopter. The three windows' frozen views
are judged38's to capture, so they are not suite positions here. They are in
the suite now; [the section below](#a-looked-at-card-says-what-it-does-7411-s75)
has the result.

Measured on develop `3ded33523` (roll-up 45) plus the change. Decks come
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tutorflat` on judged38's tables 20, 9 and 10 (mkc-deep-clue-sea, esper-control, otc-desert-bloom, m3c-tricky-terrain; azorius-counters, dsc-jump-scare, golgari-reanimator, m3c-graveyard-overdrive; otc-desert-bloom, mono-black-aristocrats, blc-family-matters, azorius-counters), both seatings | 7411000–7411011, 7411100–7411111, 7411200–7411211 | 72 | 36 / 72, 50.0% (38.7–61.3), Elo +0; deal pairs 0 / 0 / 36 split, 33 of 36 on the same turn |
| `boteval strength --seeds 8` against the pin, develop and branch | 1000–1007 | 48 | 25 / 48 on both, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15; all 48 games the same winner on the same turn |

The games cannot see the change: a tutor window is rare, and when it comes
the pick seldom decides the game. It is kept because it removes three
judged wrong picks with no regression. Suite: 1768 of 2105 on develop and
on the branch (pin 663), with no new miss.

## A looked-at card says what it does (#7411, S75)

judged38's three #7411 windows, run on develop `3fbdfe47d`:
`judged-2e1b3885-3335-s0` (Exsanguinate) and `judged-152dd73e-834-s2` (Mana
Drain) pass, and fail with `TutorReadsBoard` off. `judged-07d9ad78-896-s1`
(Dragonlord Ojutai) missed. The unit test's board gave the two options their
`purpose`; the server sent it on a search's options and never on a look's,
so the bot could not see that Rapid Hybridization gives back a 3/3. The
same gap explains judged39's `judged-b99ff3f4-1464-s2`, where Evercoat Ursine
hid Oversimplify behind the bot's own board.

The server now sends `purpose` and `ability_rows` on a look's options, read
behind `Config.ReadLookPurposes` (`look_purposes.go`; off is the arena's
`heuristic-lookpurposeflat`). Both frozen views predate the fields, so both
stay known misses. The Ojutai window was recaptured by replaying seed 1381010
(chairs blc-family-matters, azorius-counters, otc-desert-bloom,
mono-black-aristocrats, lockstep, `BlockGrace` off) with decision logs: the
same seq, hands, board and moves, and the bot takes Swords to Plowshares. It
is in the suite as `judged-aa358c33-896-s1`. Seed 7390510 no longer
reaches the Ursine window, so `TestHideawayPicks7411WithItsOptionsStamped`
stamps the frozen view with what the server sends now, and the bot hides
Scrawling Crawler. Suite: 2050 of 2503, against develop's 2049 of 2502; no
other position changes. No head-to-head games were played for this change.
