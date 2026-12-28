# A block keeps an ultimate where it is (#9878, S75)

`Config.UltimateDelayNeedsDamage` (`attack_ultimate_block.go`). An attack at an
opponent's planeswalker one or two turns from its ultimate (`urgentWalkerAttack`,
#6897) was priced at the walker's attack value plus the walker's worth again, for
the ultimate the damage puts back. The second part was added whatever could block
the attacker. But a creature that blocks takes the damage, and the planeswalker
keeps its loyalty (CR 506.4, 510.1a), so the ultimate is no further off.

In the bot286 audit (24 four-seat games, seeds 28600000–011 and 28600100–111), 97
attacks carried the premium, and 28 of them were blocked. In seed 28600103,
rounds 11–14, a Beast went at Elspeth, Knight-Errant on 6, 7, 8 and 9 four turns
running, each time at about +7. Each time the Soldier her +1 makes chumped it,
and she went up anyway. `redirectToUltimate` moved a race or attrition attack from
a seat to its walker for the same reason, and a Zombie blocked that attack.

Now neither the premium nor the redirect is given when the walker's controller has
a creature free to block the attacker. That means one the bot's other attackers at
that seat don't already draw (`walkerBlockers`), or two for menace. They are still
given:

- when nothing there can block it;
- when the attack is a certain kill past every blocker (a trampler,
  `certainWalkerKill`, #9180);
- when what a trampler deals past the toughest free blocker still puts the
  ultimate back.

The attack itself is still priced as any walker attack is (`walkerAttack`): the
loyalty it takes, less the defender's best block. So it can still be sent where
the block costs the defender a creature. `BaselineConfig()` turns the
switch off, and `heuristic-without:UltimateDelayNeedsDamage` seats today's
heuristic without it.
