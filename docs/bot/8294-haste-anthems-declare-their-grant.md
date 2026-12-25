# Haste anthems declare their grant (#8294, S75)

#6724's kill search counts a permanent's standing grant
(`Purpose.StandingGrant`, `standing_grants.go`). The creatures it reaches get
the pump, and with haste a creature that entered this turn joins the swing
(`kill_lines_6724_test.go`'s "haste" case). No haste anthem declared it, so
Fervor in hand beside three summoning-sick 2/2s at a seat on 6 was an
enchantment at the mana-value proxy, never a piece of a kill. Fervor, Fires of
Yavimaya, Hammer of Purphoros, Temur Ascendancy, Urabrask the Hidden,
Maelstrom Wanderer and Madrush Cyclops print "Creatures you control have
haste", and each now declares `StandingGrant{Pump: {Keywords: ["haste"]}}` on
the card, as Garruk's Uprising declares its trample. A grant that reaches only
some creatures (Purphoros, Bronze-Blooded's red creatures, Karrthus's Dragons,
Blur Sliver's Slivers) or that works from a graveyard (Anger) can't be said
in that shape, and declares nothing.
