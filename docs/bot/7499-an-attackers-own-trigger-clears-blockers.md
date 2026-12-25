# An attacker's own trigger clears blockers (#7499, S75)

Scalding Salamander's attack trigger deals 1 damage to each creature without
flying the defending player controls, before blocks. The attack price read the
blockers as they stood. With `Config.AttackCountsOwnSweep`
(`attack_sweep.go`) the creatures the attackers' declared sweeps kill at a
seat (a `self_attacks` row whose sweep has `defending_player`, less
`spares_keyword`) do not block, and the ones the new attackers kill are worth
what a blocker that dies is worth. The one-attacker price and the wide swing
read it; the lethal push does not. `BaselineConfig()` turns it off;
`heuristic-attackersweepblind` seats today's heuristic without it.
