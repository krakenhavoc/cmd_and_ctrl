# A sweep gives Overseer of the Damned its Zombies (#8305, S75)

`Config.PriceSweepOpposingDeathTokens` (`sweep_opposing_tokens.go`; off =
`heuristic-without:PriceSweepOpposingDeathTokens`), measured on develop
`06163a87d` (roll-up 96). Settings: `--rotate --lockstep --block-grace 0`,
turn budget 40, `--oracle-text`, `GOMAXPROCS=1`, the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened.

| run | games | on wins | share (95% CI) | deals won by one side in both seatings | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two off, both seatings: `dsc-miracle-worker, m3c-creative-energy, mkc-revenant-recon, blc-squirreled-away` (data96's table, seeds 8305000–015) and `mkc-revenant-recon, dsc-death-toll, otc-most-wanted, dsc-endless-punishment` (8305100–115) | 64 | 32 | 50.0% (38.1–61.9%) | on 0, off 0; all 32 deals the same game in both seatings | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop | 24 | 16 | 66.7% (46.7–82.0%), Elo +120 | pairs 6 (5/1) / 6 split | 2675 / 2878 |
| the same, branch | 24 | 16 | identical game by game (24 of 24) | — | 2675 / 2878, 0 new misses |

The window is rare: no game at either table reached a sweep into Overseer.
`heuristic/sweep_opposing_tokens_test.go` holds data96's board: at 9 life
the Deluge for 6 is refused and the Grasp held, which the switch off
doesn't do. At 30 life the Deluge is still cast, priced 4.45 instead of
15.87.
