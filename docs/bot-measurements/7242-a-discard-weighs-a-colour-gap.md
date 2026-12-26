# A discard weighs a colour gap (#7242, bot171)

`Config.DiscardColorGapWeighs` ([../bot/7242-a-discard-weighs-a-colour-gap.md](../bot/7242-a-discard-weighs-a-colour-gap.md)),
measured on develop `ed5de6668` (roll-up 110) with the flattened `work/s82-cards`
dump (35 `reversible_card` printings, art-series rows dropped), lockstep,
rotation, turn budget 40.

## The window

`judged-9f30b188-1068-s3` (judged52, seed 7840802, round 6): Miasmic Mummy's
discard, hand Leaping Ambush, Goldspan Dragon, Bolg of the North, Ethereal Elk
and Storm of Memories, three mana sources of which one (Talisman of
Indulgence) makes red.

| card | develop keeps | branch keeps |
|---|---:|---:|
| Storm of Memories ({2}{R}{R}{R}, two red sources short) | 5 × 0.6² = 1.80 | 5 × 0.6⁴ = 0.65 |
| Leaping Ambush ({G}, castable) | 1.00 | 1.00 |
| Goldspan Dragon ({3}{R}{R}, one red source short) | unchanged | unchanged |

Develop discards the Ambush; the branch discards Storm, which the judge
accepts. `TestColorGapDiscards7242` fails with the switch off.

## Head to head

`heuristic` against `heuristic-without:DiscardColorGapWeighs`, two chairs each,
both seatings (`boteval strength --baseline heuristic-without:DiscardColorGapWeighs`).

| tables | seeds | games | `heuristic` wins | share (Wilson 95%) | same policy won both seatings |
|---|---|---:|---:|---|---|
| curated (3) | 17100–17115 | 96 | 47 | 49.0% (39.2–58.8) | 1 (develop's), 47 split |
| precon (6) | 17100–17107 | 96 | 50 | 52.1% (42.2–61.8) | 2 (the branch's), 46 split |

That is noise. A hand card two or more coloured sources short at a discard is
rare on these decks, and most of them are three-colour piles with fixing.

## Against the pin

`boteval strength --tables curated --seeds 8 --seed 16400` on develop and on the
branch: 48 games each. 47 of the 48 ended the same way; the 48th (table 1, seed
16403, swapped) had the same winner a turn sooner.

| | games | `heuristic` wins | share (Wilson 95%) | Elo | pairs won both seatings |
|---|---:|---:|---|---|---|
| develop | 48 | 31 | 64.6% (50.4–76.6) | +104 | 9 current, 2 pin, 13 split |
| branch | 48 | 31 | 64.6% (50.4–76.6) | +104 | 9 current, 2 pin, 13 split |

## Strength suite

2711 of 2908 on develop, 2712 on the branch (pin 893): `judged-9f30b188-1068-s3`
passes and leaves `known-misses/`, and no position is newly missed.

## What it is not

A first version applied the rate inside `spellKeepValue` to every gap of one
source or more. It also passed `judged-c340ace4-642-s3` (#7615), but it moved
five unit tests: Entomb and Forbidden Alchemy price library cards with the same
function, and one source short is the common two-colour case those prices were
tuned on. The kept version touches only a hand card two or more sources short.
