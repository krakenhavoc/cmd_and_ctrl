# Checklands and slowlands (#6775)

`Config.CheckLandEntry` ([bot.md](../bot.md#which-land-to-play-by-the-colours-the-hand-asks-for-6654-s75)).
Found in round 11's opening pass (above, "Openings and mulligans"):
the heuristic played a checkland, slowland or Castle on 57 of its 2016
own turns 1–4. Two of them cost a cast: seed 15040 (Deserted Beach over
Island with Sol Ring in hand on turn 1) and seed 15013 (Drowned Catacomb
over the Island that cast Y'shtola on turn 4). Develop `98c3df32e` plus
the change, curated tables, two seatings, rotated, lockstep, 2026-12-17
UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nocheckland` | 1000–1031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 4 / 1 / 91 |
| this change against the pin | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 21 / 7 / 44 |
| develop against the pin | 1000–1023 | 144 | 84 / 60 | 58.3% (50.2–66.1) | +58 (+1 to +116) | 18 / 6 / 48 |

Both windows are strength-suite positions in the `mana` area
(`land-entry-5d9b9d89-115-s2`, the slowland, and
`land-entry-7ed28c3e-576-s3`, the checkland, second tag `land-entry`),
captured by replaying the deals with `heuristic-nocheckland` seats, so
the view carries the new fields and the capture is develop's choice
(Deserted Beach, Drowned Catacomb). With the change the suite is 673 of
835 against develop `1c531734b`'s 671 of 833, and no other position
changes. The
round-10 land positions were captured before the fields existed, so
`judged-640ed4c9-235-s3` (#6765: Hinterland Harbor over Breeding Pool
with only Field of the Dead in play, where a live view now says the
Harbor enters tapped) stays a known miss on its frozen view.
