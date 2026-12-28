# Damage is doubled at the chosen player's creatures (#9175, S75)

Sawhorn Nemesis doubles damage to the chosen player "or a permanent they control".
The bot read it for combat damage to a player only (#8217, #8370). Two switches in
`config_saves.go`, on in `DefaultConfig()` and off in `BaselineConfig()`, read it for
permanents (`heuristic/doubled_pick.go`). Two doublers on one player are ×4.

- `SweepReadsDamageDoublers`: a damage sweep's amount is multiplied at each creature
  by its controller's doublers, for the bot's own cast and for a sweep on the stack.
  A -N/-N sweep is not damage and is not doubled.
- `PickReadsDamageDoublers`: so is declared damage aimed at a creature or a
  planeswalker, and damage already on the stack at one.

Not read: damage a spell deals a player. The kill search and `giftsValue` both price
it undoubled, so the bot can miss a burn spell that is lethal through a Nemesis.

Measurements: [9175-doubled-sweeps.md](../bot-measurements/9175-doubled-sweeps.md).
