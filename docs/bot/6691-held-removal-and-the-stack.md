# Held removal and the stack (#6691, S75)

The hold above released the removal for anything of an opponent's on the
stack. Killing a creature does not counter a spell or an ability already on
the stack (CR 113.7a), and in 48 decision-logged games most of those casts
answered nothing there: Go for the Throat in response to a fetch land's
search, Swords to Plowshares at Mulldrifter in response to its own draw
trigger, Chaos Warp at Emeria Angel in response to Dragonlord Atarka's cast,
which left nothing for the Atarka. With `Config.HoldRemovalThroughStack`
(on, `stack_hold.go`) an opponent's item releases it only when the item
targets one of the removal's picks (an Aura, a pump or a protection spell
on it, a fight, or an equip that `Config.HoldThroughEquip`, #6719, does not
leave out), since removing the pick then leaves the
item without its target. Every other release is #6596's. An opponent's
creature spell is a reason to wait: it may be the better target once it
resolves. `BaselineConfig()` turns it off; `heuristic-removalonstack` seats
today's heuristic without it. The measurement is in
[the measurement](../bot-measurements/6691-held-removal-and-the-stack.md).
