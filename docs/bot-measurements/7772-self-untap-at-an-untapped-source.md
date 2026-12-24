# #7772: a self-untap at an untapped source

`Config.SelfUntapReadsTapped` (`untap_untapped.go`; off =
`heuristic-without:SelfUntapReadsTapped`), with `untap_self` declared on Staff
of Compleation, Staff of Domination and Retrofitter Foundry. data63, round 11.

## What changed

#2500's rule refused a self-untap only when the round trip nets no mana. It
never asked whether the source was tapped. Staff of Compleation's `{5}: Untap
this artifact.` declared nothing, so it was taken at the flat activation price
as a mana sink: seven times in one main phase at an untapped Staff in seed
7950101, round 16. Sage of the Maze nets two mana, so it passed the rule and
tapped a Gate to untap an untapped Sage (always in the end step before its own
turn, where it cost nothing). Now an `untap_self` row at an untapped source is
refused. At a tapped source #2500's rule decides, as before.

## Found in

64 all-heuristic four-seat games on develop `8a3b27767` (roll-up 61), lockstep,
rotation, `--block-grace 0`, `GOMAXPROCS=1`, decision log `all`, eight mixed
precon tables, seeds 7950000 + 100·t + 0…7. 25 untaps at an untapped source:
Staff of Compleation 21 (of 25 Staff untaps), Sage of the Maze 4 (of 4).

## A first cut that was dropped

It also kept the flat price at a tapped source with another non-mana `{T}` row,
so the Staff could untap to draw again. In the head to head it lost one deal in
both seatings (seed 7953010, table 0). Replayed with decision logs, the first
decision that differed was a tapped Leyline Dowser tapping its own commander,
Stella Lee, in the first main phase to untap for another mill. That part was
dropped. A tapped Staff's untap now falls under #2500's rule too: the bot no
longer pays {5} and 4 life for a second card.

## Head to head

`boteval strength --current heuristic --baseline
heuristic-without:SelfUntapReadsTapped --seeds 16 --seed 7953000 --no-suite`,
both seatings, lockstep, rotation, on develop `4e230ca0a` (roll-up 62) plus the
change, on the tables holding the precons with these cards:

| table | games | with | without | share | 95% CI |
|---|---:|---:|---:|---:|---|
| mkc-deep-clue-sea, lcc-blood-rites, otc-quick-draw, m3c-tricky-terrain | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| dsc-jump-scare, m3c-tricky-terrain, blc-family-matters, mkc-deep-clue-sea | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 32 | 50.0% | 38.1–61.9% |

Deal pairs: same policy won both 0, split 32. Both sides carry the new
declarations, so this measures the switch alone.

## The declarations, same deals before and after

The original table 1 deals (mkc-deep-clue-sea, lcc-blood-rites, otc-quick-draw,
m3c-tricky-terrain; seeds 7950100–107, all-heuristic), develop `4e230ca0a`
against the branch:

| | untaps at an untapped source | untaps at a tapped source |
|---|---:|---:|
| develop | 22 | 2 |
| branch | 0 | 0 |

Six of the eight games are identical. In 7950101 the Staff's seat wins either
way, at turn 18 instead of 22. In 7950104 the winner moves from seat 1 to seat 2
(turn 10 to 9); neither holds the Staff.

## Against the pin

`boteval strength --seeds 8` (curated), develop `4e230ca0a` vs the branch:
identical. 32 / 48, 66.7% (52.5–78.3%), Elo +120, pairs 12 / 4 / 8, every game
the same winner on the same turn. Suite 2354 / 2751 on both, no new misses.

## Kept because

It removes a clearly wrong decision (mana spent to untap what is untapped)
with no change in the switch's head to head or against the pin.
