# "That much damage" by its amount (#9418, S75)

`Config.PriceTriggerDamage` (`trigger_damage.go`). Boros Reckoner's "it deals that
much damage to any target" asked for a target without saying how much, so the pick was
priced as removal. Dealt 2, it went at a Brightcap Badger 3/4, which lived, over a
Nissa, Who Shakes the World on 1 loyalty.

The row now declares `TargetPurpose.DamageIsEventAmount` (wire
`damage_is_event_amount`), and the prompt for its target carries the triggering event's
amount as `trigger_damage`. That is the total the creature was dealt at one time, not
the damage marked on it, which is more once it has been hit twice in a turn. With the
switch each pick is priced as that much damage: a creature is removal only if it dies,
a planeswalker is worth the loyalty it loses, a player the life.

The amount is on the prompt, so it is also read when the source died to the damage.
When the row belongs to an Equipment or to a card that reflects a whole subtype's
damage, its own deathtouch and colours are not read, because the damaged creature is
what deals the damage. That creature's deathtouch is not read either.

These rows declare it: Boros Reckoner, Spitemare, Klement, Tempest Acolyte, Brash
Taunter, Black Panther, Most Dangerous, Truefire Captain, Mogg Maniac, Wall of Souls,
Wrathful Raptors, Wrathful Red Dragon, Screaming Nemesis, both faces of Ill-Tempered
Loner, Blazing Sunsteel and the ability Spiteful Sliver grants, which had declared 1.
For the Raptors and the Dragon the amount replaces `ReflectedDamageKills`' guess at it
(#6610), which stays for a prompt with no amount.

`BaselineConfig()` turns the switch off; `heuristic-without:PriceTriggerDamage` seats
today's heuristic without it. Games:
[bot-measurements/9418](../bot-measurements/9418-that-much-damage-by-its-amount.md).
