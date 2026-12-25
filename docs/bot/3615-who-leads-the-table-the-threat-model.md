# Who leads the table: the threat model (#3615, S75)

`table_threat.go` is one shared read of who is winning a four-player
table, for any decision that has to choose between opponents. A
decision calls `st.table()`, which builds it once per decision from the
view and the `SeatEval`s, and gets a `TableThreat`:

| Read | What it is |
|---|---|
| `Of(seat)` | A live seat's `SeatThreat`: life, cards in hand, untapped mana, total combat `Power`, the `EvasivePower` part of it (flying, menace, trample, shadow, horsemanship, can't be blocked), the most `CommanderDamage` one of its commanders has dealt one live opponent, `Board`, its `Clock` (how many swings the weakest other seat survives), and `Score` |
| `Ranked`, `Leader()` | The live opponents by `Score`, seat order breaking ties |
| `Margin(seat)` | A seat's `Score` less the best other seat's, the bot's own included |
| `Share(seat)` | Its part of the table's total `Score` |
| `Archenemy()` | The bot itself leads every opponent by `TableWeights.ArchenemyMargin`, with two or more opponents left (in a duel, never) |

`Score` is the seat's `Board` plus, per `TableWeights`, its cards in
hand, its power, its evasive power again, its commander damage and its
life. Life counts for a seat, as staying power. That is the difference
from `Weights.Threat`, which ranks a seat as a place to point damage
and adds a premium for life already lost: a seat on 8 with nothing on
the battlefield ranks above a seat on 40 with a flier there, and last
here. Eliminated seats have no read. Nothing outside the view reaches
it.
