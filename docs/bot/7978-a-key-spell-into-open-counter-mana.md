# A key spell into open counter mana (#7978, S75)

In the bot's own main phase, before it casts its commander or a costly
spell priced high, it estimates each opponent's chance of holding a
counter it can cast now (`counter_wary.go`, ADR 0246). The estimate reads
the seat's hand size, its untapped blue sources, its commanders' colours,
and the counters it has cast this game (the public log's `counter`
entries). It is zero for a seat with no cards, no blue open or no blue
commander (a seat with no blue commander counts once it has countered
something). A counter the seat has shown weighs most. With the table's
risk at 40% or more, the bot casts a cheaper spell first as bait,
or holds the key spell for a later turn when that is worth more after a
turn's tempo. One spell waits at most two turns a game, and nothing waits
with the bot at 10 life or less. Off: `heuristic-without:WaryOfOpenCounters`.

A bait that is itself a key spell meets the same wait test first
(#8142, `BaitPassesWaitTest`, `counter_wary_bait.go`). If the test would
hold that spell at the table's risk, it is no bait. In seed 10702003
(bot107), Satya was cast from the command zone as bait before Blaster Hulk
at 79% risk and countered. Off: `heuristic-without:BaitPassesWaitTest`.
