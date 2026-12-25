# An attack trigger with a condition or a counted amount (#7638, S75)

`Config.AttackRowConditions` (`attack_row_conditions.go`) reads the bot's
"whenever you attack a player" rows (`fires: you_attack_player`) and the power
an attacker needs to fire a row (`attacker_min_power`). The attacker that is the
first to meet the condition is paid for one firing, so Bitter Work's card goes
to the first 4-power creature at each player, and an attack at a planeswalker
earns none. The permanent's cast, and an opponent's removal, price such a row as
a `you_attack` row, once a combat, when its controller has a creature that meets
the condition. Its draws count toward decking (`attack_deck_out.go`). The wide
swing, the race and the attrition plan don't count these rows.

`Config.AttackCountedDamage` (`attack_counted_damage.go`) reads the damage an
attacker's own trigger deals to each opponent when its power
(`damage_each_opponent_power`: Giggling Skitterspike) or a count of permanents
(`damage_each_opponent_per_type`: Dáin of the Ancient Halls) sets it: in the
one-attacker price and in the kill checks. Skitterspike's row says only that it
fires on its attack; nothing reads its block or becomes-target firings.
`BaselineConfig()` turns both off;
`heuristic-without:AttackRowConditions+AttackCountedDamage` seats today's
heuristic without them.
