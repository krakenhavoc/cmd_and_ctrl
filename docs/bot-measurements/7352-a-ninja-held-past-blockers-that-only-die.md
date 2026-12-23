# A Ninja held past blockers that only die (#7352, S75)

judged34 (`judged-7eb69bae-820-s3`, seed 841209, turn 19): dimir-ninjas
hard-cast Ingenious Infiltrator for {2}{U}{B} in its first main phase
beside Yuriko, Solemn Simulacrum and Ink-Eyes, and tapped out. Its
ninjutsu {U}{B} off an unblocked attacker would have returned Solemn for
its enter trigger again, fired the Infiltrator's draw and Yuriko's reveal,
and left {1}{U} for Sakashima's Student or Negate. `HoldNinjas` (#6879)
held the cast only beside an attacker some opponent could not block at
all. `Config.HoldNinjasPastBlockers` (`ninja_hold.go`) also counts an
attacker that each of that opponent's untapped creatures able to block it
would die blocking alone, without killing it (strike order read).
`heuristic-ninjaholdopen` seats the switch off.

`TestNinjaWaitsPastBlockersThatOnlyDie` (the window's board, cut down,
against a 1/1 and a 2/2) fails with the switch off;
`TestNinjaIsCastWhenABlockProfits` (a 6/6 that kills Ink-Eyes and a 2/4
that blocks Yuriko for free) is the guard. judged34's position is not on
any branch yet, so it is not in the suite here.

Measured on develop `80a1b7bfc` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
and its art-series rows dropped, lockstep, rotation, `BlockGrace` off,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ninjaholdopen`, dimir-ninjas with lcc-blood-rites, mono-black-aristocrats and atraxa-superfriends, and with atraxa-superfriends, esper-control and wubrg-dragons, both seatings | 914300–914315, 914400–914415 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| four `heuristic` seats against four `heuristic-ninjaholdopen` seats, the first table | 914300–914307 | 8 + 8 | holds for ninjutsu 6 against 5, ninjutsu taken 8 against 7; 6 of 8 games end on the same turn |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same with `--current heuristic-ninjaholdopen` | 1000–1007 | 48 | 29 / 19; all 48 games the same winner on the same turn |

Strength suite: 1483 of 1706 on both, the pin 582, no new miss. The
window is rare; the change is kept for the decision it fixes.
