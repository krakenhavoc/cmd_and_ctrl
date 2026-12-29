# #7943 pile-on at develop `86e0720c4` (bot290)

Measurement only. Develop `86e0720c4` (roll-up 141, #9750, and the PRs merged
straight to develop after it, through #9855) is measured against strength36's
develop, roll-up 140 `9962d85ba`. Run on 2026-12-28 UTC, 13:35–13:55.

**Result: no change within noise.** The seat with the fewest blockers still
loses about 1.9–2.0× an average seat's life a round. The same three dogpiles
land on it as in strength33–36. Of the 48 split-B games, 46 were identical
on both builds. The other two are the `m3c-creative-energy` games where the
heuristic now makes a Sphinx of the Revelation activation that the engine
rejects (#9906).

## Setup

This is focus1's `boteval arena --pressure` setup (#8030), unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, so 48 games a split. The seeds are `8030000 + 100·lineup + 10·shift + game`.
- The decks come from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face.
- The watched seat is contestant 0. In split A it is the heuristic. In split B it is `random`, the seat with the fewest blockers.

The excess uses strength24–36's formula:
- Count only the rounds that start with all four seats alive.
- A seat's loss is its life at the start of the round minus its life at the start of the next round. In the last round it is the final life instead. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

The dogpiles come from `boteval pressure --watch 0`.

## Numbers

Both builds ran here. The RU140 rows reproduce strength36's develop rows in
every column.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU140 → develop | 396 → 398 | −0.31 ± 0.46 → −0.25 ± 0.46 | 2.56/2.87 → 2.60/2.86 (0.89× → 0.91×) | 2/140 (0) → 2/142 (0) |
| **B random (fewest blockers)** | RU140 → develop | 366 → 367 | **+2.00 ± 0.64 → +2.12 ± 0.65** | 4.19/2.19 → 4.25/2.13 (1.91× → 1.99×) | **3/104 (3) → 3/102 (3)** |

The develop split-B dogpiles are seeds 8030020 R6, 8030103 R7 and 8030233 R4.
Those are the same three games as in strength33–36.

Paired by game, the develop − RU140 excess summed per game is:
- split B: +0.97 ± 1.36 life a game, with 46 of 48 games identical (same winner, turn and final life) and 47 with the same winner;
- split A: +0.48 ± 0.77, with 45 identical and 46 with the same winner.

The two split-B games that changed are 8030202 and 8030212. Both are
`m3c-creative-energy` games, and in each one the heuristic made a Sphinx of
the Revelation activation that the engine rejected (#9906). RU140 has no
rejection in any of its 96 games. These two games account for the whole
split-B movement.

## Tooling fix on this branch (#9905)

`boteval pressure` refused the develop split-B file that held seed 8030202.
`aiseat.Rejection` wrote `Err` as a string but could not read it back.
`Rejection.UnmarshalJSON` fixes that, and `TestReadGamesLoadsARejectedMove`
(`cmd/boteval`) covers it.

## Games tally

The 192 pressure games (96 a build) are logged under
[`games-tally/`](games-tally/), from `20261228T1336` onwards. The RU140 lines
carry the revision `9962d85ba250`, written by hand: the run took its revision from the checkout it ran in, not the binary.
