# The swing that kills goes before a sweep (#6724, S75)

In two games the heuristic lost to the pin, its all-in swing already
killed a seat and it cast a sweep in its first main phase instead: Wrath
of God with three attackers facing a seat at 4 and no blockers. A sweep
cast after combat does what it would have done before it. With
`Config.SweepAfterKill` (on, `sweep_after_kill.go`), in the first main
phase, when the swing kills a seat (the kill search's count) and the
bot's pick is a sweep after which the swing kills fewer seats (the
creatures it removes neither attack nor block), and whose kill line
kills no more, the bot plays its best land drop or goes to combat
instead. A sweep that leaves the kill as it is (Olivia's Wrath clearing
every blocker and sparing the Vampires, Austere Command's artifacts and
enchantments) is cast as before. `BaselineConfig()` turns it off;
`heuristic-sweepfirst` seats today's heuristic without it.
