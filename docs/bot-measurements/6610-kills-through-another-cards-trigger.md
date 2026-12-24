# Kills through another card's trigger (#6610, S75)

Four switches, all on in `DefaultConfig()` and off in `BaselineConfig()`:
`ForcedDrawKills`, `SpellKillFirst`, `ReflectedDamageKills` and
`PunisherKillsSeat` (see
[bot.md](../bot.md#kills-that-need-another-cards-trigger-6610-s75)).

| window | as captured | with its rows stamped as a live view has them |
|---|---|---|
| `judged-a0655c2f-1574-s0`, Blood Pact under Spiteful Visions | missed | agrees; missed with `ForcedDrawKills` or `SpellKillFirst` off |
| `judged-1b6d3b51-2405-s2`, the all-in under Wrathful Raptors | missed | agrees; missed with `ReflectedDamageKills` off |
| `judged-c2e81d24-1541-s0`, Aurelia's 3 damage at the fifth attacker | missed | agrees; missed with `PunisherKillsSeat` off |

The frozen views predate the rows, so all three stay in the known misses;
`TestKills6610WithTheirRowsStamped` holds the right-hand column. The suite
has no new miss. In the Blood Pact window the bot's own choice, Commit at
the seat's one untapped blocker, also set up a lethal attack; what changed
is that a kill the opponent cannot block comes first.

Games, on `36739747b` plus this change, 2026-12-24 UTC, three curated
tables, seeds 1000–1003, two seatings, lockstep, turn budget 60, no stall:

| run | games | result |
|---|---:|---|
| against `heuristic-without:` the four switches | 24 | 12 / 12, every deal pair split |
| against the pin | 24 | 18 / 6 |

This is a smoke test. The head to head shows no effect in either
direction, so the result against the pin says nothing about this change.
An earlier develop, 32 commits before this base, won 14 of 24 against the
pin on the same deals. The cards involved are rare, and the gate is the
unit tests and the suite.
