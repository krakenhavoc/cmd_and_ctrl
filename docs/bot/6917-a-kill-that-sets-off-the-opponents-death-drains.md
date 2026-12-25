# A kill that sets off the opponents' death drains (#6917, S75)

#6712's price, for one death. With `Config.PriceKillDrains` (on,
`kill_drains.go`), a pick that kills an opposing creature (a removal pick
with no damage entry or one whose only entry is the token its controller
gets back, declared damage that is lethal, a fight it wins, a trigger's
ping) pays `LifeCostValue` of what the opponents' declared death drains
take from the bot when it dies: each death_payoff row that sees the death
(its controller's creature, or any creature's for Blood Artist and
Falkenrath Noble) adds its each-opponent loss and damage, and its target
drain when the bot is the opponent closest to dead, times one plus that
controller's `death_extra_triggers`; the victim's own `self_dies` drain
(Kokusho) counts too. A loss that is the bot's life refuses the pick.
Swords to Plowshares' life and Path to Exile's land mark an exile, which
is no death. Before this, Niv-Mizzet, Parun pinged creatures into
Falkenrath Noble under Teysa Karlov until the bot was dead (lost game
C 13011 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nokilldrains` seats today's heuristic without it.
