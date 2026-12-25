# A free outlet's life gain in a kill (#8233, S75)

A seat can also gain life in the middle of the swing without mana or a
card in hand: it sacrifices its own creatures to a free outlet
(`AbilityRowView.SacrificeOutlet`: Spawning Pit, Carrion Feeder) while a
death payoff of its own that gains life is on the battlefield (Cruel
Celebrant, Zulaport Cutthroat), doubled by Teysa Karlov. With
`Config.SacrificeGainBlocks` (on, `sacrifice_gain_blocks.go`),
`unblockedPower` and `lethalCombat` also take off what the seat gains by
sacrificing every creature it controls, in the drain count's death order
(`deathOrder`): each death fires every life-gain payoff still on its
battlefield, its own included unless the row is an "another creature"
one, times one plus its living doublers. The outlets never die in the
count. Like #6727's lifelink, it only makes a kill rarer, so the trim
keeps sending attackers at a seat that would sacrifice its way out of a
kill with nothing to spare. `BaselineConfig()` turns it off, and
`heuristic-without:SacrificeGainBlocks` seats today's heuristic without
it. The measurement is in
[the measurement](../bot-measurements/8233-a-free-outlets-life-gain-in-a-kill.md).
