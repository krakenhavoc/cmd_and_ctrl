# Knapsacks bounded by their items, not by a power (#7047, S75)

A 100-game early-turn study (develop `2908e671d`, curated table C, seed
91205) died with `fatal error: out of memory` in its first game:
Bristly Bill's "double the +1/+1 counters" had run until the loop
breaker stopped it (CR 732), so a creature's power was near 2^30, and
`losses` (combat.go) sized its knapsack table by the attacker's power, an
8.6 GB allocation. The bot seat runs inside the game server, so a live
table could crash every game on it. `gangKills` (gang.go, sized by the
attacker's power) and `castableManaWithin` (resolution_mana.go, sized by
the mana budget) had the same shape.

`knapsack_bound.go` caps each table at the sum of its items' costs (a
larger capacity buys nothing: every item already fits, so the answer is
the same), and past 4096 solves the knapsack by trying every subset of
its at most 16 items, with the table's tie rule (the later items left
out). `castableManaWithin` returns the whole hand's mana value when the
budget covers it. `knapsack_bound_test.go` calls each with a power or
budget of 2^30 and holds the allocation under 1 MB, and checks over 2,000
random small knapsacks that the subset search and the table pick the same
set. The seed now plays past the point where it crashed, with the
process under 2.8 GB. That game is still slow on a board that size (the
stack sample was in the view build), which this change does not touch.

The answers are unchanged on every ordinary board. Measured 2026-12-21
UTC, the dump from `work/s82-cards` with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| against the pin, this change | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89; pairs 14 / 6 / 12 |
| against the pin, develop, same deals | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, the same winner and turn in every game |
| strength suite | | 1036 positions | | 901, as develop; the pin 455 |

The pinned heuristic (`aiseat/pinned/heuristic`) is frozen and keeps
the unbounded `losses`, so a strength run against the pin can still die
on such a board.
