# A card chumps before the seats that swing before it untaps (#8175)

`Config.BlockChumpBeforeUntap` against `heuristic-without:BlockChumpBeforeUntap`,
bot127, develop `c07379fcd` plus the branch, 2026-12-25 UTC. `boteval strength
--no-suite --current heuristic --baseline heuristic-without:BlockChumpBeforeUntap
--seeds 8 --seed 12700000 --turn-budget 40`: two chairs of each, every deal
played in both seatings, lockstep, rotation, with the `work/s82-cards` dump and its
35 `reversible_card` printings flattened. The blc, lcc and mkc tables ran as
`--tables precon`, which then stopped at the otc table on #8271. The otc, dsc and
m3c tables ran as explicit lineups, with #8271's fix applied.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| blc, lcc, mkc | 48 | 24 | 36.4–63.6 | 0 / 0 | 24 |
| otc, dsc, m3c | 48 | 25 | 38.3–65.5 | 1 / 0 (m3c, seed 12700003) | 23 |
| **all** | 96 | 49, 51.0% | 41.2–60.8 | 1 / 0 | 47 |

0 stalls, 0 draws.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: 15 / 24, 62.5%
(42.7–78.8), Elo +89, as develop. Suite 2644 / 2856, as develop, 0 new misses;
`judged-23fddf44-1781-s2` still agrees (Syr Konrad home).
`judged-65bef702-1104-s3` and `judged-ef9d7636-1151-s3` now reach their judged
chumps through this switch as well as their own.

bot109's seed 10900502 no longer reaches its round-8 window on this develop: the
game ends at turn 10 either way. `block_chump_before_untap_test.go` pins the
window's board.
