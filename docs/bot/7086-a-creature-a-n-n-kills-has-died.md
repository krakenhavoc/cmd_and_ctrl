# A creature a -N/-N kills has died (#7086, S75)

With `Config.ShrinksAreDeaths` (on, `killedPicks` in `kill_drains.go`), a
pick whose declared -N/-N until end of turn kills an opposing creature is
one of those kills. Before, no pick with a pump was, so a -5/-5 on
Wurmcoil Engine was priced as if it left nothing, and one into Blood
Artist's drains as if it cost nothing. It dies when the shrink takes its
toughness (counters included) to 0 or less, which indestructible does not
stop (CR 704.5f), or down to the damage already marked on it, which
indestructible does stop (CR 704.5g, 702.12b). Several shrinks of one
creature add up (`StackShrinkPicks`), and a creature several picks kill is
charged once, since it dies once. A kill of an unblocked attacker gets
`CreditAttackerRemoval`'s credit too. A benefit is never a kill, nor is a
shrink with no declared amount (a -X/-X), nor one of the bot's own
creatures. `BaselineConfig()` turns it off; `heuristic-noshrinkdeaths`
seats today's heuristic without it.
