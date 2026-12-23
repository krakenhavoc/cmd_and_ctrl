# Landfall rows that pay by a count, a cost or a land type (#7135, S75)

lands7's audit (#6765) judged the land played before Mossborn Hydra, Seer's
Sundial and Titania, Nature's Force a clear mistake: their rows declared no
`landfall_payoff`. They now declare `doubles_counters`, `cost` (with `draws`)
and `land_subtype` (with `tokens`), read by `Config.LandfallPayoffKinds`
(`landfall_kinds.go`); `heuristic-landfallplain` reads those rows as no
landfall row. Unit tests, each failing with the switch off:
`TestMossbornHydraIsCastBeforeTheLand`,
`TestSeersSundialIsCastBeforeTheLandWhenTheDrawIsPaid`,
`TestTitaniaIsCastBeforeAForest`; and two that keep the land first,
`TestSeersSundialWaitsWhenTheDrawCannotBePaid` and `TestTitaniaWaitsForAMountain`.

Measured 2026-12-22 UTC on develop `5a79ba555` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls. Tables:
the wide jund-landfall table (Mossborn Hydra), the m3c precons (Seer's
Sundial in m3c-tricky-terrain) and the dsc precons (Titania in dsc-jump-scare).

| run | seeds | games | result | deal pairs |
|---|---|---:|---|---|
| head to head against `heuristic-landfallplain` | 151000–151015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| against the pin | 152000–152007 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 / 1, 14 split |
| against the pin, develop `5a79ba555`, same deals | 152000–152007 | 48 | the same: 44 games identical, 4 the same winner on another turn | 9 / 1, 14 split |
| strength suite | | 1,233 | 1,080 on both; judged 715 / 868, no new miss | |

In 12 four-heuristic games per table (seeds 151000–151011), the switch's rows
came up beside a land drop 7 times. Titania went before the land twice. Once
a 9.78 Hydra Omnivore cast came first. The Hydra once, and the Sundial three
times, stayed behind the land because of `LandfallPayoffFirst`'s
biggest-other-cast check (Tannuk at five, Desert Warfare at four), not this
switch. The games can't tell the change apart; it is kept for the decisions
it fixes.
