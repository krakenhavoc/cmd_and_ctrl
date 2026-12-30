# #10203: the lookahead forecasts a held-pick removal at the pick it is cast at

`Config.LookaheadReadsBestPick` (`heuristic/lookahead_best_pick.go`) is on in `LookaheadConfig` (`heuristic-lookahead`) only. The lookahead is off in `DefaultConfig`, so today's heuristic doesn't change.

## The miss

On develop `27e34fd38`, `boteval strength --current heuristic-lookahead --baseline heuristic` found one position that the lookahead misses and the default passes: judged141's `judged-ebcc847c-1763-s2` (#10160). The plan's Assassin's Trophy line names a tapped Dragonlord Ojutai, and `atBestPick` moves it to the held pick, Wan Shi Tong. The forecast read the Ojutai line, which leaves Wan Shi Tong's lethal swing, and marked it down by 4.71. The plan became Atraxa → Lightning Greaves, and the bot cast Kiora and held the Trophy up.

## Measurement

Curated tables, seeds 35350000–35350019, 120 four-seat games, lockstep, rotation, both runs on the same deals.

| build | heuristic-lookahead wins | share (95% CI) | Elo | pairs same / split / draw | judged suite | new misses |
|---|---:|---|---:|---|---:|---:|
| develop `27e34fd38` | 59 / 120 | 49.2% (40.4–58.0%) | −6 (−68 to +56) | 1 / 59 / 0 | 2425 / 2611 | 1 |
| this branch | 59 / 119 decided | 49.6% (40.8–58.4%) | −3 (−65 to +59) | 1 / 58 / 1 | 2426 / 2611 | 0 |

The default heuristic's suite is 2426 / 2611 judged on develop, so the lookahead now matches it. Three games differ between the runs. Two only changed length (seeds 35350013 and 35350019, same winner). The third, seed 35350012 (table 1, unswapped) stalled into a draw while a full `go test ./...` shared the CPUs. Replayed alone, it plays the same on both builds: the baseline wins on turn 16, with no stall.
