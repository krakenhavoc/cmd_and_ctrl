# An undeclared bullet's player pick on a value row (#7421, S75)

`Config.UndeclaredModePicks` (on, `mode_player_pick.go`). Survivor's Med
Kit's row is declared `value`, and none of its three bullets declares
what it does. RadAway ("Target player loses all rad counters. Sacrifice
this artifact.") picks a player, and `targetsValue` prices any player pick
as damage at that player, so with no rad counter anywhere the bot
sacrificed the Med Kit at the leader (+2.30) over Stimpak's draw (+0.50)
(`judged-58d72452-925-s2`). On a modal row declared `value`, a pick of
another player by a bullet that declares nothing is now priced at
nothing, and such a bullet whose words sacrifice its own source
("Sacrifice this artifact.") pays for the source as a row with that cost
does. A pick of the bot itself keeps its penalty, a declared bullet or a
row entry keeps its own price, and a row with no purpose is not read.
`heuristic-modepickdamage` seats today's heuristic without the rule.
