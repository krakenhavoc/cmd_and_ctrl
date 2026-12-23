# Judged positions, judged38 (#3615, S75)

judged36's method on develop `b9f16aaa3` (roll-up 44). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged36's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(1380000)` and checked against the lineups named on #3615,
#6980 and this file. Table *t* (1–20) played 12 games at seeds 1380000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. Table 13
(selesnya-tokens, otc-grand-larceny, group-hug, azorius-counters) was
killed for memory during its last game (seed 1381311); its windows come
from the 11 games it finished, and the twelfth was replayed alone and not
sampled. 0 stalls, 0 draws.

The sample is judged36's, with one difference: the ×3 weight meant for
rounds 4–10 was keyed by mistake to rounds 13 and later (a decision
record's `turn` is the round), so it went to 70 late windows; 196 of the
330 windows are from rounds 4–10 anyway. The rest is as before: windows
with two or more distinct non-mana moves and no two moves sharing a
label, ×4 for a seat that lost, ×1.5 for three or more non-mana moves, at
most one window per game and kind, and a quota per table of 5 target, 3
activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(1380022 +
t)`). London mulligan bottoms, trigger orders and commander returns are
left out. That is 330 windows, 280 from seats that lost. Twenty blind
passes judged the sheets, one table each (judged26's sheet, plus the mana
abilities on offer, the cards of a pending choice and, from table 11 on,
the attack and block declarations already made). Six second reviews
re-derived the 33 clear windows the bot got wrong, with its move shown and
the log of the rest of the turn: 24 kept, 7 arguable and 2 where the judge
was wrong (a pass that let Bastion's trigger resolve before the lethal
sacrifice in the same window, and a Taskmaster attack whose lethal line
the judge miscounted). For a kept miss the accepted moves are the judge's
and the reviewer's together. `suite run` reproduced the in-game pick on
174 of the 175 clear windows (`judged-507ea9df-2045-s0`, one of the two
judge-wrong windows, is the one it does not).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged36 misses | judged35 misses |
|---|---:|---|---:|---|---:|---:|
| cast | 40 (10, 0) | 26 of 30 (87%, 70–95) | 4 (10%) | 23 (77%) | 8% | 10% |
| activate | 60 (20, 6) | 32 of 34 (94%, 81–98) | 2 (3%) | 31 (91%) | 5% | 10% |
| target | 100 (21, 30) | 38 of 49 (78%, 64–87) | 11 (11%) | 22 (45%) | 4% | 3% |
| block | 40 (15, 7) | 16 of 18 (89%, 67–97) | 2 (5%) | 17 (94%) | 0% | 0% |
| attack | 40 (20, 1) | 15 of 19 (79%, 57–91) | 4 (10%) | 13 (68%) | 10% | 0% |
| pass / hold | 20 (10, 2) | 8 of 8 (100%, 68–100) | 0 (0%) | 6 (75%) | 5% | 0% |
| choice | 20 (6, 3) | 10 of 11 (91%, 62–98) | 1 (5%) | 9 (82%) | 10% | 5% |
| land | 10 (3, 1) | 6 of 6 (100%, 61–100) | 0 (0%) | 4 (67%) | 10% | 10% |
| **all** | **330 (105, 50)** | **151 of 175 (86%, 80–91)** | **24 (7.3%, 5–11)** | **125 (71%)** | 5.5% (3–8) | 4.5% (3–7) |

The arguable count holds the 98 windows the blind passes called arguable
and the 7 clear ones the review set aside. "Heuristic agrees" and "pin
agrees" count the 175 clear windows. The overall rate, 7.3% (5–11), is
inside judged36's 5.5% (3–8), judged35's 4.5% (3–7) upper end, judged34's
5.5% (3–8), judged33's 7.6% (5–11) and judged32's 7.0% (5–10), so the
round cannot be told from them; judged37 had posted no rate when this
round was written. Target picks carry the most (11 of 100): three land
searches (#7343), three tutors or picks to hand (#7411), and five
other picks. The pin misses 50 of the 175 clear windows, 21 of the 24
misses among them, so today's lead is 26 windows.

Three classes are new: #7409 (an all-in attacker priced below passing by
its overkill, fixed below), #7410 (Portent left an opponent's best card on
top, fixed on `feat/bot-r11-judged38-2`, its shuffle half open) and #7411
(tutor picks that ignore the board, 3 windows, open). The other misses are
windows on #7343 (3), #7141, #6696, #7235, #7242, #7315 (an Aurora Shifter
copy of the legendary Satya, after #7315's fix) and #6719, and ten single
windows on #3615. The judging also found #7407: a block move's label names
an opponent's face-down attacker that the view hides, an engine leak left
to an engine lane.

| window | kind | seed, table, round (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-bf497ad6-1621-s0` | attack | 1380101, T1, round 8 (gruul-counters) | Mossborn Hydra (1535/1535, trample, menace) attacking heuristic3 at 26 life is lethal through any blocks. The bot declared Hangarback Walker and then never declared the Hydra, so the win went unused. | #7409 |
| `judged-28468979-2258-s2` | target | 1380411, T4, round 12 (m3c-eldrazi-incursion) | With 9 lands, Shrine of the Forsaken Gods taps for {C}{C} toward Angelic Aberration, Ulalek, Behemoth and the artifacts. That is one more mana this turn (enough for Beast Within beside Aberration) and every turn after. Path of Ancestry already covers the second green, so the Forest adds nothing. | #7343 |
| `judged-2b0cd995-1635-s1` | block | 1380400, T4, round 8 (jund-landfall) | Blocking Teysa with the earthbent Smoldering Marsh saves 2 life at 12. The Marsh comes back tapped, which retriggers Bristly Bill, Druid Class and Earthbender Ascension (4th quest counter). The only cost is a 2/2 land body that the triggers more than repay. | #7141 |
| `judged-ef05687d-1492-s1` | activate | 1380503, T5, round 9 (boros-voltron) | At 15 life against Korvold 9/9 (growing) plus Dromoka 6, and unable to cast spells on heuristic0's turn, Swords on Korvold was needed now. The bot passed, never used it, and died to 10+6 next turn. | #6696 |
| `judged-b07b72d9-545-s2` | target | 1380911, T9, round 4 (m3c-graveyard-overdrive) | The land goes to hand for next turn; with no Swamp or Mountain card in hand Foreboding Ruins will enter tapped, delaying the BB needed for Phyrexian Arena or Necrogoyf, while Swamp, Smoldering Marsh, Dragonskull Summit (Cinder Glade is a Mountain), Luxury Suite and Woodland Cemetery all enter untapped. | #7343 |
| `judged-152dd73e-834-s2` | target | 1380902, T9, round 5 (azorius-counters) | With Thran Dynamo, Talisman and six lands out and no mana left this turn, a 2-mana rock is the weakest target; Mana Drain (or Counterspell/Arcane Denial) gives a hard counter to protect Ojutai and the board. | #7411 |
| `judged-56b7c265-707-s3` | cast | 1380904, T9, round 5 (m3c-graveyard-overdrive) | Stuck on three lands with no land in hand and a hand of 5-7 drops, Black Market Connections gives a Treasure or card every turn; Garruk's Uprising draws nothing with no 4-power creature and does nothing for the mana problem. | #3615 |
| `judged-07d9ad78-896-s1` | target | 1381010, T10, round 6 (azorius-counters) | Both are one-mana instant removal castable with the Plains in hand, but Swords to Plowshares exiles cleanly while Rapid Hybridization hands the opponent a 3/3; Island is redundant. A strong player takes Swords nearly every time. | #7411 |
| `judged-4549bac8-1740-s3` | attack | 1381211, T12, round 10 (selesnya-tokens) | One damage to a player at 29 life gains nothing. The untapped Pest is our only potential blocker against heuristic2's infect Phyrexian Hydra while we sit at 5 poison, with Yawgmoth's proliferate on the table. Keeping it home is clearly better. | #3615 |
| `judged-6bcbd4d5-803-s1` | cast | 1381300, T13, round 5 (otc-grand-larceny) | With exactly 6 mana, Skydiver kicked for X=4 steals Thran Dynamo: a permanent +3 mana that turns on Diluvian Primordial next turn, counts toward Arvinox, and takes ramp away from an opponent. Conqueror still kills the 2-loyalty Elspeth without Skullclamp. An unkicked Skydiver plus Pilferer and an equip gives up far more than it gains. | #3615 |
| `judged-3bf153ae-665-s1` | target | 1381411, T14, round 5 (wubrg-dragons) | Boros Signet is the only source of red or white, which Miirym, Rapacious Dragon, Jegantha and The Ur-Dragon need, and it produces as much mana as the basic Forest (Tropical Island covers green). Sacrificing the Signet cuts off most of the hand. Sacrificing the Forest keeps every colour. | #3615 |
| `judged-89d511f4-598-s1` | cast | 1381403, T14, round 4 (wubrg-dragons) | Nature's Lore (adds an untapped Forest) plus Arcane Signet uses all 3 mana and ramps two. Paying 3 for Jegantha only adds a 5-drop to an already full hand, and the bot then discarded Arcane Signet to hand size, so the turn produced no development. | #3615 |
| `judged-34cf072f-1598-s2` | block | 1381402, T14, round 9 (mono-green-stompy) | Lurking Green Dragon (4/4) and Orochi Soul-Reaver (5/4) kill each other. The block stops 5 damage, a Treasure, a manifest off our library and any ninjutsu swap. The Dragon is the weakest body on our board and rarely gets to attack, so not blocking just hands heuristic3 value. | #7235 |
| `judged-ac717378-377-s2` | cast | 1381501, T15, round 3 (mkc-deadly-disguise) | With 3 mana open after combat, a face-down Hooded Hydra sets up Kaust's free flip next turn: five +1/+1 counters and a card. Passing wasted the turn's mana, and the only white source isn't enough reason to hold Swords up. | #3615 |
| `judged-584f0a2c-1918-s3` | attack | 1381504, T15, round 13 (mardu-vampires) | Edgar has haste and first strike. Its attack trigger puts a permanent +1/+1 counter on every Vampire, Malakir Bloodwitch included. Kaust can't block profitably, and Triumph (5/5) dies to a first-striking 5/5 Edgar. The bot passed and kept Edgar home, which gained nothing, and Edgar was then Swords'd at end of turn anyway. | #3615 |
| `judged-5fa5fa11-1449-s2` | target | 1381609, T16, round 7 (dsc-jump-scare) | Putting Mountain on top gives heuristic1 a dead draw. The bot left Flaming Tyrannosaurus on top and then had them shuffle, which trades a known blank for a random card from a strong deck. The order step was moot after the shuffle, but the whole Portent line threw away its value. | #7410 |
| `judged-09e6db9b-1754-s3` | attack | 1381603, T16, round 9 (lcc-veloci-ramp-tor) | heuristic1's only creature is Whiptongue Hydra, so Rampaging Ferocidon at heuristic1 deals 3 free damage. The bot is at 30 life, so one tapped 3/3 costs it almost nothing on defence. The bot declared no attacks at all. | #3615 |
| `judged-e772f1dc-2289-s3` | choice | 1381604, T16, round 14 (simic-ramp) | With about 35 creatures and 28 cards in library, Shamanic Revelation would make the bot draw itself out, so it is a dead card. Counterspell is the bot's one answer to a topdecked sweeper while it sits on a winning board and Craterhoof, so it should be kept with Birds discarded. | #7242 |
| `judged-bbfde25a-920-s3` | activate | 1381706, T17, round 5 (blc-peace-offering) | With no creatures of its own, Oversimplify gave the three opponents 5/5, 6/6 and 7/7 Fractals and the bot a dead 0/0, so its card and its whole turn were spent for little gain. Playing Island and casting Kodama (6 mana available) develops instead and keeps the wipe for a turn when it is one-sided. | #3615 |
| `judged-64c0fcbe-2989-s2` | target | 1381811, T18, round 18 (dsc-miracle-worker) | Kamber is indestructible under Darksteel Mutation and is a commander that would go to the command zone, so a coin counter on it will almost never pay off. Pitiless Plunderer is a real opposing creature that can die and come back under your control. | #3615 |
| `judged-0947c92c-565-s3` | target | 1381900, T19, round 4 (m3c-creative-energy) | Making Aurora Shifter a copy of Satya creates a second legendary Satya, and the legend rule then put one into the graveyard: the bot lost a creature and two energy for nothing. Copying Aethergeode Miner keeps the body and gives a 3/1 with an energy engine. | #7315 |
| `judged-be2a9f7d-1415-s1` | target | 1381909, T19, round 7 (dsc-death-toll) | Rendmaw goaded the Bird token, so it can't attack you, and making it 1/1 does little. Atraxa is the opposing commander, a lifelink, deathtouch, proliferating threat that has already dealt 4 commander damage, and is the right creature to shrink. | #6719 |
| `judged-2e1b3885-3335-s0` | target | 1382003, T20, round 16 (esper-control) | Both live opponents have empty boards and the hand already holds Murder, Anguished Unmaking, Mystic Confluence, Aetherize and Fierce Guardianship. With 15+ lands, Exsanguinate next turn (plus a Y'shtola trigger) kills heuristic2 at 14 and drains heuristic1 hard. Utter End adds nothing the hand lacks. | #7411 |
| `judged-69a7f8ae-611-s0` | target | 1382006, T20, round 4 (otc-desert-bloom) | Both lands enter tapped. Cactus Preserve taps for R/G/W, which this hand needs (GG Hydra, RR Finale, W), and it becomes an 8/8 reach body with Yuma. Dunes of the Dead only gives colorless mana and a 2/2 zombie when sacrificed. That is a small edge in the Yuma sacrifice plan, but Yuma isn't out yet, so it doesn't outweigh the fixing. | #7343 |

**In the suite.** 60 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 24 misses, with the bot's move as a
reject, the 28 clear windows only the pin misses, and one agreement per
kind. The miss in seed 1380101 is frozen one decision later than the
sampled window (`judged-bf497ad6-1621-s0`, the pass after the Hangarback
Walker declaration, where the Hydra is the only attacker left to
declare), and the Portent window (`judged-5fa5fa11-1449-s2`) comes with
its fix on `feat/bot-r11-judged38-2`. The other 22 misses each have a
`known-misses.txt` line naming their issue. Rebased onto roll-up 45
(`3ded33523`), the whole suite is 2164 positions on this branch: develop
plus the positions passes 1804 and the pin 674, and this branch 1805. On
roll-up 44, before the rebase, it was 1723 and 1724 of 2050 (pin 650).

## An all-in attacker's overkill never prices the kill below a pass (#7409)

`Config.PushOverkillCapped` (`push_value.go`'s `overkillCharge`) caps
#6773's per-point charge for damage past the push seat's kill at half of
`LethalBonus` (see [bot.md](../bot.md)). Off, as the arena's
`heuristic-overkilluncapped`, the 1535/1535 trample, menace Mossborn Hydra
that was the one attacker able to get past four blockers to a seat on 26
priced at −42 and stayed home (`judged-bf497ad6-1621-s0`). With it the
Hydra attacks at +20.30 and the window passes; no other position changes.
`TestThePushSendsTheTramplerThatMakesTheKill` pins the window with the
switch on and off, and `TestOverkillChargeStillRanksTheSmallerKiller`
pins that the cap keeps #6773's order below it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-overkilluncapped`, two tables with big counters and tramplers: gruul-counters, mono-green-stompy, simic-ramp, jund-landfall; gruul-counters, lcc-veloci-ramp-tor, otc-desert-bloom, mkc-blame-game; both seatings, rotated | 1390000–1390015, 1390100–1390115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged38 switches (`feat/bot-r11-judged38-2`'s build) | 1392000–1392003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 10 / 4 / 10 split |
| the same deals on develop `b9f16aaa3` | 1392000–1392003 | 48 | 30 / 18, Elo +89: all 48 games the same winner on the same turn |

The games cannot tell the fix from noise: a lone killer that hits that far
past the kill is rare, and no deal in the head-to-head changed. The fix is
kept because it removes a clearly wrong decision, a lethal attack declined,
with no regression in games or the suite.

## An opponent's library top is its weakest card (#7410)

`Config.OpponentTopWorst` (`opp_library_top.go`) charges an ordered
placement on top of an opponent's library for the card it leaves on top, a
tenth of what that card is worth to its owner, a land read against that
player's own lands (see [bot.md](../bot.md)). Off, as the arena's
`heuristic-opptopflat`, every order of Portent's three cards tied at zero
and "leave the order alone" left Flaming Tyrannosaurus on top of
heuristic1's library over a Mountain (`judged-5fa5fa11-1449-s2`). With it
the Mountain goes on top and the window passes; no other position changes: 1806 of 2165 on roll-up 45, against
develop's 1804 (1725 and 1723 of 2051 on roll-up 44).
`TestPortentLeavesTheOpponentsWeakestCardOnTop` pins the window with the
switch on and off, and `TestOpponentTopCostReadsTheOwnersLands` pins the
land reading. The issue stays open for its other half: Portent's "have
that player shuffle their library?" that follows declares nothing, so the
bot still takes it and the order it set is lost to the shuffle.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-opptopflat`, two tables with Portent's deck: lcc-veloci-ramp-tor, dsc-jump-scare, blc-peace-offering, simic-ramp (judged38's table 16); dsc-jump-scare, izzet-spellslinger, esper-control, gruul-counters; both seatings, rotated | 1391000–1391015, 1391100–1391115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged38 switches | 1392000–1392003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 10 / 4 / 10 split; the same as develop game for game |
| the same deals with `--current heuristic-opptopflat` | 1392000–1392003 | 48 | 31 / 17, Elo +104: 47 games the same winner on the same turn, one flipped to today's heuristic. Develop and the branch match on all 48, so the flip is #7387's run-to-run drift (the two runs shared the CPU) |

Portent is in one precon (dsc-jump-scare), so the games cannot tell the
fix from noise. It is kept because it removes a clearly wrong pick with no
regression in games or the suite.
