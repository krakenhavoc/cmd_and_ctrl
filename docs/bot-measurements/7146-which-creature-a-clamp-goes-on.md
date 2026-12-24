# Which creature a clamp goes on (#7146)

`Config.PriceClampHosts`, `Config.ClampBodyBySize` and
`Config.ClampReturningHost` ([bot.md](../bot.md), `clamp_hosts.go`,
`clamp_returns.go`). Seven judged windows still named #7146 after #7321.

| window | before | after | switch |
|---|---|---|---|
| `judged-7a8f723e-1465-s2` | the summoning-sick commander | the attacker | `PriceClampHosts` |
| `judged-387f4bf0-1478-s3` | the commander | the 2/2 that draws when it dies | `PriceClampHosts` |
| `judged-ac3bec77-613-s1` | the 2/5 commander | the 1/1 token it kills | `PriceClampHosts` |
| `judged-bebcd802-2528-s2` | the sick commander, its only creature | pass | `PriceClampHosts` |
| `judged-7b5279b7-1257-s0` | pass | Cloud of Faeries | `ClampBodyBySize` |
| `judged-8a0076f9-1085-s3` | pass | a 1/1 flier | `ClampBodyBySize` |
| `judged-507a68ad-927-s2` | pass | pass; Bloodghast with today's row stamped | `ClampReturningHost` |

The last stays a known miss: its frozen view predates `returns_source` on
Bloodghast's landfall row, which this change adds. With the rows and purposes
a live view sends stamped on all seven and the three switches off, all seven
still miss, so none was only a stale view.

The suite is 2167 of 2635 positions, six more than before, with no new miss.

Head to head against
`heuristic-without:PriceClampHosts+ClampBodyBySize+ClampReturningHost`, develop
`639a9ca08` plus the change, `boteval strength --tables wide --seeds 12 --seed
7146000` (every wide deck holds Skullclamp), lockstep, 2026-12-24 UTC:

| table | games | current / other / stalled | share of decided (95% CI) |
|---|---:|---|---|
| tokens, counters, reanimator, Vampires | 24 | 12 / 12 / 0 | 50.0% (31.4–68.6) |
| landfall, superfriends, group hug, Ninjas | 24 | 8 / 11 / 5 | 42.1% (23.1–63.7) |
| all | 48 | 20 / 23 / 5 | 46.5% (32.5–61.1), Elo −24 (−127 to +78) |

No difference is detectable, and 48 games could not show a small one. The
change is kept for the plays it corrects, six as captured and Bloodghast's
live, not for its win rate. Of the 24
deals, 18 split, each side won one both ways, and 4 had a stalled game.

The five stalls are not the clamp's. Each comes with one "no moves enumerated"
warning for Liliana, Dreadhorde General's −9 keep prompt, on seeds 7146003 (both
seatings), 7146006, 7146008 and 7146011.
