# A wipe that would hit the bot's own board (#6636, S75)

A spell in hand is kept at `DiscardSpellPerMana` per mana, so a four-mana
Day of Judgment outranked a three-mana instant even while the bot led
the board: Teferi's loot discarded Withering Torment and kept two wraths
(`judged-9dcccd09-1411-s1`). With `Config.DeadWipeKeepShare` (0.25,
`card_choices.go` `deadWipeShare`) a card whose purpose declares a sweep
keeps that share of its keep value while the sweep's price on today's
board (`sweepValue`, [Board wipes](board-wipes.md)) is negative. It orders
every discard of the bot's own cards, the cleanup discard included. A
wipe that helps today keeps its full value. `BaselineConfig()` sets it to
zero; `heuristic-keepwipes` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/6636-a-wipe-that-would-hit-the-bots-own-board.md).
