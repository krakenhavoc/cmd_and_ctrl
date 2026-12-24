# A creature spell fires the bot's own enter triggers (#7317, S75)

`Config.PriceCastEnterPayoffs` (`cast_enter_payoff.go`), the first step of
#7317: a creature cast is also worth what the bot's own declared
creature-enter rows pay for it (`creature_enter_payoff`, and one firing of
each `fires: creature_enters` row). Off in `heuristic-castenterflat`.
`cast_enter_payoff_test.go` pins each kind of row and what adds nothing.

The two positions the issue names, `judged-7edad8b7-1886-s0` and
`judged-e5628af8-1402-s0`, still miss and keep their `known-misses.txt`
lines. Coercive Recruiter's trigger is limited to Pirates and no declared
field says so; Siege-Gang Commander declares no tokens, and Goblin Matron's
search does not read what the pick's entry fires.

Lockstep, rotation, both seatings, on one table with the declared rows in
every deck: mono-red-aggro, gruul-counters, simic-ramp, orzhov-aristocrats.

| measurement | seeds | games | result | deal pairs: current / other / split |
|---|---|---:|---|---|
| head to head against `heuristic-castenterflat` | 7317000–7317007, 7317100–7317107 | 32 | 17 / 15, 53.1% | 1 / 0 / 15 |
| against the pin | 7317200–7317202 | 6 | 4 / 2 | 1 / 0 / 2 |

The games cannot tell it from noise. The strength suite has no new miss and
no position that newly passes.
