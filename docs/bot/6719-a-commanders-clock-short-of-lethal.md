# A commander's clock, short of lethal (#6719, S75)

Owner decision, 2026-12-22. #2679's cap prices an opposing commander's
removal at its tax and one turn of its body, because it comes back, and
#6660 lifted the cap only when the next hit was the bot's 21st point (CR
903.10a). With `Config.PriceCommanderClock` (`commander_clock.go`) the part
of the price above the cap counts in the share 1/N, N being the hits left:
half at two, a third at three, nothing beyond, and nothing until the
commander has hit the bot once. An attachment on a clocked commander with
shroud or hexproof adds a quarter of the commander's value to its own
removal price. `BaselineConfig()` turns it off; `heuristic-clockflat` seats
today's heuristic without it.
