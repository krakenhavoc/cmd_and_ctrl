# A token maker that kills next turn (#6719, S75)

At 6 life, Krenko beside Purphoros and Witty Roastmaster is four Goblins and
12 damage next turn, and Krenko was priced as a 3/3. With
`Config.PriceLethalTokenEngine` (`token_engine_lethal.go`) an opposing
permanent whose `{T}` row, with no other cost, makes enough creature tokens
for its controller's declared `creature_enter_payoff` damage to reach the
bot's life is priced at 1.5 times `LethalClockFloor` or more, and instant
removal at it is not held. `BaselineConfig()` turns it off;
`heuristic-tokenengineflat` seats today's heuristic without it.
