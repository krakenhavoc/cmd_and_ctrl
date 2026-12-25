# Which sets it compares

A plan holds only casts whose sole costs are mana and the card itself
(§1). A cast with a sacrifice, a discard or another extra cost still
competes, but on its own. One exception is a land swap that nets a land
(Harrow), described under held instants below. Each card contributes at
most one of its cast moves. The candidates are the `PlanMaxCards` (10)
cards whose best single cast is priced highest, so the bot searches at
most 1,024 sets. It skips any set its mana cannot pay for.

A set is worth the sum of its spells' prices, with the ramp premium
shared (§3). Two rocks cast in one turn do not each claim the whole
mana deficit. The bot takes the most valuable set it can pay for, and a
smaller set wins a tie. It follows the plan only when the plan has two
or more spells, is worth more than the best single move, and clears the
window's bar (`PassThreshold`, or `LeftoverThreshold` in a leftover
window). Otherwise it makes the single move it would have made anyway.

The commander tax is part of the cast's mana (§6). So a commander
recast for {2} or {4} more competes with whatever else that mana could
buy. In the review game that showed the problem, Oracle of Mul Daya and
Harmonize beat recasting Tatyova with tax at 8 and at 9 mana.
