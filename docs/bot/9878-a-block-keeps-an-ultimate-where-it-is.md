# A block keeps an ultimate where it is (#9878, S75)

`Config.UltimateDelayNeedsDamage` (`attack_ultimate_block.go`). An attack at an
opponent's planeswalker one or two turns from its ultimate (`urgentWalkerAttack`,
#6897) was priced at the walker's attack value plus the walker's worth again, for
the ultimate the damage puts back. The second part was added whatever could block
the attacker. But a creature that blocks takes the damage, and the planeswalker
keeps its loyalty: a blocked creature assigns its combat damage to the creatures
blocking it (CR 510.1c). So the ultimate is no further off.

In the bot286 audit (24 four-seat games, seeds 28600000–011 and 28600100–111), 97
attacks carried the premium, and 28 of them were blocked. In seed 28600103,
rounds 11–14, a Beast went at Elspeth, Knight-Errant on 6, 7, 8 and 9 four turns
running, each time at about +7. Each time the Soldier her +1 makes chumped it,
and she went up anyway.

Now the premium is withheld when the walker's controller has a creature free to
block the attacker and a block gains it something. "Free" means one the bot's
other attackers at that seat don't already draw (`walkerBlockers`), or two for
menace. The gain is read as the walker price reads it (`walkerBestBlock`): the
loyalty kept, plus the attacker killed, less the blocker lost and the cards a
clamp on the attacker draws as it dies (#7725). The premium is still given:

- when nothing there can block it, or every block costs the defender more than it
  keeps ("blockers can't profit");
- when the attack is a certain kill past every blocker (a trampler,
  `certainWalkerKill`, #9180);
- under `TramplersKillWalkers`, when what a trampler deals past every blocker in
  front of it at once still puts the ultimate back. In #9180's Hydra window with
  Elspeth, Sun's Champion on 6, the premium goes to Kalonian Hydra, not to Rose
  Room Treasurer, which the Soldiers would chump.

The attack itself is still priced as any walker attack is (`walkerAttack`): the
loyalty it takes, less the defender's best block. So it can still be sent where
the block costs the defender a creature.

`redirectToUltimate` is unchanged. It moves an attack that a race or attrition
plan has already sent at the walker's controller, so the same creatures can block
it either way (#6897's Evolution Sage at Lord Windgrace, `judged-b21546e3-2424-s2`).

`BaselineConfig()` turns the switch off, and
`heuristic-without:UltimateDelayNeedsDamage` seats today's heuristic without it.
Measured in [bot-measurements/9878](../bot-measurements/9878-a-block-keeps-an-ultimate.md).
