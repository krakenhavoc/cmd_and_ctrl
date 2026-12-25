# Combat damage a prevention stops (#7610, S75)

The bot blocked Regal Behemoth with a 4/4 Beast and scored a kill, though
Temple Altisaur prevents all but 1 of the damage dealt to another Dinosaur. With
`Config.CombatReadsPrevention` (`damage_limit.go`) it reads the view's
`combat_damage_limit`, the most combat damage one source can deal the creature,
wherever combat asks who dies: attacks and blocks, on either side. The server
fills it from the standing preventions on the battlefield
(`ReplacementEffect.DamageLeft`). A prevention that reads the source (Uncle
Istvan) sends no limit and is still missed. `BaselineConfig()` turns it off.
