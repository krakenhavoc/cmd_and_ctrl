# A hopeless bot concedes heads-up too (#9302, S75)

`ShouldConcede` (`concede.go`) concedes after three consecutive turns at 3
life or less with no hand, no creatures and an opponent with creatures. It
judged the position at every decision, and a decision that found hope reset
the count. The card the bot draws for its own turn is in its hand until it
plays it, so each of its own turns reset the count, even for a land it played
at once. Heads-up, every other turn is the bot's own, and the bot never
conceded a lost endgame.

With `Config.ConcedeReadsTurnStart` (on), each turn is judged once, at the
bot's first decision in it. A turn that starts hopeless counts; a turn that
starts with a hand or a creature resets the count as before, and what the bot
draws into during a turn shows at the next turn's start. Every other part of
the rule is unchanged and still conservative. Off it is
`heuristic-without:ConcedeReadsTurnStart`; `BaselineConfig()` turns it off.
Tests: `concede_test.go`. Measured in [9302-a-hopeless-bot-concedes-heads-up](../bot-measurements/9302-a-hopeless-bot-concedes-heads-up.md).
