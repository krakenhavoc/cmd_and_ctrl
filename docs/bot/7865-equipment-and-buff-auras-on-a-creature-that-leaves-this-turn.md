# Equipment and buff Auras on a creature that leaves this turn (#7865, S75)

After combat the bot paid three equips to move Basilisk Collar, Skullclamp and
Swiftfoot Boots onto Echoing Assault's token copy, which that card's own delayed
trigger sacrificed at the end step. The view said so only in the trigger's
label. The server now sends `delayed_triggers[].removes` (`how` and `cards`,
[protocol.md](../protocol.md)) for a trigger that sacrifices, exiles or returns to
hand the permanents it names. The fact is declared beside the trigger body's
registration (`BodyRef.Removes`, `game/delayed_removal.go`), so nothing is added
to a restore point. A blink's return declares nothing: its card is in exile, and
nothing leaves when it fires.

With `Config.PriceLeavingHosts` (`host_leaves.go`), such a host is worth this
turn's attack and nothing after it. An equip or a buff Aura that no attack this
turn can use is declined. One that helps an attack still to come keeps its
price, and the Aura is priced by that attack alone. Skullclamp keeps its price
on a creature that will be sacrificed, since it draws, and so does an Aura with
a trigger of its own (Rancor). `BaselineConfig()` turns it off,
`heuristic-without:PriceLeavingHosts` in the arena.
[Measurement](../bot-measurements/7865-hosts-that-leave.md).
