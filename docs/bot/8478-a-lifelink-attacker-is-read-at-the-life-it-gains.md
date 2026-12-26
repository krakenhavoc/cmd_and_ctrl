# A lifelink attacker is read at the life it gains (#8478, S75)

`Config.KeepCountsLifelink` (`crack_lifelink.go`), read in
`crack_back.go`'s `keepValue`. Off:
`heuristic-without:KeepCountsLifelink`.

**What was wrong.** `keepValue` (#6608) charges an attacker without vigilance
for the defence it takes away: the crack-back read with it tapped, less the
read with it home. Both reads were at the bot's life now. A lifelink attacker
gains its power in this combat (CR 702.15b), whether it hits the player or the
creature that blocks it, so the crack-back comes at a higher life total. In
judged93's seed 9310305 (round 7), mono-white-weenie was at 13 life with
Archangel of Thune, two other fliers and a summoning-sick Adeline. Two
opponents had no flier or reach. At 13, each flier's absence cost 8.42, and
the bot attacked with nothing. At 17, the life Archangel's hit takes it to,
the read without her (5.76) is cheaper than the read with her home at 13
(11.00).

**What it does now.** For a lifelink attacker, the read without it is taken at
the bot's life plus the attacker's power, on a copy of the state, as
`clamp_host.go`'s `neededBlockCostNow` already does for a lifelink blocker.
In the Archangel window the bot sends her at the open seat.

**Unchanged.** No gain is counted when the bot can't gain life or its life
total is locked. None is counted either when an untapped creature that could
block the attacker stops its damage first, by first strike that kills it or by
protection from it. The read with the attacker home, the attack's own value
and every other attacker are priced as before.
