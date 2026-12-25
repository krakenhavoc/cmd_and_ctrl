# Lifelink blockers in a kill (#6727, S75)

Every check that asks whether a swing kills a seat (`lethalPush`, the
trim's `committedKill`, the kill search's `lethalCombat`, the finisher)
compared the damage past the seat's best blocks with its life. A
blocker with lifelink gains its controller the damage it deals, whatever
it blocks (CR 702.15b), so the seat's best defence always includes it.
With `Config.LifelinkBlocks` (on, `lifelink_blocks.go`), `unblockedPower`
and `lethalCombat` report the seat's net loss: the damage through, less
the combat damage (twice with double strike) of each untapped lifelink
creature of the seat that could block one of the attackers and is not
kept off by that attacker's protection. It only makes a kill rarer.
`BaselineConfig()` turns it off; `heuristic-nolifelinkblocks` seats
today's heuristic without it. The measurement is in
[the measurement](../bot-measurements/6727-lifelink-blockers-in-a-kill.md).
