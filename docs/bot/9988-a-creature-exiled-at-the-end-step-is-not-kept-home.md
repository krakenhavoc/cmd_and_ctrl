# A creature exiled at the end step isn't kept home to block (#9988, S75)

In look24's seed 2424000 (curated table 1, round 8) mono-red-aggro was on 3 life.
It unearthed Molten Gatekeeper for "its attack this turn and its enters effect",
then passed in declare attackers, and the hasty 2/3 never attacked. The attack
reserve (`keepHome`, `reserveBodies`) and `keepValue` counted it as a blocker at
home for the crack-back. But unearth's delayed trigger exiles it at the end
step, and the view says so (`delayed_triggers[].removes`, #7865). So it blocks
nothing, and its attack costs nothing.

With `Config.HomeSkipsLeaving` (`leaving_home.go`), `leavesHome`
(`goad_crack.go`) also reports a creature of the bot's that a waiting delayed
trigger removes this turn (`leavingHow`, `host_leaves.go`), just as it reports
one that owes an attack or goes back to its owner first. `homeBlockers` leaves it
out, so the reserve, the crack-back and `keepValue` don't count it. Only the
battlefield and the delayed triggers are read, and every seat sees both.
`BaselineConfig()` turns it off, and `heuristic-without:HomeSkipsLeaving` seats
today's heuristic without it in the arena.

## Measurement

On develop `5e18f9b42` (roll-up 149).

| check | result |
|---|---|
| head to head against `heuristic-without:HomeSkipsLeaving`, curated table 1 (mono-red-aggro holds Molten Gatekeeper), seeds 2427000–2427031, both seatings | 64 games, 32 / 64, 50.0% (38.1–61.9%), Elo +0; pairs 0 / 0 / 32 split, 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0%): the same 24 games, winners and turns, as develop |
| strength suite | 2809 / 2999 on both, 0 new misses |
