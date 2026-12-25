# Removal before an equip gives its target shroud (#7341, S75)

`Config.RemovalBeforeShroud` (`shroud_window.go`). An instant-speed move
aimed at an opponent's creature clears `PassThreshold`, not
`InstantThreshold`, when an opponent's equip on the stack is attaching an
Equipment that grants shroud or hexproof (Lightning Greaves, Swiftfoot
Boots) to that creature. The instant bar is higher because the same
removal is usually on offer later; once the equip resolves it is not
(CR 702.18a, 702.11b). The move's own price still has to clear the pass
bar, so a removal the bot prices at a loss is not cast.

In #3615 judged33 (`judged-bff0022b-2888-s1`) an opponent cast Atraxa,
Praetors' Voice and equipped Greaves to it. Go for the Throat at Atraxa
priced 0.40 after Teval's life charge, under the 1.50 bar, and the bot
passed; Atraxa had shroud from then on. With the switch the bot casts Go
for the Throat in response. `BaselineConfig()` turns it off, and
`heuristic-noshroudwindow` seats today's heuristic without it.
