# An activation that sets off a venture adds it (#8338)

`Config.PriceVentureActivations`, bot227, develop `405d94044` (roll-up 132) plus the
branch, 2026-12-27 UTC, with the `work/s82-cards` dump, its `reversible_card`
printings flattened and art-series rows dropped.

Two moves set off one of the bot's own venture triggers and were priced without it:
cracking a Clue while Thorough Investigation is out, and Immovable Rod's
`{3}{W}, {T}` row, which ventures when the Rod untaps at the bot's next untap step.
`venture_activation.go` adds one venture, at `PriceVentures`' room, for each
"whenever you sacrifice a Clue" row the bot controls times each of its Clues the move
sacrifices, and one for each `self_untaps` venture row on a source the row taps.

No arena deck plays Thorough Investigation or Immovable Rod, so no game can show the
switch. `venture_activation_test.go`'s positions are the evidence:

| position | ventures added, switch on | off |
|---|---|---|
| Clue beside Thorough Investigation | 1 | 0 |
| Clue beside two of them | 2 | 0 |
| Clue beside an opponent's | 0 | 0 |
| Clue with nothing to set off | 0 | 0 |
| Immovable Rod's lock | 1 | 0 |
| a tap row with no untap venture | 0 | 0 |
| `PriceVentures` off | 0 | 0 |

| run | result |
|---|---|
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 4 / 2 / 6 split, 0 stalls; identical to develop `405d94044` game for game (24 of 24: same winner, same turn) |
| head to head, `--seeds 8 --current heuristic --baseline heuristic-without:PriceVentureActivations` | 24 / 48, 50.0% (36.4–63.6%), Elo +0, 0 same-policy pairs, 24 split (each deal won by the same seat in both seatings) |
| strength suite | 2762 / 2956 on both, 0 new misses |
