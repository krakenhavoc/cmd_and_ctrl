# A trigger's target at low life (#7500, S75)

At 2 life with no fliers, the bot's tap-and-stun trigger went to Vein Ripper,
the biggest body. Paying its ward (sacrifice a creature) set off its own drain
for 2, and the next opponent's 3/4 flier was the attack to stop. With
`Config.LowLifePicks` (`low_life_picks.go`), at `Weights.DangerLife` or less,
a target of the bot's own trigger whose ward is paid by sacrificing a creature
costs the life the opponents' declared "a creature dies" drains then take, and
`LethalBonus` when that is all the bot has. A trigger that stuns or destroys
gains `LethalBonus` at a creature without which the first lethal attack to
come, in turn order, no longer kills. `BaselineConfig()` turns it off;
`heuristic-lowlifepickblind` seats today's heuristic without it.
