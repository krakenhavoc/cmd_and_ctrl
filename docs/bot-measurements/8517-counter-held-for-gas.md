# A counter held for gas (#8517, #8474 piece 1, S75)

`Config.HoldCounterReadsGas` (`holdup_gas.go`; on =
`heuristic-with:HoldCounterReadsGas`) is a consumer of ADR 0247 §2's
own-library model. It is **off** in `DefaultConfig` and `BaselineConfig`.
The field is in `config_timing.go`, after `HoldUpKeepsTurn`, and it needs
`DrawsReadOwnLibrary`.

**What it does.** #6596's `holdUp` prices a counterspell held up for the
opponents' turns at `holdCounterShare × CounterValue − Weights.Hand`, at the
chance an opponent casts a spell, and read nothing of the bot's own library.
With the switch on, that value is scaled by one plus `holdGasWeight` times the
library's nonland share over the base rate (`1 − drawnLandShare`, 0.64), held
to [0.7, 1.3]. A deck of 28 lands in 99 holds its Counterspell at about 1.15
of its old price, and one of 44 lands at about 0.83.

**Fair play.** Only the seat's own decklist is read, through `ownLibraryFor`.
`holdup_gas_internal_test.go` (`TestCounterGasReadsNothingOfAnotherSeat`)
fills the opponent's library with 60 Islands and its hand with a Counterspell,
a Bear and two Islands: the hold's price doesn't move. A decklist told for
the opponent's seat doesn't move it either. Only the public hand count is
read, as it was before.

**Which way?** #8474 asked for the direction to be decided by measurement.
So both were measured against the switch off: weight +2 (a library rich in
gas makes the hold dearer, since a hand that will refill costs less to keep
open) and weight −2 (the other way). `boteval strength --current heuristic
--baseline heuristic-without:HoldCounterReadsGas --no-suite`, with the switch
on in `DefaultConfig` for the run, on develop `2c55579e7` (roll-up 116) plus this
change: lockstep, rotation, turn budget 60, each deal in both seatings, the
flattened `work/s82-cards` dump (35 `reversible_card` printings).

| weight | tables | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---:|---|---:|---:|---|---|---|---:|
| +2 | curated, seeds 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |
| −2 | curated, seeds 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |
| +2 | precon, seeds 1000–1023 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |
| −2 | precon, seeds 1000–1023 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |

In all 1,152 games no result changed: every pair split, and mean turns of a
win matched (10.9 curated, 12.1 precon). The reason is plain in a window: a
held Counterspell against three opponents with cards is worth about
1.05 × 0.66 ≈ 0.69, and a 2-mana 2/2 is worth 1.41 to cast. Scaling the hold
by 0.7–1.3 seldom carries it past the development and the pass margin. Where
the counter is held, it is held for other reasons (`killGuard`, `lifeGuard`),
which the switch leaves alone.

**Against the pin.** `boteval strength --seeds 4` (24 games and the suite)
against `heuristic-pinned` at `7f9090ce8b6f`, with the switch off as shipped:
13 of 24 (54.2%, 35.1–72.1%), Elo +29 (−107 to +165), pairs 5 (3/2) and 7
split, 0 stalls. Suite 2731 / 2928, 0 new misses (the pin 902). Off, the
branch runs develop's code paths, and the suite's views carry no decklist,
so the switch has nothing to read there either way.

**Dropped (left off).** The measurement can't pick a direction, and the
change doesn't help on these tables in either one. The switch and its tests
stay, so a later deck list with more counters, or a cheaper hold, can be
measured with `heuristic-with:HoldCounterReadsGas` without new code.
