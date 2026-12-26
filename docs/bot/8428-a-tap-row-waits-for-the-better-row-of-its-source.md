# A {T} row waits for the better {T} row of its source (#8428, S75)

`Config.TapRowKeepsHeldTapRow` (`tap_row_wait.go`), read in `heuristic.go`'s
`decideGeneral` beside #6770's `takeSpendsWaiting`. Off:
`heuristic-without:TapRowKeepsHeldTapRow`.

**What was wrong.** `decideGeneral` sets aside a move whose window is later:
an activation that waits for the main phase (`activationWaitsForMain`, the
`waited` move) or for another window (`heldAct`). It then takes the best move
left. Nothing compared the take with the move it set aside when both were
rows of one permanent that cost {T}. The take tapped the permanent, and the
row that waited was lost. In data105's seed 10520401 (round 14, seat 3,
`blc-animated-army`), in its own upkeep, Endbringer's
`{C}, {T}: Target creature can't attack or block this turn` at Drakuseth
(+13.23) waited for the main phase. The bot took the same Endbringer's free
`{T}: 1 damage to any target` at a player (+3.90) instead. Endbringer untaps
only in other players' untap steps, so the lockdown was gone for the turn.

**What it does now.** A take that is a {T} row of the bot's own permanent is
dropped while a {T} row of the same permanent, worth more, is the window's
`waited` or `heldAct` move. A sink taken in its place is dropped the same
way. The bot passes, and in the later window both rows are offered and
weighed again.

**Not changed.** A row with no {T}, a row of another permanent, and a waiting
row worth no more than the take all keep the old choice.

Tests (`tap_row_wait_test.go`): in its own upkeep, a creature with a free
`{T}: 1 damage` row and a `{2}, {T}: 4 damage` row passes for the second
(with the switch off it pings). In the main phase it takes the 4 damage.

Measured in
[`../bot-measurements/8428-a-tap-row-waits-for-the-better-row-of-its-source.md`](../bot-measurements/8428-a-tap-row-waits-for-the-better-row-of-its-source.md).
