# A wipe at low life that stops the next lethal attack (#8077, S75)

At 1 life against a 7/5 Demon that had hit it the turn before, the bot cast
its commander over Austere Command's two creature modes, which killed the
Demon (seed 8800306, round 9). A sweep is priced by the board it takes, less
the wipe reserve, and that price does not say the creatures it takes are the
ones about to kill the bot. With `Config.SweepStopsNextKill`
(`sweep_stops_kill.go`), at `Weights.DangerLife` or less, a cast sweep gains
`LethalBonus` when the creatures it removes whole make the first lethal attack
to come, in turn order, no longer lethal. This is #7500's `stopsNextKill`
check. The bot's own creatures that the sweep takes don't count as blockers.
A partial sweep, a creature its controller saves for free and an
attacking-creatures sweep don't count. `heuristic-without:SweepStopsNextKill`
seats today's heuristic without it. See
[the measurement](../bot-measurements/8077-a-wipe-that-stops-the-next-kill.md).
