# Held removal and the attack it opens (#6719, S75)

Held instant removal (#6596) was released in the bot's own main phase
whenever the attack its pick opened gained more than `PassThreshold`
(0.25). In #3615 round 9 two 1/1 Pests into a seat on 47 (0.60) released
Cyclonic Rift at Lyra Dawnbringer, and a 2/2 commander into a seat on 41
released it at a Benevolent Hydra in answer to the bot's own Vandalblast;
the blind judge kept the Rift both times. `Config.HoldOpensAttackMin`
(1.50: five damage at `DamageToOpponent`, and any kill through
`LethalBonus`) is now that bar (`hold_removal.go`). `BaselineConfig()`
turns it off; `heuristic-chipopenings` seats today's heuristic without
it.
