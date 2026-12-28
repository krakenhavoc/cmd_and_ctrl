# An extra turn that loses the game (#9676, S75)

These four cards give their caster an extra turn and make it lose the game at the beginning of that turn's end step: Chance for Glory, Final Fortune, Last Chance and Warrior's Oath. They leave
`Purpose.ExtraTurns` off on purpose, because the turn is the price, but before #9676 nothing
declared that price. So Chance for Glory's indestructible was a shield like any
other. In bot274's audit (seeds 274000–274015) the heuristic cast it 7 times,
once at 47 life, and lost each time.

The four rows now declare `Purpose.LosesAtExtraTurnEnd` (wire
`loses_at_extra_turn_end`). `PurposeView.Priced` leaves it out, so a cast
keeps the price it had. With `Config.DeclineExtraTurnLoss`
(`extra_turn_loss.go`), the cast is refused like a suicide, unless that extra
turn could win: the total power of the bot's creatures is at least the total
life of its open opponents. That bound is generous. It ignores blockers, and
it ignores that one attacker hits one player. But it leaves the cast open in the
one case it is worth making: a duel, or a table down to low life.
`BaselineConfig()` turns it off, and `heuristic-without:DeclineExtraTurnLoss`
seats today's heuristic without it.
