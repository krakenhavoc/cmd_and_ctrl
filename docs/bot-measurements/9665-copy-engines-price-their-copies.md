# #9665: the bot prices the copies its own copy engines make of a cast

trig128 (round 11, #3615 section A), on develop `8a659e1f4`.

## What changed

`game.CastPayoff` gains `Copies` (the copies one firing makes) and
`CopiesEarlierCasts` (one copy for each other instant and sorcery its
controller cast before it this turn). They go on the wire as `cast_payoff.copies`
and `cast_payoff.copies_earlier_casts`. They're declared on Swarm Intelligence
(1), Double Vision and Chandra, Hope's Beacon (1, `FirstEachTurn`) and
Thousand-Year Storm (`CopiesEarlierCasts`).

`Config.PriceCastCopyEngines` (`cast_copy_engines.go`) adds each copy to the
cast's price the way storm copies are priced (#8334). Each copy is worth
`StormCopyWeight` of the spell's resolved value and its picks' harm, and storm's
copies and these share `StormCopyCap`. Thousand-Year Storm's count comes from
the bot's own instant and sorcery casts this turn in the log's recent tail, so
it's a floor. The switch is on in the defaults and off in the baseline and in
`heuristic-without:PriceCastCopyEngines`.

## Games

Head to head on the curated table that holds a copy engine
(`mono-blue-artifacts`, `izzet-spellslinger` with Thousand-Year Storm,
`orzhov-aristocrats`, `gruul-counters`). Two chairs had the switch on and two
had it off. Seeds 96650000–047 were played in both seatings, `--rotate --lockstep`.

| run | games | on wins | share | Wilson 95% | same policy won both seatings |
|---|---:|---:|---:|---|---|
| both seatings | 96 | 48 | 50.0% | 40.2–59.8% | on 0, off 0, split 48 |

The same deck won every deal in both seatings, and 47 of 48 deals played out
the same. Only the izzet deck runs an engine, and it's one card of 100.

## Against the pin

`boteval strength --seeds 4` (curated, 24 games):

| build | wins | share | Wilson 95% | Elo |
|---|---:|---:|---|---|
| develop `8a659e1f4` | 14 / 24 | 58.3% | 38.8–75.5% | +58 |
| this branch | 14 / 24 | 58.3% | 38.8–75.5% | +58 |

The suite is 2787 / 2975 on both, with the same misses and 0 new ones.

## Why it's kept

It removes a clearly wrong price: an instant or sorcery under Swarm Intelligence
used to be priced as one spell, and the games show no regression. They can't
show a gain, because no arena deck plays these engines often enough. The unit
positions in `cast_copy_engines_test.go` pin each case with the switch on and
off.
