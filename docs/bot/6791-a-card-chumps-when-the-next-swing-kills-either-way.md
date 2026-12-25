# A card chumps when the next swing kills either way (#6791, S75)

Owner decision, 2026-12-22. `Config.BlockNextAttack` lets spare tokens
chump when the next attack would kill; a creature card stayed home. With
`Config.BlockDeadEitherWay` (`block_next_attack.go`) a card chumps too when
the last opponent's next swing kills whether it chumps now or not: the card
is then worth nothing and the life is the resource. Only with one opponent
left, since with more the next swing may go elsewhere. `BaselineConfig()`
turns it off; `heuristic-lostkeepscards` seats today's heuristic without it.

**A body that can't block a flier does not stop one (#6791).** The count
above lets each of the bot's creatures stop any one attacker, so eight
Squirrels "held" a swing of fliers and the only flier stayed home. With
`Config.BlockEvasiveSwing` (`block_evasive_swing.go`) a creature card also
chumps when, kept home, it would not save the bot: the last opponent's next
swing, with each of the bot's creatures stopping only what it can block,
kills at the life this combat leaves. A creature the bot's own next attack
needs for the kill stays home. It does nothing with `BlockDeadEitherWay`
off. `BaselineConfig()` turns it off;
`heuristic-without:BlockEvasiveSwing` seats today's heuristic without it.

**A spare token chumps a three-hit clock (#6791).** Above `BlockChumpLife`
and outside the next attack, saved damage is priced at `Weights.Life`, 0.12
a point, so nine damage was worth less than a 1/2 Plant. With
`Config.BlockSpareToken` (`block_spare_token.go`) a block by creature tokens
prices the damage it saves at half `DesperateDamage` a point when that
attacker's hit alone kills in three, by life or by commander damage, the bot
keeps another free token able to block it for each attacker, and the bot's
next attack does not need the token for the kill. `BaselineConfig()` turns
it off; `heuristic-without:BlockSpareToken` seats today's heuristic without
it.
