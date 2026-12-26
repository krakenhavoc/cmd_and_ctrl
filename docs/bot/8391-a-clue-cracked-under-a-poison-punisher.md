# A Clue cracked under a poison punisher (#8391, S75)

[#7023](../bot-measurements/7023-sacrifices-under-an-opponents-bloodroot-apothecary.md) made the bot pay for each token it
sacrifices under an opponent's Bloodroot Apothecary ("whenever an opponent
sacrifices a noncreature token, that player gets two poison counters"). Each such
sacrifice costs two counters at `Weights.PoisonCostValue`, and a move that would
give the tenth counter is refused.

That charge sat in `valueOf` beside the move's other cost components, after the
early return for a move with no `legal.MoveCost`. A Clue's
`{2}, Sacrifice this artifact: Draw a card` is mana and a self-sacrifice, and its
move carries no `MoveCost`. So each crack was the flat +1.20 at any poison. In
data102's seed 10210303, `mkc-deep-clue-sea` cracked three Clues under the
Apothecary, the last at 8 poison in round 8, and lost to the tenth counter at 25
life.

With `Config.SacrificePoisonWithoutCost` on (`sacrifice_punisher_nocost.go`), a
move with no `MoveCost` is charged the same poison, and refused at the tenth
counter. A Food's or Map's row with no other cost component is covered the same
way. With no punisher on the board nothing changes.

Not covered: a choice prompt that sacrifices a token, such as Killer Service's
"pay {2} and sacrifice a token", is not a move cost and still doesn't price the
poison.

`BaselineConfig()` turns the switch off, and
`heuristic-without:SacrificePoisonWithoutCost` seats today's heuristic without it.
