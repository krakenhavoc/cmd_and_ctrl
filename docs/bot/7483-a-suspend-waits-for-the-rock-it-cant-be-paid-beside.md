# A suspend waits for the rock it can't be paid beside (#7483, S75)

A suspend, foretell or plot is priced at a flat `SpecialActionValue` (+1.00),
meant for mana the seat has nothing better to do with. An early mana rock's
ramp premium can be below that: with two lands, mkc-revenant-recon suspended
Watcher of Hours for {1}{U} over Arcane Signet (+0.80) on round 2. With
`Config.SpecialYieldsToRamp` (`special_yield.go`), in the bot's own main
phase, a suspend, foretell or plot that costs mana is priced just below the
best mana-source cast on offer (a cast with a ramp premium) that clears the
window's bar, when the open mana cannot pay for both. The rock goes first,
and the action is offered again afterwards. When both fit, nothing changes.
`BaselineConfig()` turns it off; `heuristic-specialoverramp` seats today's
heuristic without it.
