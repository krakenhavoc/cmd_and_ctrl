# Replaying a heuristic gate seed (#1409)

`TestFourHeuristicBotsPlayToAWinner`, `TestTwoHeuristicBotsPlayToAWinner`
and `TestHeuristicBeatsRandomHeadToHead` run their seats on one
goroutine, in seat order: each seat's ordinary act-loop (the runner's
own `step`, reached through `aiseat.NewStepped` / `Runner.Step` since
#1503 — `lockstep_export_test.go` keeps #1409's names as one-line
delegations), round after round. A seed is then a whole game rather than a deal, and a
red night replays move for move. The soak (`TestRandomBotSoak`) keeps
one goroutine per seat on purpose: it tests concurrent liveness, and the
races lockstep removes are exactly what it exists to find (discussion
#1390). `AISEAT_HEURISTIC_SCHEDULE=concurrent` plays the gate the old
way, for comparing the two.

The arena (`boteval arena`) starts one goroutine per seat by default,
so its `--seed` fixes the deals and the policies' randomness but not the
interleaving. `boteval arena --lockstep` plays the gate's schedule, so a
seed is a whole game there too (#1503; see "Lockstep runs" above).
