# Blocks priced by their cards (#6611, S75)

`Config.BlockTradesByCard` (see
[bot.md](../bot.md#a-block-priced-by-what-its-cards-are-worth-6611-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-blockbodies` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); same policy won both seatings in 9 deals (4 current, 5 baseline), 63 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86); both seatings in 24 deals (15 current, 9 pinned) |

**Suite.** The issue's three judged windows pass
(`judged-8b0e9057-535-s1`, `-8b0e9057-955-s1`, `-a4c9ed68-1364-s2`),
and so does `judged-4da4b9e3-888-s3` (don't trade Oracle of Mul Daya
at 37 life). Every combat position, the `needless-chump` ones among
them, still passes: the suite is 279 of 309, the pin 214. The frozen
view of `judged-a4c9ed68-1364-s2` predates `ability_rows[i].dies`, so
Doomed Traveler's row there carries the flag a live view of the same
board now sends (additive, as the `help-opp` re-capture was).

The games are noise. The change is kept because it removes the
judged mistakes with no regression.
