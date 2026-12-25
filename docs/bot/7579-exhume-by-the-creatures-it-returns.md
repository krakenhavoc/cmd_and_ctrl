# Exhume by the creatures it returns (#7579, S75)

Exhume names no target, so nothing said it reanimates and it was priced by
its mana value: held with a big creature of the bot's to return, and left in
the graveyard by a return to hand. Exhume and Crypt Champion now declare
`each_player_reanimates` (Crypt Champion with a mana value limit of 3). With
`Config.PriceEachPlayerReanimation` (`each_reanimates.go`) the return is the
change in `ScoreEval` with each seat's best creature card back on its board,
and a pick that returns one of the bot's graveyard cards to its hand prices
Exhume by the same. `BaselineConfig()` turns it off;
`heuristic-without:PriceEachPlayerReanimation` seats today's heuristic
without it. A targeted reanimation spell (Zombify) in the graveyard is still
priced by its mana value there.
