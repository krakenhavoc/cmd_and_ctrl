# A hit that halves the bot's life (#6791, S75)

Shredder, Shadow Master's combat damage to a player makes that player
lose half their life, rounded up. In `judged-3b1af09b-2088-s1` the bot was
on 14 with a token copy of Shredder attacking it and Omnath, Locus of Rage
untapped: the hit takes 14 to 9 and then to 4, but the block read only
the 5 damage, called 9 survivable (above `BlockChumpLife`) and took it.
Such rows now declare `{fires: combat_damage_to_player, halves_life:
true}` (ADR 0241's amendment of 2026-12-21), and with
`Config.BlockHalvingHits` (on, `block_halving.go`) `decideBlock` counts,
after the combat's damage, each declared attacker that connects with the
blocks already made halving what is left, rounded up, one after another.
That loss is what the combat takes for the desperate test and the life
curve, and a block that stops such an attacker outright saves its
halving as well as its damage (a blocked trampler still connects, so its
halving is not saved). Omnath now blocks. `BaselineConfig()` turns it
off; `heuristic-nohalvinghits` seats today's heuristic without it.
