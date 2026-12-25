# Tectonic Giant's attack damage in the bot's own swing (#6610, S75)

Tectonic Giant's "whenever this creature attacks … choose one" trigger
has a bullet that deals 3 damage to each opponent. The kill search never
counted it, so in `judged-1689e581-1531-s3` the bot cast Boros Reckoner
where Taunt from the Rampart, then the Giant's 3 and 9 power, killed a
seat on 11. The trigger now declares `{fires: self_attacks,
damage_each_opponent: 3}` and its damage bullet declares the 3 (the
exile bullet declares nothing, so the mode pick takes the damage). With
`Config.SelfAttackDamage` (on, `attack_pings.go`) `lethalCombatWith`
adds, for each attacker the bot declares, its own `self_attacks` rows'
`damage_each_opponent`, amplified as that attacker's damage. A token put
onto the battlefield attacking fires nothing, and the damage counts
only while the attack is still to come. The judged position's frozen
view was re-applied additively with the Giant's row and Taunt's
`opponents_cant_block`, as a live view has them; it passes, and
`TestTauntThenTectonicGiant` fails with the switch off.
`BaselineConfig()` turns it off; `heuristic-noselfattackdamage` seats
today's heuristic without it.
