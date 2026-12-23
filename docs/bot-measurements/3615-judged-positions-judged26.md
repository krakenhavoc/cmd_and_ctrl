# Judged positions, judged26 (#3615, S75)

judged24's method on develop `4c0cc390d` (roll-up 33) plus the queued
`feat/bot-r11-judged23-1`, `feat/bot-r11-judged24-1` and
`feat/bot-r11-judged24-2`. 240 all-heuristic four-seat games on 20 new
lineups shaped like judged24's (ten of two curated or wide decks and two
precons from different sets, five of three and one, five of one and
three), drawn with Python's `random.Random(260000)` and checked against
every lineup listed on #3615. Table *t* (1–20) played 12 games at seeds
260000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace
0`, turn budget 60, escalated decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face and its art-series rows dropped). These seeds miss
judged24's (240000 + …) and judged25's (262000 + 100·*t* + …, *t* ≥ 1).
0 stalls, 0 draws, median game 12 rounds.

The sample is judged24's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number`), ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 5
target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice
and, on odd tables, 1 land drop (each table sampled with
`random.Random(260022 + t)`). That is 330 windows, 293 from seats that
lost. Target windows are the bot's own pick prompts (a target, a search,
a reveal, a discard, a sacrifice); choice windows are the other prompts
(a may, a mode, a pay-unless), with trigger orders and commander returns
left out. Ten blind passes judged the sheets, two tables each. A sheet
is the board, the hand, graveyards, the stack, the pending choice,
commander damage, the last 30 log lines, the oracle text of every card
in view and the moves without mana taps. The 32 clear windows the bot
got wrong were re-derived by a second review with the bot's move shown
and the log of the rest of the turn: 22 kept, 6 arguable, 4 where the
judge was wrong (two because the bot made the same play a moment later:
Prismatic Vista after Birds of Paradise, and a Mind Stone draw that
found the Purphoros trigger that won the turn). `suite run` reproduced
the in-game pick on 328 of the 330 windows. The two it does not
(`judged-d8c5f62a-1042-s1`, `judged-8094ff85-2010-s1`) are not misses.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged24 misses | judged23 misses | judged22 misses | judged21 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (12, 2) | 34 (85%, 71–93) | 6 (15%) | 31 (78%) | 10% | 2% | 8% | 15% |
| activate | 60 (11, 6) | 54 (90%, 80–95) | 6 (10%) | 45 (75%) | 5% | 3% | 22% | 8% |
| target | 100 (32, 16) | 95 (95%, 89–98) | 5 (5%) | 80 (80%) | 13% | 20% | 8% | 8% |
| block | 40 (15, 7) | 38 (95%, 83–99) | 2 (5%) | 35 (88%) | 8% | 10% | 0% | 5% |
| attack | 40 (22, 0) | 39 (98%, 87–100) | 1 (2%) | 27 (68%) | 2% | 10% | 5% | 10% |
| pass / hold | 20 (6, 1) | 18 (90%, 70–97) | 2 (10%) | 12 (60%) | 5% | 5% | 5% | 5% |
| choice | 20 (5, 3) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) | 0% | 0% | 0% | 0% |
| land | 10 (2, 0) | 10 (100%, 72–100) | 0 (0%) | 8 (80%) | 10% | 10% | 0% | 10% |
| **all** | **330 (105, 35)** | **308 (93%, 90–96)** | **22 (6.7%, 4–10)** | **258 (78%)** | 7.9% (5–11) | 10.0% (7–14) | 8.2% (6–12) | 8.2% (6–12) |

The arguable count holds the 99 windows the blind passes called
arguable and the 6 clear ones the review set aside. The overall rate,
6.7% (4–10), is the lowest judged rate so far, but its interval
overlaps every round's since judged20, so it cannot be told from them. Target picks fell again
(13% to 5%). Cast and activate are the highest kinds (15% and 10%, both
inside earlier rounds' ranges). 21 of the 22 misses are shared with the
pin, which agrees on 78% of windows (judged24 78%), so today's lead is 50
windows. Two misses are new classes, fixed below: #7264 (a payment that
sacrifices its own target) and #7265 (a spare-rock test that caps the
hand's want). The other misses are windows on #6655, #6699, #6700,
#6719 (2), #6765, #6770, #7040, #7139, #7146, #7150 (2) and #7253, and
seven single windows on #3615.

**In the suite.** 62 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 22 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 32 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1700 positions: on the base,
today's heuristic passes 1405 and the pin 572.

## A payment does not sacrifice its own target (#7264)

`Config.PaymentKeepsTarget` (`payment_target.go`) prices below the pass a
cast or activation whose every target is the bot's own creature that
makes mana by sacrificing itself (an Eldrazi Spawn), when only those
targets can pay its mana. It also charges a payment that must crack such
a creature for that creature: its sacrifice loss, or the cards a
Skullclamp of the bot's would draw from it, whichever is more. Off, as
the arena's `heuristic-paysfromtarget`, the bot equipped Skullclamp
({1}) to its only Eldrazi Spawn with every land tapped
(`judged-b1a7f030-1590-s2`). It paid by sacrificing the Spawn, and the
equip was countered for want of a target. With the target check alone it
equipped Omo, Queen of Vesuva instead, still cracking the Spawn, at
+0.90. With both checks it passes, and that window leaves
`known-misses.txt`; no other position changes: 1406 of 1700. `TestAPaymentDoesNotSacrificeItsTarget`
pins the window with the switch on and off, and its guard: with a land
untapped, the clamp goes onto the Spawn for the draws.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-paysfromtarget`, two tables of Skullclamp and Eldrazi Spawn precons (m3c-eldrazi-incursion, m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-creative-energy; dsc-death-toll, dsc-endless-punishment, blc-animated-army, lcc-veloci-ramp-tor), both seatings, rotated | 266000–266011, 266100–266111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables curated` against the pin, with the change | 266600–266603 | 24 | 13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 3 / 2 / 7 split |
| the same deals without it (`--current heuristic-paysfromtarget`) | 266600–266603 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 2 / 2 / 8 split; 23 of 24 games the same winner on the same turn |

The games cannot tell the fix from noise. A move paid only by
sacrificing its own target is rare, and every head-to-head deal was won
by the same deck in both seatings. The change is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

## A spare rock counts the hand's dearest card (#7265)

`Config.SpareRockFullWant` (`spare_rock_want.go`) has `spareManaSource`
(#5085) read the dearest card in the bot's hand or command zone at its
full cost, its commander tax included, instead of `manaWant`, which caps
that cost at `RampWantCap` (7). Off, as the arena's
`heuristic-sparerockcapped`, the bot had seven lands, a tapped
Commander's Sphere and Zacama, Primal Calamity (9) in hand, and it
cashed the Sphere in for a card (`judged-ee83a4e5-1404-s2`): seven lands
covered the capped want, so the Sphere was spare. With it that window
passes, and so do two earlier #7149 windows held up by an 11-mana
Worldspine Wurm (`judged-0f65ed8f-500-s0`, a Mind Stone draw, and
`judged-317cc054-1037-s0`, a Sphere draw). All three leave
`known-misses.txt`, and no other position changes: 1409 of 1700.
`TestASpareRockCountsTheDearestCard` pins the window with the switch on
and off, and its guard: with Zacama gone and Pantlaza's tax cleared, the
Sphere is spare again.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sparerockcapped`, two tables of decks with mana rocks and big spells (lcc-veloci-ramp-tor, dsc-death-toll, wubrg-dragons, simic-ramp; dsc-jump-scare, m3c-eldrazi-incursion, atraxa-superfriends, lcc-explorers-of-the-deep), both seatings, rotated | 267000–267011, 267100–267111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 1 / 1 / 22 split |
| `boteval strength --tables curated` against the pin, with the change | 267600–267603 | 24 | 19 / 5, 79.2% (59.5–90.8), Elo +232; pairs 7 / 0 / 5 split |
| the same deals without it (`--current heuristic-sparerockcapped`) | 267600–267603 | 24 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the two deals one policy won
in both seatings split one each way. The change is kept because it
removes a clearly wrong decision, and two more known misses, with no
regression in the suite or the games.
