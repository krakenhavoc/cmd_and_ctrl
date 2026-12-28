# Planeswalker team-counter rows declare TeamCounters (#9918, S75)

2026-12-28 UTC, bot286 (round 11, A), develop `aadbc2f2c` (roll-up 142) plus the
branch. This is a catalog purpose change, with no switch.

- Elspeth, Storm Slayer's 0 ("Put a +1/+1 counter on each creature you control.
  Those creatures gain flying until your next turn.") now declares
  `TeamCounters: 1`.
- So do Nissa, Voice of Zendikar's −2, Ajani Goldmane's −1 and Ajani, the
  Greathearted's −2.
- Ajani, Nacatl Pariah's +2 declares `TeamCounters: 1, TeamSubtype: "Cat"`.

`team_counters.go` (#6665) prices these by the creatures they grow. Before, they
were priced at the flat 0.50 activation base: Elspeth's 0 was picked in 0 of 5
offers in the audit. Of these walkers, only Elspeth, Storm Slayer is in an arena
deck (`selesnya-tokens` and `atraxa-superfriends`). The team-counter ultimates
(Domri, City Smasher's −8 and Ajani Unyielding's −9) are #7912's.

## Games

All-heuristic four-seat games, rotated, lockstep, turn budget 40,
`--block-grace 0`, `--oracle-text`. Develop and the branch were played on the
same seeds with every decision logged.

| table | seeds | Elspeth's 0: develop | Elspeth's 0: branch | games unchanged |
|---|---|---|---|---|
| wide 1 (`selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires`) | 28630000–007 | 0 of 1 offers | 2 of 2 | 7 of 8 (the 8th: same winner, a turn sooner) |
| wide 2 (`jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas`) | 28630100–107 | 0 of 4 | 4 of 7 | 5 of 8 (2 same winner on another turn; 1 flipped, dimir-ninjas to group-hug) |
| four `selesnya-tokens` | 28630200–207 | 0 of 8 | 4 of 4 | 7 of 8 (the 8th: same winner, turn 15 → 20) |
| **all** | | **0 of 13** | **10 of 13** | **19 of 24** |

An "offer" is one turn of a seat where the row was legal. On the token table
the branch took the 0 in every one of those turns. All games ran on one policy,
so the table shows that the row is now used, not that the seat wins more.

## Suite and strength

`boteval strength --tables curated --seeds 4` against the pin (`7f9090ce8b6f`).
None of these walkers is in a curated deck, so the games are expected to match:

| build | games | share (Wilson 95%) | Elo | suite |
|---|---|---|---|---|
| develop `aadbc2f2c` | 15 / 24 | 62.5% (42.7–78.8%) | +89 | 2802 / 2991, 0 new misses |
| branch | 15 / 24 | 62.5% (42.7–78.8%) | +89 | 2802 / 2991, 0 new misses |

Both builds play the same 24 games and miss the same positions.

## Tests

- `cards/effects/tests/u/walker_team_counter_rows_declared_test.go`: each of the
  five rows declares its `TeamCounters` (and `Cat`).
- `aiseat/heuristic/walker_team_counters_test.go`: beside two or six 2/2s Elspeth
  takes the 0, and undeclared she doesn't. With no creature she makes the
  Soldier. Beside one creature the two rows are priced 1.45 and 1.44, a tie.
