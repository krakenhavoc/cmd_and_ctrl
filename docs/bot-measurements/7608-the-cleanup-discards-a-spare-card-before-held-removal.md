# The cleanup discards a spare card before held removal (#7608, S75)

`Config.CleanupKeepsAnswer` (`cleanup_keeps_answer.go`). In
`judged-0ee102d6-911-s2` the bot cast Swords to Plowshares in its own end
step because it held eight cards and the cleanup would have discarded Swords,
its cheapest at 1.00 (`ReleaseBeforeCleanup`, #6969). The next cheapest was a
dead Fumigate at 1.25. With the switch on, one card over the maximum hand
size, the removal is held and the next cheapest card is discarded when it
keeps for less than `InstantThreshold` (1.50) and is no instant answer
itself.

Holding alone would have been worse than the bug: the discard would then have
thrown Swords away. So the discard keeps the card the end step held.

Measured as in
[the chip attack's file](7608-held-removal-waits-through-a-chip-attack.md).

| run | games | result |
|---|---:|---|
| head to head against `heuristic-without:CleanupKeepsAnswer`, curated, seeds 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1); every deal split between the seatings, 71 of 72 with the same length both ways |
| against the pin, with `HoldThroughChip` on too | 144 | 98 / 46, 68.1% (60.1–75.1); 98 / 46 with both off |

Strength suite: 2162 / 2635 with the switch on, 2161 with it off (both with
`HoldThroughChip` off). The one changed answer is the position above.

What the games cannot show: the rule is very rare. It did not fire in 24
curated and 96 precon games against the pin. In the head to head it shows in
one deal, table A seed 1008: Swords was held over Syr Konrad, the Grim and
cast three turns later at Goldspan Dragon; the deal still split. It is kept
because it does no harm and answers the judged window, not because games
show a gain.
