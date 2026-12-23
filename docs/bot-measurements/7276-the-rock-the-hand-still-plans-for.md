# The rock the hand still plans for (#7276)

`HandRockNextTurn`, `SpareRockHoldsInstants` and `LandfallTeamCounters`
([bot.md](../bot.md)) take the five windows `SpareRockHandNeed` left:
`judged-0625629c-1357-s3`, `judged-56f67695-1077-s3` and
`judged-48e4bed4-1210-s3` (the first switch), `judged-746f15a1-2729-s2`
(the second) and `judged-7964e286-983-s2` (the third). Their
`known-misses.txt` lines are gone. `hand_rock_next_internal_test.go` holds
each window with its switch on and off, and three hands the other sources
cover, where the rock is still cashed in.

| measurement (curated tables, seeds 1000–1003, both seatings) | games | result |
|---|---:|---|
| against the pin | 24 | 14 / 24, as develop `3fbdfe47d` |
| head to head against `heuristic-without:HandRockNextTurn` | 24 | 12 / 24, all 12 pairs split |
| head to head against `heuristic-without:SpareRockHoldsInstants` | 24 | 12 / 24, all 12 pairs split |
| head to head against `heuristic-without:LandfallTeamCounters` | 24 | 12 / 24, all 12 pairs split |

The suite is 2054 of 2502 (develop 2049, pin 750); no other position
changes between pass and miss. 24 games is a smoke test: it shows no gain
and no visible harm.
