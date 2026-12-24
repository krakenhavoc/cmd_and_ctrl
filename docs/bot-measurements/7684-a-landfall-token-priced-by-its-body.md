# A landfall token priced by its body (#7684, S75)

`Config.PriceLandfallTokenBodies` (`token_body.go`; off =
`heuristic-without:PriceLandfallTokenBodies`). A landfall row's token was
worth `TokenWeight` (0.50) whatever it was. The rows that always make the same
creature token now declare its body, and Omnath, Locus of Rage's 5/5 counts
5.22 a land. In `judged-94fcbfcd-892-s2` (otc-desert-bloom, seed 240909, round
6) that takes Omnath's cast from +7.80 to +21.02, over Cataclysmic
Prospecting's +8.26. The frozen view predates the fields, so the position
stays a known miss; `TestOmnathBeforeTheLandForItsElemental` runs it with
Omnath's body added, and fails with the switch off.

Head to head against the switch off, both seatings, lockstep, on develop
`ff31426c5` plus #6764's change; both sides had `LandBeforeXPricesX`. Tables:
jund-landfall, otc-desert-bloom, simic-ramp, mono-red-aggro; and
otc-desert-bloom, jund-landfall, golgari-reanimator, m3c-tricky-terrain.

| seeds | games | result | deals won both seatings |
|---|---:|---|---|
| 7684100–7684105 | 24 | 10 / 14, 41.7% (24.5–61.2), Elo -58 | 0 / 2, 10 split |
| 7684106–7684123 | 72 | 37 / 35, 51.4% (40.1–62.6), Elo +10 | 2 / 1, 33 split |
| **both** | 96 | **47 / 49, 49.0% (39.2–58.8), Elo -7** | 2 / 3, 43 split |

The second run was added because the first came out behind. Together they show
no regression and no gain; 96 games can't show a small effect either way.

Strength suite, with both #7684 switches: 2190 of 2639, no new miss, no known
miss passed. Frozen views carry no declared landfall body, so the suite says
nothing about this price beyond the test above.
