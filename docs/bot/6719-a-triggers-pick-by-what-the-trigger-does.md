# A trigger's pick by what the trigger does (#6719, S75)

`Config.PickByOutcome` (on, `pick_by_outcome.go`) prices a target prompt of the
bot's own trigger by its effect where the creature's size alone was read. A pick at
the generic target price, which reads it as removed, is also worth
`LethalBonus` when this turn's all-in swing (`lethalPushAs`) kills its
controller only without it. "Deals damage equal to its power" (Pyrogoyf,
Warstorm Surge) is declared as `TargetPurpose.DamageIsEnteredPower` (wire
`damage_is_entered_power`) and priced as that much damage, read as the least
power among the creatures that entered this turn; a commander it kills counts
at its recast cost, as in a combat damage division. A -1/-1 counter on a
creature the bot goaded takes only toughness, since that creature attacks
somebody else (CR 701.15b). `Config.PriceLandAuras` (on) prices an Aura on its
controller's own land (Tarmogoyf Nest) as an enchantment when it is a removal
target, not at `AttachedAura`: the land's own price does not show what the Aura
adds. `Config.HoldThroughEquip` (on) keeps held removal held through an
opponent's Equip at its pick, unless the Equipment shields the creature or has
a triggered ability and the removal does not exile (Skullclamp).
`heuristic-without:<Switch>` turns each off. Measured in
[the measurement](../bot-measurements/6719-picks-by-outcome.md).
