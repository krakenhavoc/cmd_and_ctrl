# A chump gives way to a trade the life does not need (#7502, S75)

At 5 life a block that saves 5 is priced on the steep end of the life curve
plus `DesperateDamage`, so a creature chumped a 5/5 though another attacker
offered an even trade and the combat left the bot alive either way. With
`Config.BlockCalmTrade` (`block_calm_trade.go`), when the bot lives
through this combat without blocking, a chump that kills nothing is dropped under the same creature's kill of
another attacker if three things hold: the trade is worth more on the life
curve without the desperate rate, the bot still survives the attacking
player's next swing after the trade, and no other opponent's swing kills it
only after the trade. `BaselineConfig()` turns it off;
`heuristic-chumpovertrade` seats today's heuristic without it.
