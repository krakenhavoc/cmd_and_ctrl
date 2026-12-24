# Plays from hand wait for the main phase too (#6700, S75)

`Config.WaitForMainFromHand` (`waitmain_hand.go`, see [bot.md](../bot.md))
extends the owner's `WaitForMain` gate to a cast another permanent gives
instant speed, and to cycling and channel. `judged-5484c787-1416-s0`
(Thelonite Hermit in the upkeep under Kianne, +1.59) and
`judged-0c5ca041-443-s3` (Shark Typhoon cycled for X=3 in the draw step,
+2.30) pass and leave `known-misses.txt`. `waitmain_hand_test.go` holds
both windows and the plays that are not held: a miracle cast, a free cast,
an upkeep-only activation, a channel at a draw punisher in the upkeep, an
opponent's spell to answer, and an added upkeep with no main phase left.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:WaitForMainFromHand` on two tables with flash granters or cycling (azorius-counters, dsc-jump-scare, otc-quick-draw, mkc-deep-clue-sea; azorius-counters, lcc-explorers-of-the-deep, blc-family-matters, otc-desert-bloom), both seatings, rotated, lockstep | 7670000–7670015, 7670100–7670115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --seeds 8` against the pin, develop `30d304d08` then the branch | 7671000–7671007 | 48 | 32 / 48 on both, 66.7% (52.5–78.3); all 48 games the same winner, 47 on the same turn |

The suite is 2054 of 2502 (develop 2052, pin 750), no new miss. The games
cannot tell it from noise: few decks grant flash or cycle at instant speed.
