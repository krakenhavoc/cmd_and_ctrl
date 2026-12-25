# Damage that kills a commander planeswalker (#7296, S75)

`Config.DamageKillsWalker` (`target_purpose.go`'s `damageCardValue`).
Damage that takes an opponent's planeswalker's last loyalty was priced
like a commander creature's removal, capped at what the commander's
return leaves (#2679: two commander taxes and a swing). Lord Windgrace on
1 loyalty was worth less than the Walking Ballista whose last counter
would ping it, so the bot passed, and Windgrace went to 3. A walker
comes back only by a recast, with none of the activations it would have
made, so the kill is now worth the whole walker. Damage that does not
kill keeps the share of loyalty it takes.

`BaselineConfig()` turns it off; `heuristic-walkerkillnet` seats today's
heuristic without it.
