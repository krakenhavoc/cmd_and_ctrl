# An equip isn't paid with the Treasure it replaces (#7938, S75)

`Config.EquipKeepsAttachedTreasure` (`equip_payment_attached.go`). With
Gemcutter Buccaneer out, Treasures are Equipment ("Equipped creature gets
+2/+0", equip Pirate {1}, equip {3}) and keep their "{T}, Sacrifice: Add
one mana". An equip whose mana is more than the bot's untapped repeatable
sources, floating mana and unattached one-shot sources make has to crack
a Treasure that is attached to one of its creatures, or the equip's own
source. Such an equip is idle, priced below passing like the other idle
equips of #2449. The count is the estimate `leftoverCracksTreasure` and
`paymentSacrificePoison` make: the auto-tapper spends one-shot sources
last.

In #3615 judged62 (`judged-7d858831-1571-s3`) every land was tapped, one
Treasure was on Admiral Brass and a tapped one was unattached. The bot
equipped the tapped one onto Brass at the flat +0.90, and the {1} was paid
by sacrificing the one already there: Brass kept its +2/+0 and the bot
lost a Treasure. 10 of the round's 23 Treasure equips went this way.
`BaselineConfig()` turns it off, and
`heuristic-without:EquipKeepsAttachedTreasure` seats today's heuristic
without it.
