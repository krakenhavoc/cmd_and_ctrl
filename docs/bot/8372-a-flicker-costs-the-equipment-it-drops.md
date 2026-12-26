# A flicker costs the Equipment it drops (#8372, S75)

`Config.FlickerChargesEquipment` (`own_flicker_equipment.go`), with one
catalog declaration. Off: `heuristic-without:FlickerChargesEquipment`.

**What was wrong.** Sword of Hearth and Home's combat-damage trigger
("exile up to one target creature you own, then search your library for a
basic land card. Put both cards onto the battlefield") declared nothing, so
its pick was the flat `OwnPermanentTarget`, above "choose no target". A
flickered creature comes back as a new object (CR 400.7), and each
Equipment on it is left unattached; a token that is exiled ceases to exist
(CR 111.7). In bot147's voltron games the bot exiled its own suited-up
creature in 7 of the Sword's 8 triggers: Aurelia wearing five Equipment
(re-equipped the turn before for 16 mana), and a Phyrexian Germ token
wearing Kaldra Compleat. Declining still fetches the land.

**What it does now.**

- The Sword's trigger declares `FlickersTarget(0)`, so its pick reaches
  `ownFlickerValue` (`flicker_picks.go`, #7274): a token costs what it is
  worth.
- `ownFlickerValue` charges a flicker of the bot's own creature
  `SpellPerMana` per mana of the equip cost (`Purpose.EquipCost`, at least
  1) of each of the bot's Equipment attached to it. The charge comes off
  whatever the flicker gains (a save, an enters trigger again, #8027,
  #8029), and off the flat own-permanent price where the flicker kept it
  (an attacker, a blocker, a creature with an enters row, one under a
  stack threat). An opponent's Equipment on the bot's creature is no loss.
  The mana is summed before the one multiply, so the map's order can't
  move the price (lockstep).

An unequipped creature keeps #7274's price, so the trigger still flickers a
creature with nothing on it (Knight of the White Orchid's land, Thalia).
The Auras and counters a flicker loses are #8223's.

Tests: `TestSwordOfHearthAndHomeKeepsItsSuitedUpCreature` (1472006 T10's
five-Equipment Aurelia, and T9's Germ beside a Bonesplitter-only Aurelia:
"choose no target" with the switch, Aurelia without) and
`TestAFlickerOfAnUnequippedCreatureIsUnchanged`.

Measured in
[`../bot-measurements/8372-a-flicker-costs-the-equipment-it-drops.md`](../bot-measurements/8372-a-flicker-costs-the-equipment-it-drops.md).
