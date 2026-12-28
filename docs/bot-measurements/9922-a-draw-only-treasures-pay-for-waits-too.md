# A draw only Treasures pay for waits for the end step too (#9922, S75)

`Config.EndStepDrawOneShotMana` (`eot_draws.go`; off =
`heuristic-without:EndStepDrawOneShotMana`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_timing.go`, after `HoldDrawsForEndStep`.

**What changes.** The main-phase hold of a lone draw instant (#6593) pays the draw with
the bot's Treasures when its lands and rocks can't, so a Fact or Fiction only Treasures
pay waits for the end step before the bot's turn. Before, the hold read it as unpayable
and the bot cast it now (seed 28510103, round 12).

**Head to head.** `boteval strength --baseline heuristic-without:EndStepDrawOneShotMana
--no-suite`, on develop `fbb733bd6` plus this change: lockstep, rotation, turn budget
60, each deal in both seatings.

| tables | games | switch on wins | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| curated, seeds 1000–1023 | 144 | 72 | 50.0% (41.9–58.1) | 0 of 72 |
| precon, seeds 1000–1007 | 96 | 48 | 50.0% (40.2–59.8) | 0 of 48 |
| #9922's table (esper-control, izzet-spellslinger, mono-blue-artifacts, group-hug), seeds 1000–1023 | 48 | 25 | 52.1% (38.3–65.5) | 1 of 24 (on 1, off 0) |
| **all** | 288 | 145 | 50.3% | 1 of 144 |

A draw instant that only Treasures can pay is rare. On the curated and precon tables
every deal played the same game with the switch on and off, so they show no harm and
can't show a gain. On #9922's own table one deal went to the switch in both seatings.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%, 38.8–75.5), the
same 24 games as develop `fbb733bd6`. The suite is 2804 of 2993 with 0 new misses, the
same as develop.

**Kept** because it removes a clearly wrong hold decision and nothing regresses.
