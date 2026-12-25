# A draw punisher that kills next turn (#7633, S75)

At 4 life, with four cards to draw before its next main phase, the bot aimed
removal at a Bird token and left Scrawling Crawler, which costs it 1 life a
card. `PriceDrawPunishers` charges only the draws the bot chooses. With
`Config.PriceLethalDrawPunisher` (`draw_punisher_lethal.go`) an opposing
permanent with a declared `drawer_loses_life` is priced by how many turns of
the library clock (`library_clock.go`, rounded up) take the bot's life through
all such permanents its opponents control. At one turn it has the floor of a
token engine that kills next turn, 1.5 times `LethalClockFloor`, and instant
removal at it is not held. At two or three turns the floor counts in the share
1/N. `BaselineConfig()` turns it off;
`heuristic-without:PriceLethalDrawPunisher` seats today's heuristic without
it.
