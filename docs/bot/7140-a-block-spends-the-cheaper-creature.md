# A block spends the cheaper creature (#7140, blocks2, S75)

Blocks are declared one at a time, each the best single move, so the
declaration as a whole could lose more than it needed to.

`Config.BlockSpendsCheapest` (on, `block_spend.go`) changes two things:

- **Which blockers die.** `losses` lets an attacker kill the most of its
  blockers' combat value its damage can, but a block is charged by card
  value (`blockerLoss`), which puts a commander first. Trostani (2/5, the
  commander) is worth less in combat than a 3/3 deathtouch Wurm token, so
  Trostani and the Wurm on The Lord of Pain (5/5 menace) read as losing
  the Wurm and beat the Wurm with a Soldier token. An attacker kills what
  costs the defender most: with the switch on, the knapsack picks by
  `blockerLoss`, so the Wurm and the Soldier take the Lord.
- **Who chumps.** A chump (its blockers die and the attacker lives) that
  another free creature could make is charged the damage its creatures
  would stop elsewhere and live through. That is the other unblocked
  attackers' power that a matching of the free creatures' surviving
  single blocks covers with them and leaves through without them, priced
  as the block's own saved damage, after it. At 17, Kessig Flamebreather
  (1/3) chumped Adeline, two 1/3s held two of three Human tokens and
  Veyran (2/2, the commander) traded with the third. Now Kessig's chump
  costs a Human's 2, Veyran's costs nothing (it lives through no block),
  and Veyran chumps Adeline while the three 1/3s hold the Humans. A lone
  blocker of a lethal attacker is not charged.

`BaselineConfig()` turns it off; `heuristic-blockspendsany` seats
today's heuristic without it.
