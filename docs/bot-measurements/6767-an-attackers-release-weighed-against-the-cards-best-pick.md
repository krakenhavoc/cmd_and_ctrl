# An attacker's release weighed against the card's best pick (#6767, S75)

`Config.BestPickInCombat` (`held_pick.go`, described in
[bot.md](../bot.md)). Found by #3615's judged16 round: 63 windows in 52
all-heuristic games where a removal card went at an attacker priced 2.0 or
more below the same card's held best pick, nearly all in an opponent's
declare-attackers step. Position `held-pick-7902cea1-883-s0` is judged16's
window `1bb0c424-883` (table T5, seed 81511) replayed on develop
`ca9f29188`: at 16 life, Swords to Plowshares went at a 2/4 attacker
(+4.52) with a 12/12 Ghalta at home (+18.19). It passes with the switch
and misses without it (`TestSwordsLeavesTheSmallAttackerForGhalta`). Unit
tests: `TestRemovalAtASmallAttackerGoesAtTheBestPick`,
`TestRemovalAtABigAttackerIsNotHeldForABetterPick`,
`TestRemovalAtALethalAttackerIsNotMoved`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `ca9f29188` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-attackerpick`, mixed M1–M8 | 86000–86007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 current, 0 baseline, 64 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 87000–87003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 9 current, 8 pinned, 15 split |
| the same deals, `heuristic-attackerpick` | 87000–87003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 9 current, 7 pinned, 16 split |
| strength suite | | 1039 positions | 914, against develop's 913 of 1038: the new position passes (with the switch off it misses), no new miss; the pin 458 | |

Against the pin two games differ: one changed winner to the pin (M4,
seed 87000, swapped), and one (M7, seed 87001) ended two turns later with
the same winner. The head to head is a mirror. The change is kept for the
clearly wrong spend it removes, with no regression in games or the suite.

Replaying judged16's table T5 (seeds 81500–81517, all `heuristic`, decision
logs), the rule moved 3 casts in 18 games, all in an opponent's
declare-attackers step: Swords to Plowshares from Six to Ghalta (seq 883,
seed 81511), Stroke of Midnight from a 1/1 to Avenger of Zendikar (+2.34 to
+38.00, seed 81506, judged16's `beb371eb-931`) and Assassin's Trophy from a
small attacker to Wurmcoil Engine (+1.56 to +11.65).
