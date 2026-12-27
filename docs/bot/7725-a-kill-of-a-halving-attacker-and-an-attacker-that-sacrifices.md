# A kill of a halving attacker, and an attacker that sacrifices instead (#7725, #7727, S75)

`Config.BlockKillsHalvers` (`block_halvers.go`, #7725). A declared
halving hit (`combat_damage_to_player` with `halves_life`: Shredder,
Shadow Master) now counts in the attacker's yield, as a removal target's
rows do (`opposing_yield.go`): each firing is half its controller's
opponents' mean life, rounded up, at `DamageToOpponent` a point. A block's
kill is charged the cards its controller's clamps attached to the attacker
draw as it dies (Skullclamp's two, `clampRows`, `Weights.Hand` each). On
`judged-fbaba31b-1270-s1` the two cards outweigh the halvings the kill
stops less the card traded at 30, so the window stays a known miss with
its label questioned. `heuristic-without:BlockKillsHalvers` seats today's
heuristic without it.

`Config.BlockReadsDamageSacrifices` (`damage_sacrifices.go`, #7727).
Dralnu, Lich Lord declares `damage_sacrifices_permanents` ("if damage would
be dealt to it, sacrifice that many permanents instead"). A block kills
nothing of such an attacker, and the damage its blockers would deal it is
worth its controller's cheapest permanents, one a point, credited in
`blockLossValue`; so Frenzied Devils join Deathbloom Ritualist's block for
six sacrifices instead of three (`judged-fe0de35c-1867-s3`, its view
stamped). `heuristic-without:BlockReadsDamageSacrifices` seats today's
heuristic without it.

The charge also reaches the attack: the race reads what the defender's blocks are
worth to it the same way. On `judged-b21546e3-2424-s2` the bot's Evolution Sage
wears its Skullclamp, so an Ape token that trades for it hands the bot two cards.
The Sage attacks Lord Windgrace, as judged.
[Measurement](../bot-measurements/7750-incoming-amplifiers.md).
