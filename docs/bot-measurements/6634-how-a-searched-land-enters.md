# How a searched land enters (#6634, S75)

`Config.SearchUntappedLands` prices a searched land by how it enters, and
a search prompt's options now carry each card's `purpose`
([bot.md](../bot.md#how-a-searched-land-enters-6634-s75)). It passes
`judged-7d148c25-702-s1` (Polluted Delta takes Underground Sea, which
casts the Infernal Grasp in hand, not Raffine's Tower), whose line left
`known-misses.txt`, and changes no other suite position. That position's
frozen view predates the purpose on search options, so the `land_entry`
a live view now sends is set on its eleven options (the seven the
catalog states; the four shock lands state none), as the `help-opp`
positions were re-captured for `pick_target.beneficial`. Develop
`3b2996c94`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-tappedfetch` | 192 | 98 / 94 | 51.0% (44.0–58.0) | +7 (−42 to +56) | 5 / 3 / 88 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 114 / 78 | 59.4% (52.3–66.1) | +66 (+16 to +116) | 25 / 7 / 64 |

Both differences are noise (+8 Elo against the pin, two more games of
192). The strength suite goes from 323 to 324 of 355.
