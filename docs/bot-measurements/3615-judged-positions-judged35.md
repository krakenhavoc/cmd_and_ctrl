# Judged positions, judged35 (#3615, S75)

judged29's method on develop `80a1b7bfc` (roll-up 40 plus #7321). 240
all-heuristic four-seat games on 20 new lineups shaped like judged29's (ten
of two curated or wide decks and two precons from different sets, five of
three and one, five of one and three), drawn with Python's
`random.Random(920000)`. Table *t* (1–20) played 12 games at seeds 920000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round used these seeds. 0 stalls,
0 draws. Tables 7 and 11 were killed for memory partway and replayed whole
from their first seed; lockstep makes the replay the same games.

The sample is judged29's: windows with two or more distinct non-mana moves
(identical labels merged), ×4 for a seat that lost, ×3 for rounds 4–10,
×1.5 for three or more non-mana moves, at most one window per game and
kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(920022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 281 from
seats that lost. Eleven blind passes judged the sheets (board, oracle text
in view, the seat's own pending choice, commander damage, the last 30 log
lines, the moves without mana taps), one or two tables each. Three second
reviews re-derived the 18 clear windows the bot got wrong, with its move
shown and the log of the rest of the turn: 15 kept and 3 arguable (an
attack with a hexproof creature that has no reach, a Skullclamp equip
before the Lightning Greaves equip that followed anyway, and a Woe Strider
sacrifice that costs a point of damage). For a kept miss the accepted moves
are the judge's and the reviewer's together. `suite run` reproduced the
in-game pick on 145 of the 146 clear windows; `judged-4767c18b-2459-s3`
plays a land outside its game.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged34 | judged33 misses | judged32 |
|---|---:|---|---:|---|---|---:|---|
| cast | 40 (27, 1) | 36 (90%, 77–96) | 4 (10%) | 37 (92%) | — | 2% | — |
| activate | 60 (29, 3) | 54 (90%, 80–95) | 6 (10%) | 55 (92%) | 5 of 60 | 8% | 8 of 60 |
| target | 100 (48, 10) | 97 (97%, 92–99) | 3 (3%) | 87 (87%) | — | 13% | — |
| block | 40 (13, 11) | 40 (100%, 91–100) | 0 (0%) | 36 (90%) | — | 8% | — |
| attack | 40 (22, 1) | 40 (100%, 91–100) | 0 (0%) | 40 (100%) | — | 0% | — |
| pass / hold | 20 (9, 1) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | — | 0% | — |
| choice | 20 (6, 2) | 19 (95%, 76–99) | 1 (5%) | 18 (90%) | — | 15% | — |
| land | 10 (1, 0) | 9 (90%, 60–98) | 1 (10%) | 10 (100%) | — | 0% | — |
| **all** | **330 (155, 29)** | **315 (95%, 93–97)** | **15 (4.5%, 3–7)** | **301 (91%)** | 5.5% (3–8) | 7.6% (5–11) | 7.0% (5–10) |

The arguable count holds the 152 windows the blind passes called arguable
and the 3 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window. The overall rate, 4.5% (3–7), is inside judged34's
5.5% (3–8), judged33's 7.6% (5–11) and judged32's 7.0% (5–10), and above
judged30's 3.3% (2–6) with overlapping intervals. Casts and activations
carry the misses (10 of 100); targets fall from judged33's 13% to 3%. The
pin misses 29 of the clear windows, so today's lead is 14 windows; 11 of
the 15 misses are shared with it.

Three miss classes are new: #7364 (a token Skullclamp kills charged its
whole flying body, fixed below; its second window, a clamp onto a 2/1 whose
megamorph rows outweigh two cards, stays open), #7365 (Myr Battlesphere taps
no Myr, fixed on `feat/bot-r11-judged35-2`) and #7367 (a landfall deck that
skips every land drop under the library horizon, two windows, open). The
other misses are windows on #6764 (2), #7150, #7315 and #7347, and five
single windows on #3615: Forger's Foundry activated with nothing exiled
under it, Garruk's +1 over its −3 draw at 11 life facing lethal, Skullclamp
sacrificed to Deadly Dispute over the creature it wears, Mana Drain's mana
left to empty with Hullbreaker Horror in hand, and Swarmyard Massacre held
in main 2 with a −14/−14 sweep that spares the bot's own board.

| window | kind | seed, table, turn (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-6eddd497-3018-s0` | target | 920206, T2, turn 52 (golgari-reanimator) | The bot tapped no Myr for Myr Battlesphere's attack trigger. It should have tapped all four for +4/+0 and 4 direct damage to heuristic2 (8 extra damage in total). The Myr cannot block heuristic2's fliers, and Lumra 28/28 vigilance, Gray Merchant and others stay home to defend 58 life. | #7365 |
| `judged-40c65b80-1701-s1` | activate | 920304, T3, turn 32 (otc-grand-larceny) | The bot spent five mana activating Forger's Foundry with no cards exiled under it, so the activation did nothing. Tapping Raul, Trouble Shooter to mill one card from each player was free value, since Raul lets it cast a spell milled this turn and its hand was empty. | #3615 |
| `judged-bc998c43-1873-s3` | activate | 920808, T8, turn 41 (mono-red-aggro) | The bot passed with a Treasure and Mana Confluence open. Unearthing Molten Gatekeeper for {R} triggers Purphoros (2) and Impact Tremors (1) for 3 damage to heuristic0 and gives a hasty 2/3 attacker. Seize the Spoils could not be cast because there was no other card to discard. | #7150 |
| `judged-085cef26-668-s0` | target | 920904, T9, turn 16 (m3c-creative-energy) | Aurora Shifter's begin-combat trigger copied the legendary Sai, Master Thopterist, so the legend rule put Sai into the graveyard. Copying the Thopter would have given a flying energy earner with no loss. | #7315 |
| `judged-3b297f70-794-s2` | cast | 920909, T9, turn 19 (blc-squirreled-away) | With no creatures of its own, the bot cast Rootcast Apprenticeship to put two +1/+1 counters on opponent heuristic1's Aurora Shifter and twice make heuristic1 sacrifice an artifact, but heuristic1 had only Hourglass of the Lost to lose. It should have developed its board with Chittering Witch (four bodies) or Jadar, Gilded Goose and Nested Shambler. | #7347 |
| `judged-a747fe19-2654-s1` | target | 921103, T11, turn 51 (otc-desert-bloom) | On Kynaios and Tiro's end-step trigger the bot put no land onto the battlefield and took the draw, though it held 14 cards (Thought Vessel, so no discard pressure) including six lands. It should have put Shefet Dunes onto the battlefield: it is a Desert, so Hazezon, Shaper of Sand makes two 1/1 Sand Warriors, and it is a free extra land, worth far more than one more card in an already full hand. | #6764 |
| `judged-8ed14473-2798-s2` | activate | 921202, T12, turn 51 (mono-blue-artifacts) | The bot re-equipped Skullclamp to Wurmcoil Engine, which already held it, then repeated that no-op about 20 times and burned its mana. It should have equipped a 1/1 Thopter, which dies at once and draws two cards for {1}, and repeated that with its many Thopters. | #7364 |
| `judged-e21b873b-1020-s3` | activate | 921302, T13, turn 23 (dsc-jump-scare) | With an empty hand and one open mana, the bot equipped Skullclamp to Zimone (3/3 to 4/2, nothing gained). Equipping Ainok Survivalist (summoning sick, can't attack) or Den Protector, both 2/1, kills it at once and draws two cards. | #7364 |
| `judged-bfd727c2-2471-s3` | activate | 921307, T13, turn 48 (atraxa-superfriends) | At 11 life against heuristic2's lethal board (12 Soldiers, Storm-Kiln Artist 16/2, Niv-Mizzet and more), the bot used Garruk's +1 for one 3/3 Beast that cannot stop the swarm. Garruk's -3 would have drawn four cards off Atraxa's power with four lands open, the only line that can find a sweeper or an answer. | #3615 |
| `judged-e722502e-419-s3` | cast | 921407, T14, turn 11 (jund-landfall) | The bot sacrificed Skullclamp itself to Deadly Dispute and drew two. Sacrificing the Clamp-equipped Delighted Halfling (after tapping it for mana) draws four, plus the Treasure, and keeps Skullclamp for later. | #3615 |
| `judged-ea93e63b-810-s3` | choice | 921505, T15, turn 18 (atraxa-superfriends) | Ordering Brainstorm's two cards, the bot put Ugin, the Spirit Dragon on top of its only land, the Island. It will draw an uncastable 8-drop next turn and miss its land drop. Island should go on top. | #6764 |
| `judged-4767c18b-2652-s3` | activate | 921507, T15, turn 49 (jund-landfall) | With seven lands in hand, Exploration for an extra drop and a full landfall board (Avenger of Zendikar's 13 Plants, Mossborn Hydra, Moraug's extra combats, Bristly Bill, Earthbender Ascension), the bot passed its precombat main without playing a land and skipped combat. It should play lands first (and Greaves the Hydra for haste). | #7367 |
| `judged-4767c18b-2459-s3` | land | 921507, T15, turn 45 (jund-landfall) | With Stomping Ground, Forest and Exotic Orchard in hand and Moraug, Earthbender Ascension, Druid Class, Valakut Exploration and Bristly Bill out, the bot passed its precombat main without playing a land. That gave up every landfall trigger and Moraug's extra combat. | #7367 |
| `judged-12fdc3bf-1498-s1` | cast | 921704, T17, turn 33 (azorius-counters) | At 10 life facing Ghalta 12/12, the bot passed its main phase with five colorless floating from Mana Drain and let it empty. It should cast Hullbreaker Horror with that mana (Island first is harmless), then cast Ojutai from the command zone to set off Hullbreaker and bounce Ghalta. | #3615 |
| `judged-eef18a84-1481-s2` | cast | 922008, T20, turn 30 (blc-squirreled-away) | In main 2 the bot passed with 9 untapped lands (3 Swamps) and Swarmyard Massacre in hand. Casting it makes two Squirrels, and with 11 Rats, the Squirrels and Hazel (a Squirrel) it gives -14/-14 to every other creature. That wipes heuristic0's whole board (Stella Lee, Ghostly Pilferer, Captivating Crew) and costs none of the bot's own creatures. | #3615 |

**In the suite.** 41 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 15 misses, with the bot's move as a
reject (14 have a `known-misses.txt` line naming their issue until a fix
removes it), the 18 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1747 positions: on develop `80a1b7bfc` plus
the positions, today's heuristic passes 1510 and the pin 594.

## A token Skullclamp kills costs a one-mana card at most (#7364)

`Config.ClampCapsTokens` (`clamp_loss.go`'s `tokenReplacementCap`) charges a
token the clamp kills no more than `Weights.Hand` plus one
`PermanentPerMana`, as `ClampReplacementLoss` caps a card (see
[bot.md](../bot.md)). Off, as the arena's `heuristic-clamptokenbody`, a 1/1
flying Thopter cost 2.95 against the clamp's two cards at 2.40, and the bot
re-equipped the clamp onto its own host, Wurmcoil Engine, instead
(`judged-8ed14473-2798-s2`). With it the window passes and leaves
`known-misses.txt`, and no other position changes: 1511 of 1747.
`TestClampKillsAFlyingThopterTokenForTheDraws` pins the window with the
switch on and off; `TestClampTokenCapLeavesACardAlone` pins that a card's
price does not move. `TestClampIgnoresAKeywordThatEndsThisTurn`'s off case
turns this switch off too, because it takes that token on its own.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-clamptokenbody`, two tables with Skullclamp and token makers: mono-blue-artifacts, selesnya-tokens, boros-voltron, orzhov-aristocrats; dsc-jump-scare, jund-landfall, blc-animated-army, mardu-vampires; both seatings, rotated | 925000–925015, 925100–925115 | 64 | 30 / 34, 46.9% (35.2–58.9), Elo −22; pairs 0 / 2 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged35 switches | 927000–927003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 split |
| the same deals on develop | 927000–927003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a clamp beside an X/1 token is a
narrow window, and 30 of the 32 deals split. The change is kept because it
removes a clearly wrong decision, a no-op equip repeated about 20 times,
with no regression in the suite.

## Myr Battlesphere taps its Myr (#7365)

`Config.PriceTapXHits` (`tap_x_hit.go`) prices the "tap X untapped Myr you
control" attack pick at two points of `DamageToOpponent` per named
permanent (the X damage and the +X/+0) less `tapCreatureCost` (see
[bot.md](../bot.md)). Off, as the arena's `heuristic-tapxflat`, every answer
was the flat `choose cards` 0.50 and the first, "choose nothing", won
(`judged-6eddd497-3018-s0`). With it the window passes, leaves
`known-misses.txt`, and no other position changes: 1512 of 1747 with
judged35-1's switch. `TestMyrBattlesphereTapsItsMyrForTheDamage` pins the
window with the switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tapxflat`, two tables with Myr Battlesphere: golgari-reanimator, mono-blue-artifacts, selesnya-tokens, simic-ramp; mono-blue-artifacts, golgari-reanimator, esper-control, gruul-counters; both seatings, rotated | 926000–926015, 926100–926115 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22; pairs 2 / 0 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged35 switches | 927000–927003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 split; identical to develop game for game |

The games cannot tell the fix from noise: Battlesphere is in two decks and
attacks in few games. The change is kept because it removes a clearly wrong
answer, every Myr left untapped for nothing, with no regression in the
suite or the games.
