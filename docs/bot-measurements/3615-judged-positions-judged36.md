# Judged positions, judged36 (#3615, S75)

judged35's method on develop `9245012e0` (roll-up 40 plus #7321 and
#7355). 240 all-heuristic four-seat games on 20 new lineups shaped like
judged35's (ten of two curated or wide decks and two precons from
different sets, five of three and one, five of one and three), drawn with
Python's `random.Random(950000)` and checked against the lineups named on
#3615 and #6980. Table *t* (1–20) played 12 games at seeds 950000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. 0 stalls,
0 draws.

The sample is judged35's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(950022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows. Twenty
blind passes judged the sheets, one table each (judged26's sheet). Three
second reviews re-derived the 24 clear windows the bot got wrong, with its
move shown and the log of the rest of the turn: 18 kept, 2 arguable (a
Burnished Hart added to a block that trades for Turntimber Sower, and a
Topography Tracker attack into an Exterminator Magmarch that dies too) and 4
where the judge was wrong (a Portent order the next shuffle erased, a
double block that killed Stella Lee, a Coercive Recruiter steal of Bennie
Bracks that drew a card at end step, and a Shifting Ceratops that was
tapped anyway). For a kept miss the accepted moves are the judge's and the
reviewer's together. `suite run` reproduced the in-game pick on all 188
clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged35 misses | judged34 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (21, 0) | 16 (84%, 62–94) | 3 (8%) | 14 (74%) | 10% | — |
| activate | 60 (22, 3) | 32 (91%, 78–97) | 3 (5%) | 29 (83%) | 10% | 5 of 60 |
| target | 100 (28, 14) | 54 (93%, 84–97) | 4 (4%) | 41 (71%) | 3% | — |
| block | 40 (15, 6) | 19 (100%, 83–100) | 0 (0%) | 16 (84%) | 0% | — |
| attack | 40 (14, 0) | 22 (85%, 66–94) | 4 (10%) | 23 (88%) | 0% | — |
| pass / hold | 20 (5, 0) | 14 (93%, 70–99) | 1 (5%) | 13 (87%) | 0% | — |
| choice | 20 (7, 4) | 7 (78%, 45–94) | 2 (10%) | 7 (78%) | 5% | — |
| land | 10 (2, 1) | 6 (86%, 49–97) | 1 (10%) | 6 (86%) | 10% | — |
| **all** | **330 (114, 28)** | **170 of 188 (90%, 85–94)** | **18 (5.5%, 3–8)** | **149 (79%)** | 4.5% (3–7) | 5.5% (3–8) |

The arguable count holds the 108 windows the blind passes called arguable
and the 6 clear ones the review set aside. "Heuristic agrees" and "pin
agrees" count the 188 clear windows. The overall rate, 5.5% (3–8), is
inside judged35's 4.5% (3–7), judged34's 5.5% (3–8), judged33's 7.6%
(5–11), judged32's 7.0% (5–10) and judged31's 7.0% (5–10). Attacks carry the
most (4 of 40), after two rounds with none. The pin misses 39 of the clear
windows, so today's lead is 21 windows; 15 of the 18 misses are shared with
it.

Four miss classes are new: #7378 (a shockland paid 2 life on turn 1 for
Path to Exile with no target, fixed below), #7379 (Island played before
Zimone, Mystery Unraveler, so its landfall was lost, fixed on
`feat/bot-r11-judged36-2`), #7380 (Fight Rigging's counter put on Zimone
over the 6/6 it would make 7/7 for the hideaway card, open) and #7381
(Jacked Rabbit kept home with two seats that can't kill it, where the pin
attacks, open). The other misses are windows on #7150 (3), #7274, #7276,
#7315, #6765, #6791 and #7331, and five single windows on #3615: Rapid
Hybridization cast over a net-mana Frantic Search with seven cards to
discard, Beast Within at sorcery speed over developing, Rhystic Study's tax
paid at the cost of the held Terminate, Winter's trigger exiling 13 of 14
graveyard cards, and Merfolk Sovereign sent into an untapped Kynaios and
Tiro. `judged-ac3c85cf-1068-s3` (#7274, Seal of Cleansing at the bot's own
Ransom Note) passes on develop `fcc5eb278` after roll-up 41, so it has no
`known-misses.txt` line.

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-8dd0799e-1488-s1` | activate | 950410, T4, round 8 (izzet-spellslinger) | With only Treasure and Mind Stone open, the bot spent the Treasure's blue on Rapid Hybridization and ended up discarding 7 cards in cleanup. Frantic Search costs {1}{U} with Archmage of Runes, draws 6 cards counting Veyran's doubled triggers, and untaps three U/R lands. That mana still pays for Rapid Hybridization on Ancient Greenwarden plus more spells, each of which draws 4 more cards. | #3615 |
| `judged-88a151a3-1431-s2` | attack | 950604, T6, round 8 (otc-most-wanted) | At 20 life with 16 commander damage from an 8/8 lifelink Atraxa, the bot tapped Drana to hit heuristic0 for 3. That left Marshland Bloodcaster as its only untapped flier, and Teferi (2 loyalty) can tick up to -3 before heuristic1's turn and phase the Bloodcaster out. Drana should have killed Teferi with 3 first-strike damage, or stayed home as a second flying blocker. | #6791 |
| `judged-877466f0-1575-s0` | attack | 950803, T8, round 9 (lcc-veloci-ramp-tor) | The bot passed with Command Tower untapped instead of giving Shifting Ceratops haste for G, leaving 5 power at home. The only later use of that mana was moving Skullclamp onto Ceratops after combat, which did nothing, and at 39 life the bot had no need to keep Ceratops back. | #7150 |
| `judged-f3b96acc-115-s0` | choice | 951000, T10, round 1 (group-hug) | On turn 1 with no one-mana play (Path to Exile has no target, Kwain needs two lands), the bot paid 2 life to have Hallowed Fountain enter untapped and then used none of the mana; entering tapped was free. | #7378 |
| `judged-7964e286-983-s2` | cast | 951008, T10, round 6 (mono-green-stompy) | With Avenger of Zendikar and five Plants on board, the bot spent its last two mana (Forest + Mind Stone) cracking Mind Stone for one card instead of casting Rampant Growth, which ramps a land and triggers landfall to put a +1/+1 counter on all five Plants. | #7276 |
| `judged-474f904e-1058-s2` | pass | 951111, T11, round 8 (mono-white-weenie) | The bot passed at begin combat instead of tapping Mikaeus to put +1/+1 on each other creature; with ~16 attackers that makes about 34 power against heuristic1 at 22 with only three small blockers and no untapped mana, a game-winning swing, whereas the unpumped attack dealt only 16. | #7150 |
| `judged-ac3c85cf-1068-s3` | activate | 951206, T12, round 6 (mkc-deadly-disguise) | The bot sacrificed Seal of Cleansing to destroy its own Ransom Note, throwing away two of its own cards for nothing; it should have passed and kept both. | #7274 |
| `judged-74f7d0ea-983-s3` | activate | 951208, T12, round 6 (gruul-counters) | At its own end step the bot let Benevolent Hydra's free tap go unused; moving a counter to Primordial Hydra gives it 2 counters (7 to 9), which doubles to 18 with trample next upkeep instead of 14 without trample. | #7150 |
| `judged-a4ef6f71-1585-s0` | cast | 951209, T12, round 10 (gruul-counters) | The bot played Stomping Ground tapped when Mountain or Cinder Glade would enter untapped, losing a mana; it then could only make Hydra Broodmaster monstrous for X=1 (one hydra token) instead of X=2 (two bigger tokens) while at 13 life facing a dragon board. | #6765 |
| `judged-94db6771-1170-s0` | cast | 951210, T12, round 8 (wubrg-dragons) | The bot cast Beast Within on Primordial Hydra at sorcery speed, spending the mana that with the Forest drop and Jegantha could have cast Miirym and then Neriv (with a Miirym copy); the instant could have waited for heuristic1's upkeep, and the Beast token it gave them blocked and killed Jegantha. | #3615 |
| `judged-f2fb51b7-1440-s0` | target | 951308, T13, round 7 (m3c-tricky-terrain) | Benthic Anomaly's token gets the summed 14/15 stats whichever creature it copies; the bot copied Rampaging Baloths (no haste, empty hand for landfall) instead of Aurelia, whose flying, vigilance and haste would have let a 14-power flier attack this turn and still defend. | #7315 |
| `judged-85176141-1155-s1` | choice | 951402, T14, round 6 (m3c-graveyard-overdrive) | The bot paid 1 for Rhystic Study, leaving only one untapped land so Terminate could not be held up through two opponents' turns at 10 life; heuristic0 was already discarding to hand size, so denying the card was worth little. | #3615 |
| `judged-75806b65-877-s1` | target | 951501, T15, round 5 (dsc-death-toll) | For Winter's delirium trigger the bot exiled 13 of its 14 graveyard cards, including both Grist and Professor Onyx, to put Yedora onto the battlefield; a minimal four-type set (Skinner, Forest, Conduit, Grist or Onyx) gets a strong permanent and keeps the graveyard that Deadbridge Chant and the Cemetery Tampering in hand (20+ cards) rely on. | #3615 |
| `judged-a55be65c-2266-s3` | target | 951702, T17, round 12 (mkc-revenant-recon) | Charnel Serenade's surveil 3 came before its 'return a creature card from your graveyard' clause with an empty graveyard, and the bot kept all three cards on top, so the reanimation returned nothing. Binning Ancient Stone Idol would have put a 12/12 trampler onto the battlefield, with heuristic0 at 4 life. | #7331 |
| `judged-0dae6b33-650-s0` | attack | 951706, T17, round 4 (blc-peace-offering) | The bot skipped attacking with Jacked Rabbit (2/3), whose attack trigger makes two 1/1 Rabbit tokens for free. heuristic1 (Voice of Victory 1/3, Cat 1/1) and heuristic3 (Mirko 1/3, H.E.R.B.I.E. 1/1) can't kill it even with a double block; only heuristic2's Lamentation could. | #7381 |
| `judged-f4d2233b-1161-s1` | attack | 951809, T18, round 7 (lcc-ahoy-mateys) | The bot sent Merfolk Sovereign (2/2) at heuristic0, who had an untapped Kynaios and Tiro (2/8) that blocked and killed it for free. With Cemetery Reaper also lost to Solemn Simulacrum, the attack only got the Zombie's 3 damage through, so the bot traded two creatures for one Solemn that also drew heuristic0 a card. | #3615 |
| `judged-ee4b6db0-520-s0` | land | 951908, T19, round 4 (dsc-jump-scare) | The bot played Island first and then cast Zimone, so Zimone's landfall never triggered. Temple, Command Tower, Hinterland Harbor and Mind Stone already pay for Zimone's four mana, so casting Zimone first and then playing Island gets a free manifest dread. | #7379 |
| `judged-ee4b6db0-987-s0` | target | 951908, T19, round 6 (dsc-jump-scare) | The bot put Fight Rigging's counter on Zimone (4/4 to 5/5), which turns on nothing. A counter on Fear of Sleep Paralysis makes it 7/7 and lets the bot play the hidden Fight Rigging card for free this turn. | #7380 |

**In the suite.** 50 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 18 misses, with the bot's move as a
reject (each but `judged-ac3c85cf-1068-s3` has a `known-misses.txt` line
naming its issue until a fix removes it), the 24 clear windows only the pin
misses, and one agreement per kind. The whole suite is 1896 positions: on
develop `fcc5eb278` (roll-up 41) plus the positions, today's heuristic
passes 1610 and the pin 615.

## A shockland's life buys only a spell that has a target (#7378)

`Config.ShockPayNeedsTarget` (`replacement.go`'s
`untappedManaBuysSomething`) leaves out of a shockland's "pay 2 life so it
enters untapped?" a hand card whose spell needs a target it has none of now
(`handCardHasNoTarget`, as the land drop reads it since #6625; see
[bot.md](../bot.md)). Off, as the arena's `heuristic-shockpaysblind`, Hallowed
Fountain paid 2 life on turn 1 for Path to Exile with no creature on the
table (`judged-f3b96acc-115-s0`). With it the window passes and leaves
`known-misses.txt`, and no other position changes: 1611 of 1896.
`TestShocklandEntersTappedForRemovalWithNoTarget` pins the window with the
switch on and off; `TestShocklandStillPaysForRemovalWithATarget` pins that
removal with a creature to exile still pays.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-shockpaysblind`, two tables with shocklands and targeted removal: azorius-counters, boros-voltron, esper-control, orzhov-aristocrats; group-hug, izzet-spellslinger, mardu-vampires, selesnya-tokens; both seatings, rotated; built on develop `9245012e0` plus the change | 956000–956015, 956100–956115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged36 switches | 958000–958003 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; pairs 5 / 2 / 17 split |
| the same deals on develop `fcc5eb278` | 958000–958003 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29: 45 games identical, two with the same winner on another turn, one flipped to today's heuristic |

The games cannot tell the fix from noise: a shockland drawn beside a
removal spell with no target is a narrow window, and all 32 deals split.
The change is kept because it removes a clearly wrong decision, 2 life paid
for mana that is never used, with no regression in the suite.
