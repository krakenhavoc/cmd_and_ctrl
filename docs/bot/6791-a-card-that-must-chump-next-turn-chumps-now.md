# A card that must chump next turn chumps now (#6791, S75)

With `Config.BlockChumpNow` (`block_next_attack.go`) and one opponent left,
a creature card chumps now when, kept home, it would face a swing that
leaves the bot at `BlockChumpLife` or less, and chumping now leaves more
life after both combats. At 40 against 27, Thieving Skydiver stops The
Ur-Dragon's 10 now rather than a 4/4 next turn
(`judged-ff7f3bc2-1933-s3`). A commander, and a creature the bot's own next
attack needs for the kill, stay home. `BaselineConfig()` turns it off;
`heuristic-chumpnextturn` seats today's heuristic without it.
