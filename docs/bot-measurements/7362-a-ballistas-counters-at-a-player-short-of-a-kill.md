# A Ballista's counters at a player short of a kill (#7362, S75)

`Config.PingsKeepTheBody` (`ping_body.go`; off is the arena's
`heuristic-pingsspendbody`). data37 found it on precon deal 937511 B,
turn 10: the bot, on 7 life, swung a 7/7 Walking Ballista at a seat on
15, which went to 8, then fired all seven counters at it (+2.25 each,
the last +0.94). The seat was left on 1 and the bot had no creature. On
937308 B, turn 7, a 1/1 Ballista shot its last counter at a seat on 9.
Runs: develop `80a1b7bfc` (roll-up 40 and #7321) plus the change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-pingsspendbody`, the OTC, DSC and M3C precon tables (eight of their twelve decks hold Walking Ballista) | 939000 + 100·table + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 0 / 0 / 48 split |
| `heuristic` vs `heuristic-pinned`, the six precon tables, develop then the branch | 937000 + 100·table + 0…23 | 288 | 178 / 110 → 179 / 109; 285 games the same winner (282 the same turn), 2 flips to today's bot and 1 to the pin, all on the OTC table and each first differing at the held ping |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 7 / 2 / 15; all 48 games the same winner on the same turn |

The window is rare, so the games can't tell the switch from noise. It is
kept for the decision it fixes: a whole creature traded for damage that
kills no one. Strength suite: 1483 of 1706 on both, pin 582, no new
miss.
