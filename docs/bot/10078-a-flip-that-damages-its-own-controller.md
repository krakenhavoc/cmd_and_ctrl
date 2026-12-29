# A turn-up that damages each player charges the bot its share (#10078, S75)

Ashcloud Phoenix's "When this creature is turned face up, it deals 2 damage to
each player" reaches its controller too, and Panoptic Projektor makes it
trigger an additional time. The turn-up declared no purpose, so
`valueOfTurnFaceUp` priced the flip by the 4/1 flier alone (+4.05). In
judged135 (seed 13510102, heads-up) the bot flipped one Phoenix at 7 life,
going to 3, and a second at 3, and lost to its own triggers.

The card now declares `damage_each_player: 2` inside `turned_face_up`, and
Panoptic Projektor declares `doubles_turned_face_up_triggers`. With
`Config.PriceFaceUpSelfDamage` (`face_up_self_damage.go`), the damage is a
rider on the flip (`riders.go`). Each opponent who can lose life is credited
`DamageToOpponent` a point, plus `LethalBonus` for one it kills. The bot's own
share comes off at `Weights.LifeCostValue`, and a flip that takes the bot's own
life to 0 or less is charged `LethalBonus`. The trigger counts once, and once
more for each doubler the bot controls.

`BaselineConfig()` turns the switch off, and so does
`heuristic-without:PriceFaceUpSelfDamage` in the arena. The strength positions
are `judged-2d87e9f5-795-s1` (7 life) and `judged-2d87e9f5-858-s1` (3 life).

Not covered: other "damage to each player" rows (Flame Rift, Slagstorm's
player mode, Rumbling Slum, Coalhauler Swine) don't declare the field yet. The
validator allows it only inside `turned_face_up`.
