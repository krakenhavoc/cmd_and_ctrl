# A counter-then-bite reads the grown power (#8308, S75)

`Config.PriceBiterCounters` (`bites.go`; off =
`heuristic-without:PriceBiterCounters`), measured on develop `06163a87d`
(roll-up 96). Settings: `--rotate --lockstep --block-grace 0`, turn budget
40, `--oracle-text`, `GOMAXPROCS=1`, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| run | games | on wins | share (95% CI) | deals won by one side in both seatings | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two off, both seatings: bot136's table `atraxa-superfriends, gruul-counters, selesnya-tokens, golgari-reanimator` (seeds 8308000–015) and `selesnya-tokens, mono-red-aggro, simic-ramp, mardu-vampires` (8308100–115) | 64 | 32 | 50.0% (38.1–61.9%) | on 0, off 0; all 32 deals the same game in both seatings | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop | 24 | 16 | 66.7% (46.7–82.0%), Elo +120 | pairs 6 (5/1) / 6 split | 2675 / 2878 |
| the same, branch | 24 | 16 | identical game by game (24 of 24) | — | 2675 / 2878, 0 new misses |

selesnya-tokens is the only curated or precon deck with Archdruid's Charm,
Felling Blow or Domri's Ambush, so the window is rare.
`heuristic/biter_counters_test.go` holds bot136's board: the charm at
Grumgully (3/3, killed by Trostani's 3) is priced 4.02 and at the 4/4 Beast
−1.20; with the switch off both are −1.20.
