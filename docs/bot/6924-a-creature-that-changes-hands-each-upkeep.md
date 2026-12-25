# A creature that changes hands each upkeep (#6924, S75)

Alexios, Deimos of Kosmos passes to the player whose upkeep begins, every
upkeep, and attacks each combat. It now declares
`control_passes_each_upkeep`. With `Config.PricePassingControl` (on,
`passing_control.go`) a removal pick of such a permanent the bot controls
is priced as a pick of the opponent's it becomes: it gets the removal
price, a harmful pick of it is not charged as the loss of the bot's own
permanent, and the token Beast Within gives its controller is the bot's.
Attacks, blocks and the board's strength still read it as the bot's
while it holds it. Before this, the bot held Alexios with Beast Within in
hand, passed, and died to it the next turn as an opponent's 8/8 trampler
(lost game E 13001 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nopassingcontrol` seats today's heuristic without it.

With `Config.SweepPassingControl` (on, needs `PricePassingControl`), a
sweep's removal of such a permanent the bot holds is charged to the next
opponent in seat order, who takes it at the next upkeep, not to the bot.
The sweep's price is what the cast and the keep value of a wipe in hand
read (`deadWipeShare`), so the bot no longer discards the wipe that kills
Alexios as a dead card: Lord Windgrace's +2 had discarded Kindred
Dominance while the bot held a 12/10 Alexios (lost game E 13026 ns).
`heuristic-nosweeppassing` seats today's heuristic without it.

With `Config.PassingControlSparesOwner` (on, #7840), an Alexios the bot
owns is the bot's own creature to all three. Alexios can't attack its
owner, so one of the bot's own goes round the table attacking the
opponents and comes back to the bot at its upkeep. While the bot holds
it, `passesAway` is false. While an opponent holds it, `ownPasser` and
`countsAsMine` price removal at it as removal at the bot's own. In data69
(seed 9969407) group-hug cast its own Alexios and then Path to Exile at
it. A turn later it answered an opponent's Path at its Alexios with its
own. The Layer A burn hold (`rules/hold_burn.go`) waits at an owned
Alexios as at any creature of the bot's. `heuristic-without:PassingControlSparesOwner`
seats today's heuristic without it.
