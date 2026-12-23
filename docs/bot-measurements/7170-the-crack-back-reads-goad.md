# The crack-back reads goad (#7170, S75)

`Config.CrackBackReadsGoad` (`goad_crack.go`, [bot.md](../bot.md)): a
creature of the bot's marked `must_attack` is not a blocker at home, and
an opponent's creature the bot goaded stays out of the crack-back while
its controller has someone else to attack. `heuristic-blindgoad` turns
it off. Found by #3615's `attacks8` audit of where the bot attacks (48
all-heuristic games on develop `a27a19a08`, the curated, wide and mkc
tables, seeds 154000–154507): the bot had a `must_attack` creature in 55
of 1,818 attack windows and an opposing creature it had goaded in 23,
all on the mkc table, the only one with goad decks. Re-deciding every
logged mkc window with the read on and off changes 5 of 8,928 decisions;
in seed 154504 round 7 the bot passed an attack because Morska and
Overseer of the Damned, both goaded by it, were counted swinging back.

All runs: lockstep, rotation, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| Run | Seeds | Games | Result |
|---|---|---:|---|
| head to head vs `heuristic-blindgoad`, mkc table | 154600–154631 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11, pairs 1 / 0 / 31 split |
| against the pin, `--tables precon` | 154700–154703 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; develop on the same deals the same, game for game |

Strength suite 1085 / 1233 on develop and with the change (judged 720 /
868), no new miss. Kept as a read the board shows and the old crack-back
missed, not for a win-rate change: goad is rare at the arena's tables.
`goad_crack_test.go` pins both halves (each fails with the switch off)
and the cases that still crack back: a goad by another seat, and the
bot's goad with no other player to attack.
