# A tutor's cast reads what the library could give (#8457)

`Config.PriceTutorCasts`, bot201, develop `46216f990` (roll-up 121) plus the
branch, 2026-12-26 UTC, with the `work/s82-cards` dump and its 35
`reversible_card` printings flattened (art-series rows dropped), `GOMAXPROCS=1`.

## Head to head

`boteval arena --decks mono-black-aristocrats,esper-control,mono-black-aristocrats,esper-control`
(both decks run Diabolic Tutor, the aristocrats Demonic Tutor too),
`--lockstep --rotate --block-grace 0 --turn-budget 40 --oracle-text`. Two seats
`heuristic` against two `heuristic-without:PriceTutorCasts`. Each deal was played
twice with the same seed, once with the seats `on,off,on,off` and once
`off,on,off,on`, so each policy played every chair of every deal. Seeds
82010000–047, 82010048–054 and 82010056–079 (79 deals).

| games | on wins | off wins | on share (95% Wilson) | Elo | same policy won both seatings | split | draws | stalls |
|---:|---:|---:|---|---|---|---:|---:|---:|
| 158 | 76 | 82 | 48.1% (40.4–55.8%) | −13 (−67 to +41) | on 12, off 15 | 52 | 0 | 0 |

No measurable change in results. The decision moved as intended. Counting every
decision log record where a Demonic or Diabolic Tutor cast was legal, the
switch-on seats cast it in 122 of 563 (21.7%) and the switch-off seats in 100 of
922 (10.8%). The switch-on seats offered it in fewer windows because they had cast
it already. Cast reasons on the on seats read `cast spell (declared purpose)` at
+2.00 to +4.50 where the off seats read +0.60.

## Against the pin

`boteval strength --tables curated --seeds 4 --parallel 1` against the pin
`7f9090ce8b6f`:

| build | games | current wins | share (95% CI) | Elo | pairs same / split | suite |
|---|---:|---:|---|---|---|---|
| develop `46216f990` | 24 | 14 | 58.3% (38.8–75.5%) | +58 | 4 / 8 | 2741 / 2938 |
| this branch | 24 | 14 | 58.3% (38.8–75.5%) | +58 | 4 / 8 | 2742 / 2938 |

All 24 games are identical: the same winner on the same turn. The suite's one
extra pass is `judged-048b60bb-1594-s3`, which develop misses with no ledger file.
It also passes on an unrelated branch built from the same develop (bot201-2, a
venture mode), so it isn't this change. 0 new misses.
