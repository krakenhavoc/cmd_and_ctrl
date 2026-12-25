# Which loyalty ability, and when (#7620, S75)

`Config.SpendDoomedLoyalty` (`doomed_loyalty.go`) gives a minus ability
whose effect the bot can read its loyalty cost back, by the share of the
opponents whose next swing alone kills the bot through its blockers and one
more. `Config.LifeLossDrawsAfterCombat` (`after_combat_rows.go`) prices a
row declared `draws_counted: opponents_lost_life` by the opponents the log
shows losing life this turn, and holds that planeswalker's activation for
the second main phase when an attacker nobody can block will add to them.
`Config.PriceStunRows` (`stun_rows.go`) prices a row declared
`stuns_target` at `tapAttackShare` of its removal price for each counter,
plus the blocker it takes away before blocks. Only Kaito, Bane of
Nightmares declares the last two so far. All three are off in
`BaselineConfig()`. Measured in
[7620-which-loyalty-ability.md](../bot-measurements/7620-which-loyalty-ability.md).
