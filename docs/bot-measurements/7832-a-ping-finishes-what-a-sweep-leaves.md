# #7832: a ping finishes what a sweep leaves (judged58)

`Config.SweepFinishesDamage` (`sweep_finish.go`, read in `damageCardValue`).
Off = `heuristic-without:SweepFinishesDamage`. Develop `4cb74a090` (roll-up
65). Card data comes from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened and its art-series rows dropped.

## The window

judged58 played 32 all-heuristic four-seat precon games on develop
`4cb74a090` (seeds 8058000 + 100·t + g, four tables of four precons from
four Commander sets, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`).
In seed 8058105's round 6 (T1: `dsc-endless-punishment, otc-grand-larceny,
lcc-explorers-of-the-deep, mkc-blame-game`), Toxic Deluge (X = 7) was on the
stack under Valgavoth, Harrower of Souls' own trigger, "put a +1/+1 counter
on Valgavoth and draw a card". The trigger resolves first, so Valgavoth met
the -7/-7 as an 8/8 and lived as a 1/1.
The bot held a doomed Walking Ballista with one counter. One ping at
Valgavoth before the Deluge resolves kills it: the damage stays marked (CR
120.6) and the 1/1 has lethal damage (CR 704.5g). The bot priced that ping
at 0, as 1 damage at a 7/7, and pinged heuristic1's face (+0.25).

Two things were missing:

- `damageCardValue` never read a sweep on the stack. With the switch, a
  minus sweep takes its N (the stack item's `x_value` for an X sweep) from
  the pick's toughness, and a damage sweep adds its N to the pick's
  damage. A creature the sweep already kills is worth nothing more.
- The growth that resolves first was invisible. `Purpose.SourceCounters` is
  now allowed on any triggered row, not only death payoffs (the validator
  in `effects/purpose.go`; every other reader of a trigger's
  `SourceCounters` still requires `DeathPayoff` or `Fires`). Valgavoth's
  trigger declares 1. The sweep read counts the counters that triggers
  above the sweep put on their own source.

The strength-suite position `judged-9d341c25-977-s3` is the same window,
recaptured on this branch with the same seed and seating, so that its frozen
view carries the trigger's `source_counters`. The bot makes the same picks up
to it, and with the switch it pings Valgavoth. It is tagged `miss`, with the
ping at heuristic1 as the reject.

## Head to head

Two `heuristic` chairs (named `on`) against two
`heuristic-without:SweepFinishesDamage` chairs (`off`), 16 games per table
and seating, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn
budget 60. Both tables hold dsc-endless-punishment (Valgavoth, Toxic Deluge). The second seating swaps the chairs on the same seeds.

| table (decks by chair) | seeds | seating A: on wins | seating B: on wins |
|---|---|---:|---:|
| dsc-endless-punishment, otc-grand-larceny, lcc-explorers-of-the-deep, mkc-blame-game | 8058500–515 | 12 / 16 | 4 / 16 |
| lcc-blood-rites, mkc-deep-clue-sea, dsc-endless-punishment, m3c-creative-energy | 8058600–615 | 10 / 16 | 5 / 16 |
| **both tables** | | 22 / 32, 68.8% (51.4–82.0) | 9 / 32, 28.1% (15.6–45.4) |

Both seatings: **31 / 64, 48.4% (Wilson 95% 36.6–60.4)**. Deal pairs: on
won both seatings 0, off won both 1, split 31. A swap hands each policy the
other chairs' decks, and on these tables the deck in the chair decides the
game far more often than this switch does. 0 stalls, 0 draws. The result is
noise. The switch is kept because it removes a clearly wrong answer, with no
regression in games or in the suite.

## Against the pin

`boteval strength --seeds 8 --parallel 1` (curated tables, `GOMAXPROCS=2`):

| | games | suite |
|---|---|---|
| develop `4cb74a090` | 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 15 same (11 / 4) / 9 split, 0 stalls | 2755 positions, judged 1979 / 2369, 1 new miss (`judged-9d341c25-977-s3`, the new position) |
| this branch | identical: the same 48 games and winners | 2755 positions, judged 1980 / 2369 (the new position passes), 0 new misses |

