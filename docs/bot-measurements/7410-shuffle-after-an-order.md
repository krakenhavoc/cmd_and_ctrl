# The shuffle after an order (#7410)

`Config.KeepOrderedTop` (`ordered_top_shuffle.go`) answers the
"may shuffle" after Portent, Natural Selection, Ponder, Omen and Pondering
Mage, which now carries `accept_shuffles_ordered_top`: the bot shuffles only
when a random card of that library beats the order it set (see
[bot.md](../bot.md)). Off, as the arena's `heuristic-without:KeepOrderedTop`, it always
shuffles. `TestPortentKeepsTheWeakCardItLeftOnTop` plays
`judged-5fa5fa11-1449-s2` on to the shuffle question with the switch on and
off; `TestPonderKeepsAGoodTopAndShufflesThreePoorCards` pins its own
library both ways, and `TestHeuristicKeepsAGoodOrderOnTheRealCards` plays
all five cards through the engine. The strength suite can't hold the
window: a position is one decision, and the bot remembers the order from
the decision before. The suite is unchanged, 2052 of 2502 on and off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:KeepOrderedTop`: lcc-veloci-ramp-tor, dsc-jump-scare, blc-peace-offering, simic-ramp | 7410000–7410007 | 16 | 8 / 8, 50.0% (28.0–72.0); pairs 0 / 0 / 8 split |
| the same: azorius-counters, m3c-creative-energy, otc-quick-draw, gruul-counters | 7410100–7410107 | 16 | 8 / 8, 50.0% (28.0–72.0); pairs 0 / 0 / 8 split |
| all-heuristic with decision logs: azorius-counters, m3c-creative-energy, otc-quick-draw, dsc-jump-scare | 7410200–7410209 | 10 | the question came up 14 times: 5 of 5 Portent orders kept, 2 of 9 Ponder orders kept |

The games can't tell the switch from noise: every pair split. It is kept
because it removes a clearly wrong answer, Portent's order shuffled away.
In those logged games Ponder kept few orders because its `look_at_top`
prompt was still unpriced (#7494): the bot left a Mountain on top of
Angrath's Marauders, then shuffled both away. The shuffle was right for the
top it was given. With #7494 merged, the same ten seeds asked the question
nine times: 3 of 3 Portent orders kept, and 3 of 6 Ponder orders. The games
play out differently, so the counts are not paired.
