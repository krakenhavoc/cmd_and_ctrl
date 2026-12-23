# A cast offered once is not held (#7269, S75)

data29 played 128 four-seat games on develop `4c0cc390d` (roll-up 33) on eight
cross-set precon tables, each table four Commander precons from four
different sets, a mix no strength table uses. Each deal ran twice, today's
heuristic in spec chairs 0 and 2 against `heuristic-pinned` and then in 1
and 3 (seeds 395000 + 100 × table + game). Today's heuristic won 73 of 128,
with deal pairs 17 / 8 / 39 split. The logs showed one clearly wrong
decision repeated: a free cast declined with `owed: … don't cast`. Nine
windows came up in nine seat-games, and eight of those seats lost.

A resolution prompt (suspend's last counter, discover, Finale of Promise,
Arcane Bombardment, Diluvian Primordial) offers its cast once, with no
pass. `decideGeneral`'s hold rules still set the cast aside for a later
window that never comes: held instant removal, and #6626's keep, which
ignores the phase. So the always-legal decline was the fallback.
Suspended Sentence stayed in exile at +9.58 (395701 A, turn 5); the pin
cast it off suspend all 7 times on the same decks. Discover's Path to
Exile went to the hand at +106.29 (395303 B, turn 6).
`Config.OnceOfferedCastsSkipHolds` (`once_offered.go`) keeps every hold
rule off a move with `resolution_cast` and off a cast whose exile play
closes on pass. All nine recorded windows replay to the cast.
`heuristic-holdsonceoffered` seats the switch off.

Measured on develop `4c0cc390d` plus this change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-holdsonceoffered`, four precon tables holding Suspended Sentence, discover, Finale of Promise and Arcane Bombardment, both seatings | 396100–396407 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15 |
| the same, on develop | 1000–1007 | 48 | 31 / 17; 48 of 48 games the same winner, 47 on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The games
can't tell the two apart; the change is kept for the decision it fixes.
