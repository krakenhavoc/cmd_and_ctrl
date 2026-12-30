# Measurement: a mana reserve counts a Signet beside its feeder (#9941)

`Config.KeepCountsFilters` (`keep_mana_filter.go`; off =
`heuristic-without:KeepCountsFilters`) is on in `DefaultConfig` and off in
`BaselineConfig`. Measured by bot334 (round 11, A, R199) on develop `fdafc6e3e`
(roll-up 168) plus this one change.

**Head to head.** `boteval strength --tables precon --seeds 8 --turn-budget 40
--current heuristic --baseline heuristic-without:KeepCountsFilters` (six precon tables,
seeds 1000–1007, both seatings, lockstep, rotated): **48 / 96, 50.0% (Wilson
40.2–59.8%), Elo +0 (−69 to +69)**. All 48 deals split (0 won by one policy in both
seatings), 0 stalls. Every deck won the same number of games with each policy.

**Against the pin** (`7f9090ce8b6f`), `boteval strength --seeds 8` (curated, 48 games):
develop and the branch played **the same 48 games, with the same winner on the same
turn**. Both: 30 / 48, 62.5% (48.4–74.8%), Elo +89, pairs 6 / 0 / 18.

**Strength suite:** 2834 / 3021 on both builds, 0 new misses in every area.

**Unit tests** (`keep_mana_filter_internal_test.go`):
`TestPlanKeepCountsASignetFedBesideIt` is seed 14711201's board and fails with the
switch off. `TestKeepNeverReservesASignetWithoutAFeeder` and
`TestKeepFeedsASignetFromSpareMana` are the guards. `TestPlanKeepCannotSplitSolRingAcrossTwoCasts`
pins seed 14710203's board, which stays out (#10161).

The switch moved no result in these games: a reserve that needs the Signet's colour is
rare on these decks. Where it applies, it removes a clearly wrong payment.
