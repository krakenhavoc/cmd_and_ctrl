# A safe attack at the right target (#7611)

Three switches, on in `DefaultConfig` and off in `BaselineConfig`:

- `WalkerKillBeforeAttrition` (`attack_walker_sure.go`): an attacker that alone
  kills a planeswalker nothing untapped can defend does so before an attrition
  plan is made. The plan prices only seats.
- `WideKeepsOpenSeats` (`attack_wide.go`): an attacker with a seat where nothing
  can block it does not join a swing of several at a seat that can.
  `AttackOpenSeats` already holds a single attacker to that.
- `AttackGangFullWorth` (`combat.go`): a gang block is worth making when its
  losses are less than all the attacker is worth, its engine and commander tax
  included. It was compared with the attacker's body alone.

Strength suite: 2173 / 2639 before, 2176 / 2639 after, 0 new misses. With each
switch turned off in turn, 5 of the 2639 answers differ: two for the walker kill
(one now passes, one moves from a rejected answer to another miss), one for each
of the others' positions, and one for a fourth switch that was dropped.

Head to head against `heuristic-without:<Switch>`, lockstep, both seatings:

| switch | tables | seeds | games | result |
|---|---|---|---:|---|
| `WalkerKillBeforeAttrition` | curated | 1000–1007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `WalkerKillBeforeAttrition` | precon | 1000–1003 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| `WideKeepsOpenSeats` | curated | 1000–1007 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo -14; pairs 0 / 1 / 23 split |
| `WideKeepsOpenSeats` | precon | 1000–1003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `AttackGangFullWorth` | curated | 1000–1007 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |

The binary for these games also counted what the switches did, on every seat
that had them on:

- The walker kill never went ahead of a plan in its 48 curated games, so those
  measured nothing. It did so twice in its 48 precon games.
- A swing of several moved to another seat 2 times in the open-seat switch's own
  curated games and 0 times in its precon games. Swings the rule removed without
  a replacement were counted apart: none.
- The gang comparison gave a different answer in 3422 attack prices of its 48
  games. A price is not a decision; how many attacks changed was not counted.

The games cannot tell any of the three from noise. They are kept because each
removes a gap between two rules the bot already has. The open-seat switch lost one
pair on the curated tables and won none.

Dropped: the small price a vigilant attack that bounces off gets at a player
(#6795), given at a planeswalker too. It passed one position
(`judged-41b97135-1738-s3`) and changed no other, and a defender with a free
block makes it.
