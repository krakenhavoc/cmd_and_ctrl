# A reanimation target is kept for the bot's own permanent (#7625)

`Config.KeepBoardReanimationTarget` (`board_reanimator.go`). A creature card
returned to hand is also charged for the reanimation ability of the bot's own
permanent that loses it as a target, when that ability can be paid for next
turn with mana, a tap or loyalty. The charge is 0.6 of the loss, since
opponents get a turn to respond. `KeepReanimationTarget` does the same for a
reanimation spell in hand.

Measured in [7625](../bot-measurements/7625-a-reanimation-target-for-its-own-planeswalker.md).
