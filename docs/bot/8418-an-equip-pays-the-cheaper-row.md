# An equip pays the cheaper row (#8418, S75)

With metalcraft on, Puresteel Paladin grants each Equipment the bot controls a
second equip ability, "Equip {0}". The card keeps its own: Equip {7} on Kaldra
Compleat, {5} on Batterskull, {1} on Skullclamp. The enumerator offers both rows
onto each host. Either one attaches the same Equipment to the same creature
(CR 702.6a), so the move does the same thing whichever row pays.

The heuristic prices an equip by what the host gains. The two rows tied, and the
tie went to the row offered first, which is the card's own. In data104's seed
10410500, round 14, `boros-voltron` paid {7}, {5}, {2} and {1} for four equips
that Puresteel made free. Over 24 games it took the costlier row in all 7 windows
where it had the choice, 22 mana in all.

With `Config.EquipTakesCheaperRow` on (`equip_cheaper_row.go`), an equip is priced
as an idle equip (`idleEquipMove`, below passing) while another offered equip of
the same Equipment onto the same host costs strictly less mana. Both rows must cost
mana alone. A row that also taps, sacrifices or spends energy isn't the same
payment, so it keeps its own price. The cheaper move is on offer, so the
enumerator has already found it payable. When the costly row is the only one
offered, nothing changes.

`BaselineConfig()` turns the switch off, and
`heuristic-without:EquipTakesCheaperRow` seats today's heuristic without it.
