# A venture at the room it enters (#8338, S75)

`Config.PriceVentures` and `Config.VentureWeight` (`venture_value.go`, in
`config_permanents.go`; off in `BaselineConfig` and as
`heuristic-without:PriceVentures`).

**What was wrong.** `venture.go` answers the two venture prompts, pricing each
room and each dungeon on the board the bot sees. Nothing priced the venture
itself before the prompt came. Bar the Gate was its counterspell price, Veteran
Dungeoneer a 1/1 for three, and Dungeon Map's row the flat `ActivateBase`,
whatever room they would reach.

**What it does now.** `game.Purpose.Ventures` (additive; refused below zero and
anywhere but the card and its activated rows) says how many times a spell, an
enters effect or an activated row ventures into the dungeon (CR 701.49). It is
declared on the card for Barrowin of Clan Undurr, Precipitous Drop, Find the
Path, Veteran Dungeoneer, Eccentric Apprentice, Cloister Gargoyle, Displacer
Beast, Nadaar, Selfless Paladin (its enters half), Radiant Solar (its own
entering), Bar the Gate, Kick in the Door and Fates' Reversal. It is declared
on the row for Dungeon Map, Secret Door, Ranger's Hawk, Dungeon Descent, Fifty
Feet of Rope's Rappel Down and Ellywick Tumblestrum's +1. With the switch on,
each venture is worth `VentureWeight` (0.5) of the room `venture.go` would pick
next:

- in a dungeon, the best room an arrow from the marker's room leads to
  (`ventureRoomValue`, as the "choose the next room" prompt prices it);
- in no dungeon, or in its bottommost room, the best dungeon to enter
  (`ventureDungeonValue`, as the "choose a dungeon" prompt prices it), since
  CR 701.49c completes the dungeon and starts a new one.

On a row the venture replaces `ActivateBase`. On a cast it is added to the
body, or to the spell's own price. The protocol's `Priced` ignores the field,
so every other reader prices these cards as before.

**Left for later.** Ventures from attack, combat-damage, death, untap and
end-step triggers (Triumphant Adventurer, Planar Ally, Yuan-Ti Malison, Fly,
Clattering Skeletons, Zombie Ogre and the rest) declare nothing yet. You Find a
Cursed Idol's venture is one mode of three, in a resolve that no mode purpose
reads. Radiant Solar's discard row from hand isn't priced yet. The four
initiative sources that take it outside an enters row (Loot Dispute, From the
Catacombs, Explore the Underdark, Dungeoneer's Pack) wait for #8332's price.

Measured in
[`../bot-measurements/8338-a-venture-at-the-room-it-enters.md`](../bot-measurements/8338-a-venture-at-the-room-it-enters.md).
