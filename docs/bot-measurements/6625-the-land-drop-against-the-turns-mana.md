# The land drop against the turn's mana (#6625, S75)

`Config.LandDropByTurnMana` ([bot.md](../bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
All runs: develop `3b2996c94` plus the change, curated tables, decks dealt
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (two chairs of each policy, every deal in
both seatings, rotated, lockstep), 2026-12-16 UTC, no stalls.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandtempo` | 1000–1031 | 192 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 17: 7 current, 10 other |
| the same | 2000–2031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 16: 8 current, 8 other |
| both batches | | 384 | 189 / 195 | 49.2% (44.3–54.2) | −5 (−40 to +29) | 33: 15 current, 18 other |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **79 / 65** | **54.9% (46.7–62.8)** | **+34 (−23 to +91)** | 23: 15 current, 8 pinned |

The games cannot tell the change from noise. It is kept because it
removes the judged mistakes with no regression: the suite's judged area
goes from 64 to 67 of 96 (`judged-241a8321-122-s3`, `-9dcccd09-133-s3`
and `-eb7ccfc0-304-s2` pass), with no new misses. `judged-ad718dd3-369-s2`
no longer plays Gruul Turf first, but Goldvein Hydra for X=1 (2.99)
outbids Arcane Signet and Nature's Lore (0.80 each), so it stays a known
miss. The 22 frozen views with a shockland in the bot's hand carry
`land_entry: pay_life`, as a live view of the same window now does
(additive, like the `help-opp` re-capture).
