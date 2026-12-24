# The attack reserve yields to a survivable crack-back (#7284, S75)

Below `ReserveLife` (25) the bot kept its last body home before any price
was read. `Config.ReserveYieldsToCrackBack` (`attack_reserve.go`) lets that
body attack while the bot would live through every opponent swinging
everything at it before it untaps, with nothing at home and half again the
damage. The attack still pays its `keepValue` and has to beat passing.
`heuristic-without:ReserveYieldsToCrackBack` seats the switch off.

**The owner may overrule this.** The issue asked whether the reserve should
yield above some life total or `keepValue` get steeper at low life. This is
neither: what the opponents' boards can do decides, so there is no life
number to tune.

| window | life | power on the opponents' boards | before | now |
|---|---:|---:|---|---|
| `judged-d2b2ab61-871-s1` (Shredder, Shadow Master) | 17 | 9 (13.5 with the margin) | Pass priority | attacks heuristic2, +3.72 after a −0.12 crack-back charge |
| `judged-61af93ae-1230-s3` (Kynaios and Tiro) | 8 | 10 | Pass priority | Pass priority |

## The margin

Half again was read off 199 of a seat's own attack steps below 25 life, in
decision logs of 38 earlier practice games (some of them reruns of the same
deals; repeated rows dropped). Each row compares the
power on the opponents' boards with what happened before that seat's next
turn. In those games the reserve was on, so this shows how far a crack-back
outruns the board, not what the new attacks lead to.

| the opponents' boards | attack steps | died before the next turn | lost more life than the boards showed |
|---|---:|---:|---:|
| could kill the bot | 136 | at least 36 | 0 |
| could not, but could with half again | 19 | 3 | 3 |
| could not, even with half again | 44 | 1 (from 21 life with no opposing power on board) | 4 |

Two of the three deaths in the middle row, and the one in the last, are read
from the game's end: the seat lost the game on that turn cycle. The first
row's such cases were not checked, so its count is a floor.

## The games

The 18 tables, seeds and the rule to ship on (at least 48%, and no worse
than 2:1 against in the deals won from both seatings) were fixed before the
first game. Lockstep, rotated, both seatings, turn budget 60.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ReserveYieldsToCrackBack`, 18 tables of 4 deals | 7284000 + 100 per table, 4 each | 144 | 72 / 144, 50.0% (41.9–58.1), Elo +0; pairs 0 / 0 / 72 split |

**The games say little.** In 70 of the 72 deals the two seatings ended on
the same turn with the same deck winning, so the switch most likely changed
nothing that mattered. In the other two (7285300, 7285600) the same deck won
one turn sooner with the switch on. Replaying the 6814 logged attack
windows below 25 life with the switch on and off changed one choice (at 17
life against 8 power, Shimmer Myr attacks a seat with no creatures). So the games rule out
a large loss from a switch that fires often, and cannot measure whether the
rare attack it adds is worth it.

Strength suite: 2169 of 2635 against 2168 with the switch off (pin 787).
Shredder's window is the only one of the 2635 whose choice changes, and a
margin of 1 or 1.25 gives the same result; at 2 Shredder stays home.

The tables:

1. otc-most-wanted, dimir-ninjas, boros-voltron, mono-white-weenie
2. mardu-vampires, selesnya-tokens, mkc-deadly-disguise, gruul-counters
3. to 5. the three curated strength tables
6. and 7. the two wide tables
8. to 13. the six precon tables
14. dimir-ninjas, mono-green-stompy, lcc-blood-rites, blc-peace-offering
15. boros-voltron, lcc-ahoy-mateys, mono-red-aggro, blc-animated-army
16. mardu-vampires, mono-white-weenie, lcc-veloci-ramp-tor, gruul-counters
17. dsc-miracle-worker, boros-voltron, otc-desert-bloom, mono-blue-artifacts
18. selesnya-tokens, mono-red-aggro, mkc-blame-game, orzhov-aristocrats

## What it does not see

The board is read as it stands: a haste creature, an uncrewed Vehicle, a
drain or the tokens an attack trigger makes are only in the margin. The
smaller the boards, the smaller the margin, so at very low life against a
single 1/1 the reserve yields and `keepValue` alone decides.
