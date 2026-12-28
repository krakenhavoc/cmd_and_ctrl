# A creature waits out a wipe on the battlefield (#9894, S75)

`Config.CastReadsReadySweep` (`ready_sweep_cast.go`; off =
`heuristic-without:CastReadsReadySweep`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_answers.go`, after
`CastReadsSeenWipe`. It came out of look20's audit in the #8362 look-ahead
series: does the bot avoid over-committing into a known wipe?

**What changes.** A permanent's cast is charged 0.75 of its board value, times
the share an opposing permanent's sweep row would remove of it, when the row
is ready before the bot's next turn and the sweep suits its controller. In
seed 102010107 (develop `86e0720c4`, curated table 1), round 13, mono-black
on 8 life cast Butcher of Malakir (5/4, +7.11). Esper's Elspeth, Sun's
Champion sat at 5 loyalty, and her −3 destroys every creature with power 4 or
greater. That was the only such window in look20's 24 audit games. In the unit
position, a 2/2 is now cast in place of a 5/5 when Elspeth is at 5 loyalty,
and the 5/5 is still cast when she is at 2.

**Head to head.** `boteval strength --baseline
heuristic-without:CastReadsReadySweep --no-suite` on the branch, with
lockstep, rotation, turn budget 60, and each deal in both seatings:

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1023 | 144 | 72 | 50.0% (41.9–58.1) | +0 (−56 to +56) | 0 of 72 | 0 |
| precon, seeds 1000–1007 | 96 | 47 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 1 of 48 (off 1) | 0 |
| **all** | 240 | 119 | 49.6% | −3 | 1 of 120 | 0 |

A planeswalker's wipe ability or a Nevinyrral's Disk that is ready and worth
firing is rare on these tables, so the switch reaches almost no games.

**Against the pin.** `boteval strength --seeds 4`: 15 of 24 (62.5%,
42.7–78.8), Elo +89, 0 stalls. Develop `86e0720c4` played the same 24 games
with the same winner on the same turn. The suite is 2799 of 2988 with 0 new
misses, the same as develop.

**Kept** because it reads a wipe every seat can see, the way the removal
floor of #9055 already does. It's neutral in games, and nothing regresses.
