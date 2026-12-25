# A combat's drains before a block calls it survivable (#6791, S75)

`Config.BlockLifeGainDrains` (on, `block_drains.go`) takes, before a
block decides whether the combat leaves the bot at `BlockChumpLife`, the
life the attacking seat's "each opponent loses N" life-gain rows take per
lifelink event (Marauding Blight-Priest). `Config.BlockTargetDrains` (on)
adds its "target opponent loses that much life" rows (Vito, Thorn of the
Dusk Rose, Sanguine Bond, Exquisite Blood), each lifelinker's whole
combat damage per row, when the bot is that seat's only live opponent or
when that drain on top of the combat's damage would kill the bot (its
controller takes the kill). `BaselineConfig()` turns both off;
`heuristic-noblockdrains` seats today's heuristic without either, and
`heuristic-noblocktargetdrains` without the second.
