# A hold-up keeps its turn (#6770, bot163)

`Config.HoldUpKeepsTurn` ([../bot/6770-a-hold-up-keeps-its-turn.md](../bot/6770-a-hold-up-keeps-its-turn.md)),
measured on develop `c34b051fa` (roll-up 107) with the flattened
`work/s82-cards` dump (35 `reversible_card` printings), lockstep, rotation.

## The window

data79's seed 7979304 (table `otc-grand-larceny, mkc-blame-game,
blc-family-matters, lcc-ahoy-mateys`, rotated, `--block-grace 0`, turn budget
40, `GOMAXPROCS=1`) still reproduced on develop: seq 1215 `hold up: 5 mana for
Intellectual Offering (+5.72) over cast permanent (+5.42)`, then seq 1244
`Cast Arthur, Marigold Knight | cast permanent (+5.42)`, with the hold priced at
+5.60 there, under the 0.25 margin.

With the switch, seq 1244 is `hold up: 5 mana for Intellectual Offering (+5.60)
over cast permanent (+5.42)`. The mana stayed open, and on heuristic0's turn
(seq 1354) it paid for `Cast Riot Control | cast shield, shield: prevents lethal
combat damage (+18.74)`. That left 4 mana, one short of the Offering, so the
Offering was still not cast that round. Develop's line had cast Arthur and
then Riot Control with the rest.

## Head to head

`heuristic` against `heuristic-without:HoldUpKeepsTurn`, two chairs each,
both seatings (`boteval strength --baseline heuristic-without:HoldUpKeepsTurn`).

| tables | seeds | games | `heuristic` wins | share (Wilson 95%) | same policy won both seatings |
|---|---|---:|---:|---|---|
| curated (3) | 16300–16315 | 96 | 47 | 49.0% (39.2–58.8) | 1 (develop's), 47 split |
| precon (6) | 16300–16307 | 96 | 48 | 50.0% (40.2–59.8) | 0, 48 split |

The switch rarely fires on these deals: no precon deal and one curated deal
swung on it. That fits what it does. It only changes a main phase after an
earlier main phase of the same turn already held, where the hold's margin over
the development is under `PassThreshold` (0.25).

## Against the pin

`boteval strength --tables curated --seeds 8 --seed 16400` on the branch and on
develop: 48 games each, and every game ended the same way on both, with the same
winner and the same turn.

| | games | `heuristic` wins | share (Wilson 95%) | Elo | pairs won both seatings |
|---|---:|---:|---|---|---|
| develop | 48 | 29 | 60.4% (46.3–73.0) | +73 | 8 current, 3 pin, 13 split |
| branch | 48 | 29 | 60.4% (46.3–73.0) | +73 | 8 current, 3 pin, 13 split |

## Strength suite

2700 of 2906 on both develop and the branch (pin 892). No position changes:
a frozen window has no earlier window, so it has no memo.
`TestAHoldUpIsKeptInTheSecondMainPhase` replays both windows of seed 7979304's
turn on one Policy.
