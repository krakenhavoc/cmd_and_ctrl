# A ward's life paid to stay alive (#7168, S75)

A ward that asks for life (Valgavoth, Harrower of Souls: "Ward—Pay 2
life") is a `confirm` whose accept branch costs that life, and
`costValue` prices life steeply near death, so below about ten life the
bot let the ward counter its own spell. In survive1's seed 153001
(round 10) m3c-tricky-terrain, on 9 life, cast Beast Within at an
attacking Valgavoth (9/9) with Pitiless Plunderer (1/4) beside it,
declined the 2 life and took 10. Paying left 7 life and 1 to take.

`Config.WardPaysToSurvive` (on, `ward_survive.go`): in an opponent's
combat, when the ward's source attacks the bot, the bot's own spell or
ability on the stack targets it and declares `remove`, the combat damage
coming at the bot kills it with that creature (`combatKills`, from
`attacker_save.go`) and does not without it after the life is paid, the
accept branch is worth `shieldLethalSave` over the decline. Before
blockers every attacker at the bot counts as unblocked, so it pays only
when it lives even blocking nothing. `BaselineConfig()` turns it off;
`heuristic-wardfloor` seats today's heuristic without it.

`Config.WardPaysForRemoval` (on, `ward_own_removal.go`, #7830) is the wider
case. When the ward's source is an opponent's permanent that the bot's own
spell or ability on the stack targets and declares `remove`, accepting is
worth 1 + the cost's price + what removing that permanent is worth
(`cardTargetValue`, read with `PriceStackDoom` off, since the removal on the
stack is the one the ward would counter). Declining stays 0.5, and the last
life is still refused. The cast had already read the ward as payable, so
before it one decision paid for the spell and the next threw it away. In
data68's seed 680408, lcc-explorers-of-the-deep at 6 life cast Commit at
Valgavoth and then declined the 2 life. In seed 680412,
m3c-graveyard-overdrive did the same with Infernal Grasp at 8.
`WardPaysToSurvive` is asked first. `BaselineConfig()` turns it off;
`heuristic-without:WardPaysForRemoval` seats today's heuristic without it.
