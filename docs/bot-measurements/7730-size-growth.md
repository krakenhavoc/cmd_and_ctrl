# A blocker whose size is a count is charged its growth (#7730, S75)

**Change.** `Config.BlockPricesSizeGrowth` (`size_growth.go`). `blockerLoss`
priced Old Stickfingers at today's 1/1 (one creature card in its graveyard),
so the double block on Satya, Aetherflux Genius (3/5) spent it before the
face-down Phyrexian Arena, a vanilla 2/2 that can never turn up
(`judged-7f2eb85e-772-s3`). Old Stickfingers now declares `size_counts`
`"graveyard_creature"` (additive, `docs/protocol.md`), and a blocker the bot
loses whose size is a count is charged as the body it grows to over two
turns, one more of what it counts each turn (a land drop for Lumra, an
artifact for Master of Etherium, a creature card for Stickfingers). Off:
`heuristic-without:BlockPricesSizeGrowth` and `BaselineConfig`.

**Window.** `judged-7f2eb85e-772-s3`'s frozen view predates the declaration,
so as captured it stays a known miss; with Stickfingers stamped as the server
sends it now it passes (Whisperwood and the Arena, +1.28), and fails with the
switch off (`TestBlocks7730And7726Windows`). The guard: a fixed-size 1/1 is
still spent first (`TestBlockStillSpendsAFixedOneOne`).

All runs: four seats, lockstep, rotation, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Wilson 95% intervals over decided games. The curated tables could not be
dealt from this dump (`mono-white-weenie`: Anointed Procession is missing), so
both runs are on the six precon tables.

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon --seeds 4 --baseline heuristic-without:BlockPricesSizeGrowth` (head to head, both seatings) | 7945000–7945003 | 48 | 23 / 46 decided, 50.0% (36.1–63.9), Elo +0; pairs 0 / 0, 23 split, 1 with a draw |
| `boteval strength --tables precon --seeds 4` against the pin, develop `d48e9d78a` and develop + this branch | 7900000–7900003 | 48 | identical: 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 6 / 4, 14 split; all 48 games the same winner on the same turn |

**Strength suite:** 2265 / 2692 on develop `d48e9d78a`, 2266 / 2692 on the
branch (the extra pass is #7726's window), no new miss.

**Kept** because it removes a clearly wrong pick with no regression in games
or the suite. Every deal of the head to head had the same winner in both
seatings: a size-counting creature in a double block is rare, and 48 games
cannot show a win-rate effect.
