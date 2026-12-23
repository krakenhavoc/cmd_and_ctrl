# Removal kept for a real threat (#6626, S75)

`Config.KeepAnswers` ([bot.md](../bot.md#removal-kept-for-a-real-threat-6626-s75)).
All runs: develop `3b2996c94` plus the change, the curated tables, decks dealt
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (two chairs of each policy, every deal in
both seatings, rotated, lockstep), 2026-12-16 UTC, no stalls.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nokeepanswers` | 1000–1031 | 192 | 92 / 100 | 47.9% (41.0–55.0) | −14 (−64 to +35) | 10: 3 current, 7 other |
| the same | 2000–2031 | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 11: 5 current, 6 other |
| both batches | | 384 | 187 / 197 | 48.7% (43.7–53.7) | −9 (−44 to +26) | 21: 8 current, 13 other |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **82 / 62** | **56.9% (48.8–64.7)** | **+49 (−8 to +106)** | 24: 17 current, 7 pinned |

The games cannot tell the change from noise. It is kept because it
removes the judged mistakes with no regression: the suite's judged area
goes from 71 to 74 of 96 on develop `378c2e49a` (`judged-152bdc18-352-s2`, `-1b2d34d2-1130-s2`
and `-e3028884-1446-s3` pass), with no new misses. In
`judged-7e6d0215-649-s1` no share of Ureni's damage goes to Old Gnawbone
any more, but the enumerator's even split gives Lion Sash 2 and Ajani's
Pridemate 1, so the bot takes Lion Sash and a Human token, and the
position stays a known miss. The six frozen views showing Sheoldred,
the Apocalypse carry its row's `fires` and `drawer_loses_life`, as a
live view now does (additive).

A first version kept every instant removal, burn included; it held Gut
Shot at a 1/1 (`TestBotPaysGutShotWithManaWhenItHasIt`). A damage pick
is now never kept: it is priced by whether it kills.

**The lethal-first split (round 9).** The enumerator now reshapes a
divided clause aimed wholly at the opponents lethal-first whenever that
kills more of the targets than the even split (`legal/divide_lethal.go`),
so Ureni's X = 3 over Lion Sash and Ajani's Pridemate is offered as 1
and 2, and `judged-7e6d0215-649-s1` passes (its frozen move carries the
split a live enumerator now offers). The enumerator is shared by every
seat, so there is no switch to seat against. `boteval strength --seeds
32` against the pin on develop `800e46342` plus the change (seeds
1000–1031, 192 games, both seatings, no stalls): 113 / 79, 58.9%
(51.8–65.6), Elo +62 (+12 to +112), deals won both ways 26 / 9, the same
winner in all 192 games as develop on the same deals. The suite is 519
of 566, up one, with no new miss.
