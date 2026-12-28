# A mana reserve takes no mana its cost does not need (#9907, S75)

`Config.KeepReserveNoSpill` (`keep_mana.go`, `giveBackSpill`; off =
`heuristic-without:KeepReserveNoSpill`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_mana.go`, after `PlanCastKeepsNext`.

**What changes.** A mana keep's reserve gives back each generic pick that its spill
covers. Two Plains and Sol Ring paid a {3}, one mana too many, so in seed 14711702,
round 9, the turn plan's first cast (Tributary Instructor) couldn't be paid beside
Curious Altisaur's reserve. The plan reserved nothing, the Instructor took all four
Forests, and Altisaur was stranded.

**Head to head.** `boteval strength --baseline heuristic-without:KeepReserveNoSpill
--no-suite`, on develop `fbb733bd6` plus this change: lockstep, rotation, turn budget
60, each deal in both seatings.

| tables | games | switch on wins | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| curated, seeds 1000–1023 | 144 | 72 | 50.0% (41.9–58.1) | 0 of 72 |
| precon, seeds 1000–1007 | 96 | 49 | 51.0% (41.2–60.8) | 1 of 48 (on 1, off 0) |
| **all** | 240 | 121 | 50.4% | 1 of 120 |

A reserve that a two-mana source spills past, on a turn whose plan needs that mana, is
rare. On the curated tables every deal played the same game either way.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%, 38.8–75.5). Of the 24
games, 23 are the same as on develop `fbb733bd6`; the other has the same winner, a turn
later. The suite is 2804 of 2993 with 0 new misses, the same as develop.

**Kept** because it removes a clearly wrong payment and nothing regresses. #9907's
other two boards (a Signet's filter, and Sol Ring's second mana floated to the next cast)
are #9941.
