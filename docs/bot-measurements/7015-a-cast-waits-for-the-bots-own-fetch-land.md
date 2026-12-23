# A cast waits for the bot's own fetch land (#7015, S75)

`heuristic-castonownfetch` is today's heuristic with
`Config.CastWaitsForOwnLandSearch` off: a cast with only the bot's own
land search on the stack (a fetch land cracked before the casts,
#6903) is priced as before. Decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls. Develop `2414d1280` plus this change.

| measurement | seeds | games | result | pairs (both seatings won by: change / old / split) |
|---|---|---:|---|---|
| head to head against `heuristic-castonownfetch`: curated tables 0 and 1, M1, M4, M7 | 70000–70007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | 0 / 0 / 40 |
| `boteval strength` against the pin, mixed M1–M8, this change | 52000–52003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 10 / 3 / 19 |
| the same deals, `heuristic-castonownfetch` against the pin | 52000–52003 | 64 | 38 / 26, 59.4% (47.1–70.5), Elo +66 | 10 / 4 / 18 |

Noise in games: the head to head changed no deal's winner. The five
judged14 games of #7015 were replayed from their seeds with the change:
none of today's seats casts with only its own land search on the stack
(25 such windows, 12 passes and 13 search choices), and `583832c7`
(curated 0, seed 52008, seating A) now casts Damnation first, as its plan
said, and esper-control wins it where Syr Konrad's deck did. The
Cyclonic Rift window is strength position `stack-hold-00f4d716-1931-s2`
(the replay's game id): today's heuristic passes, the switch off casts
the Rift. Suite 892 of 1033, up from 891 of 1032, no new misses.
