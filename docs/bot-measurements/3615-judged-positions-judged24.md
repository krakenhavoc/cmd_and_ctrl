# Judged positions, judged24 (#3615, S75)

judged23's method on develop `6d270a474` (roll-up 31) plus the queued
`feat/bot-r11-judged22-1` and `feat/bot-r11-judged23-1`. 240
all-heuristic four-seat games on 20 new lineups shaped like judged23's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(240000)` and checked against every lineup listed on
#3615. Table *t* (1–20) played 12 games at seeds 240000 + 100·*t* +
*g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn budget 60,
escalated decision logs, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face). 0 stalls, 0
draws.

The sample is judged22's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number` read as the round, which fixes
judged23's sampler bug), ×1.5 for three or more non-mana moves, at most
one window per game and kind, and a quota per table of 5 target, 3
activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd
tables, 1 land drop (each table sampled with `random.Random(240022 +
t)`). That is 330 windows, 300 from seats that lost. Ten blind passes
judged the sheets, two tables each. A first pass ran on sheets that had
lost most cards' oracle text (an art-series row in the dump shadowed the
real card); those verdicts were thrown away and every sheet was judged
again on corrected sheets. The 37 clear windows the bot got wrong were
re-derived by a second review with the bot's move shown and the log of
the rest of the turn: 26 kept, 5 arguable, 6 where the judge was wrong
(four of them because the bot made the same play a moment later: the
Aftermath Analyst sacrifice after combat, two land drops after the
commander, the Cemetery Reaper Zombie before Coercive Recruiter). `suite
run` reproduced the in-game pick on all 330 windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged23 misses | judged22 misses | judged21 misses | judged20 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (25, 0) | 36 (90%, 77–96) | 4 (10%) | 27 (68%) | 2% | 8% | 15% | 12% |
| activate | 60 (25, 6) | 57 (95%, 86–98) | 3 (5%) | 48 (80%) | 3% | 22% | 8% | 12% |
| target | 100 (41, 6) | 87 (87%, 79–92) | 13 (13%) | 76 (76%) | 20% | 8% | 8% | 7% |
| block | 40 (16, 6) | 37 (92%, 80–97) | 3 (8%) | 34 (85%) | 10% | 0% | 5% | 5% |
| attack | 40 (22, 2) | 39 (98%, 87–100) | 1 (2%) | 31 (78%) | 10% | 5% | 10% | 2% |
| pass / hold | 20 (8, 0) | 19 (95%, 76–99) | 1 (5%) | 14 (70%) | 5% | 5% | 5% | 0% |
| choice | 20 (3, 4) | 20 (100%, 84–100) | 0 (0%) | 18 (90%) | 0% | 0% | 0% | 5% |
| land | 10 (6, 0) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) | 10% | 0% | 10% | 10% |
| **all** | **330 (146, 24)** | **304 (92%, 89–95)** | **26 (7.9%, 5–11)** | **256 (78%)** | 10.0% (7–14) | 8.2% (6–12) | 8.2% (6–12) | 7.3% (5–11) |

The arguable count holds the 135 windows the blind passes called
arguable and the 11 clear ones the review set aside; the judges called
more windows arguable than in judged23 (88). The overall rate, 7.9%
(5–11), is back in the band of judged19–22 and inside judged23's
interval: six rounds in a row now sit between 7% and 10%. Target picks
fell from judged23's 20% to 13% (8–21). Of the 13, three are discards
that ignore a card's graveyard value or castability (#7242, new: Deep
Analysis's flashback, Bloodghast, Anguished Unmaking at 1 life), three
are Kynaios and Tiro or Hakbal land offers taken at 7 to 15 lands
(#6764, waiting on the owner's decision), two are land searches (#7184:
Plains over the only green source, Command Tower over the Urza's Mine
that completes Tron), and one is a sacrifice pick (#7241, new, fixed
below). 23 of the 26 misses are shared with the pin. The pin agrees on
78% of windows (judged23 84%), so today's lead is 48 windows. The other
misses are windows on #6764 (Dire Fleet Daredevil), #6765, #7139, #7141,
#7147, #7149 and #7150, and eight single windows on #3615.

**In the suite.** 56 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 26 misses, with
the bot's move as a reject, the 22 windows only the pin misses, and one
agreement per kind. judged22's `judged-388767fd-157-s0` passes since
acts3-1 (roll-up 31), so its line leaves `known-misses.txt`. The whole
suite is 1638 positions: on the base, today's heuristic passes 1358 and
the pin 563.

## Sacrifice picks keep the death payoffs (#7241)

`Config.SacrificePickPayoffs` (`sacrifice_pick.go`) credits a sacrifice
the bot chooses among its own creatures (an edict's pick, a
sacrifice_choice) with `DeathPayoff` for each `death_payoff` row it keeps
on its battlefield, per creature sacrificed, as `sacrificeCost` already
does for a sacrifice paid as a cost. Off, as the arena's
`heuristic-sacpickflat`, the bot's own Fleshbag Marauder took Vindictive
Vampire (2/3, "whenever another creature you control dies") over the
spent 3/1 Marauder (`judged-03cd5e05-1125-s3`). With it that window
passes, and no other position changes: 1359 of 1638.
`TestASacrificePickKeepsTheDeathPayoff` pins both pick paths with the
switch on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sacpickflat`, decks mono-black-aristocrats, orzhov-aristocrats, mardu-vampires and golgari-reanimator, both seatings, rotated | 243000–243023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 243600–243603 | 24 | 15 / 9, 62.5% (42.7–78.8), Elo +89; pairs 4 / 1 / 7 split |
| the same deals without it (`--current heuristic-sacpickflat`) | 243600–243603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: an edict over the bot's own
board comes up a few times a game on the aristocrats decks, and every
head-to-head deal was won by the same deck in both seatings. The change
is kept because it removes a clearly wrong decision with no regression in
the suite or the games.

## Keep picks and an engine's sacrifice (#7401)

`Config.SacrificeKeepsEngines` (`sacrifice_engine.go`) fixes two picks
from #3615 judged37, both reviewed a second time. Promise of Loyalty asks
"choose a creature you control to keep; you sacrifice the rest" as a
one-of-N own_permanents pick, which `ownPermanentsValue` priced as a
give-up: the bot kept a 1/1 Bird token and sacrificed Emeria Angel
(`judged-38b22dfb-1723-s1`, seed 975507, T5). A question carrying
`KeepPickMarker` is now priced by the candidates it does not name. The
Eldest Reborn's chapter I priced Stridehangar Automaton at its 1/4 body
and took it over the 2/2 Thopter it pumps (`judged-cda17709-1743-s2`,
seed 975605, T6); a sacrifice of the bot's own permanent now also costs
`engineLoss`: what its declared anthems give the creatures that stay,
what its landfall rows pay over the lands it expects, and its declared
yield. Off, as the arena's `heuristic-sacengineflat`, both picks are as
before. `TestAKeepPickKeepsEmeriaAngel` and
`TestASacrificeKeepsTheAnthemOverItsThopter` pin both with the switch on
and off; `TestPromiseOfLoyaltyQuestionCarriesTheKeepMarker` (`aiseat/`)
resolves the real card and fails if its question loses the marker. The
two judged positions were frozen from a bot that had already chosen, so
they are pinned by the unit tests rather than the suite.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sacengineflat`: blc-family-matters, mono-blue-artifacts, mono-white-weenie, orzhov-aristocrats; mono-black-aristocrats, blc-peace-offering, dsc-death-toll, group-hug; both seatings, rotated | 7401000–7401015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables curated` against the pin, with the change | 7401500–7401507 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; pairs 9 / 1 / 14 split |
| the same deals without it (`--current heuristic-sacengineflat`) | 7401500–7401507 | 48 | identical: every game the same winner on the same turn |
| strength suite | | | 1396 of 1733 judged, every other area full, on the branch and on develop `3ded33523`, position by position; no new miss |

The games cannot tell the fix from noise: a keep pick or an edict with an
engine beside a token is rare, and every head-to-head deal was won by the
same deck in both seatings. The change is kept because it removes two
clearly wrong decisions with no regression in the suite or the games.

## A Treasure is not leftover mana (#7244)

`Config.LeftoverKeepsTreasures` (`leftover_treasure.go`) keeps a move out
of the leftover window when its mana is more than the bot's untapped
repeatable sources make (the source a row taps left out). Paying it
would crack a Treasure, a Gold or a Lotus Petal, which keeps to the next
turn. Such a move keeps the normal threshold. Off, as the arena's
`heuristic-leftovertreasures`, the bot activated Tocasia's Dig Site
({3}, {T}: surveil 1) in the end step before its turn with every other
land tapped, and cracked three Treasures for the surveil
(`judged-8537368e-2470-s1`). With it that window passes, and no other
position changes: 1360 of 1638. `TestLeftoverManaKeepsTheTreasures`
pins the window with the switch on and off. Its guard holds too: with
the lands untapped, the surveil is leftover again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-leftovertreasures`, decks lcc-ahoy-mateys, otc-grand-larceny, mono-red-aggro and mkc-blame-game, both seatings, rotated | 244000–244023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 244600–244603 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 2 / 1 / 9 split |
| the same deals without it (`--current heuristic-leftovertreasures`) | 244600–244603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise. A leftover activation that has
to crack a Treasure is rare: every head-to-head deal was won by the same
deck in both seatings. The change is kept because it removes a clearly
wrong decision with no regression in the suite or the games.
