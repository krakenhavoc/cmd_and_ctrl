# A block counts the drain already on the board (#7639, S75)

`Config.BlockReadsDeathDrains` (on, `block_death_drains.go`). A combat was
desperate only by its own damage. At 13 facing 3 the bot spent its
second blocker on a gang kill and went to 10, and Bastion of Remembrance and Zulaport Cutthroat,
doubled by Teysa Karlov, drained the 10 on the next turn. With the switch
on, when the combat leaves more than `BlockChumpLife` but one creature
death on the board of the opponent with the biggest declared death drain
would not, that drain comes off the bot's life before blocks are priced, so
the combat is desperate. One death is counted, whatever the board holds. A
block that keeps a planeswalker keeps its own price.

`BaselineConfig()` turns it off.
**A blocker whose own death pays it back** (#7636, `block_own_death.go`),
two switches, both on. `Config.BlockOwnDeathTokens` is the bot's side of
the first one above: its own blocker with a dies row costs less by the
creature tokens the row declares, each at `TokenLossShare`, when they are
worth more than the flat card, and a clamped blocker draws once more per
`death_extra_triggers`. Under Teysa Karlov a clamped Wurmcoil Engine now
blocks a deathtouch 1/1 for four Wurms and four cards.
`Config.BlockCashesCards` lets a creature card chump before a lethal next
attack, as `BlockNextAttack` lets a spare token, when its dies row leaves
its loss no dearer than a token's of the same body: Common Crook (2/2, a
Treasure) does, a 4/4 with the same row stays home, and so does a
commander. `BaselineConfig()` turns both off; `heuristic-without:<Switch>`
seats today's heuristic without one.
