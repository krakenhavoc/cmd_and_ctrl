# A Labyrinth leaves other seats' blocks alone (#9469, S75)

Labyrinth of Skophos ("{4}, {T}: Remove target attacking or blocking creature from combat")
priced an opponent's blocker as removal, even in a fight between two other seats. An
attacker stays blocked when its blocker leaves combat (CR 509.1h), so the bot paid {4} to
save another seat's creature.

With `Config.CombatRemovalSparesTheirBlocker` (`combat_removal_blocker.go`) a blocker in
front of another opponent's attacker is worth the trample damage that then gets through to
the player attacked, less the blocker when the fight would have killed it. When that is
nothing, which is every attacker without trample, the bot declines the activation.

An attacker, a blocker in front of the bot's or its teammate's attacker, and the bot's own
blocker keep their price. #8302 is the same rule for attackers.

`heuristic-without:CombatRemovalSparesTheirBlocker` turns it off; `BaselineConfig` leaves
it off. [Measurement](../bot-measurements/9469-a-labyrinth-leaves-other-seats-blocks-alone.md).
