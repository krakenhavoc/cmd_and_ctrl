# A search reads the enter triggers its pick fires (#7317, S75)

`Config.SearchEnterPayoffs` (`search_enter_payoff.go`), for
`judged-e5628af8-1402-s0`: a card searched for is also worth what its entry
and its declared creature tokens fire on the bot's own board, when it comes
soon. Off in `heuristic-without:SearchEnterPayoffs`. Six Goblins whose enter trigger
makes 1/1 Goblins now declare them: Siege-Gang Commander, Beetleback Chief,
Sling-Gang Lieutenant, Goblin Instigator, Mogg War Marshal and Goblin
Marshal.

The frozen view predates the declared tokens, so the position still misses
and keeps its line; `TestSearchSeesEnterPayoffsOnItsWindow` adds them, and
the heuristic then takes Siege-Gang Commander with the switch on and not
with it off. The suite has no other change.

Lockstep, both seatings. "Before" is the parent commit on the same deals;
it also lacks the six declarations, which the switch does not cover.

| measurement | seeds | games | result | before |
|---|---|---:|---|---|
| curated three tables against the pin | 1000–1003 | 24 | 12 / 12 | 13 / 11 |
| mono-red-aggro's table against the pin | 2000–2023 | 48 | 35 / 13 | 33 / 15 |
| curated three tables against `heuristic-without:SearchEnterPayoffs` | 1000–1003 | 24 | 12 / 12, every pair split | |
| mono-red-aggro's table against `heuristic-without:SearchEnterPayoffs` | 2000–2023 | 48 | 24 / 24, every pair split | |

No difference is detectable. With every pair split, the switch decided none
of these games.
