# Death tokens, clamp draws and the next sweep in a block (#7140, S75)

**Windows.** Four frozen views pass and leave `known-misses.txt`:
`judged-94c1385b-2824-s1` (`BlockPricesDeathTokens`),
`judged-42ac4ba2-2171-s3` (`BlockBeforeOwnSweep`), and
`judged-d4e01848-1784-s1` (#7146) and `judged-7e2e82a8-2457-s0`
(`BlockReadsClampDeaths`). blocks1's t04w12 (seed 141402) was never
captured. `blocks1-spend-stormtamer-s0` rebuilds it by hand with Yuriko
clamped (2/2), which is what lets the double block kill Face-Breaker, and
Fate Unraveler on the attacker's side. There the old bot trades Yuriko
with Scrawling Crawler rather than double-blocking, and the new one
chumps the Crawler with Siren Stormtamer by a narrow margin (7.20 to
7.15). `TestBlocks7140Positions` holds each to its switch. The review of
judged-42ac4ba2 calls the 4/4 Elemental indestructible and card-drawing;
the frozen view shows a plain token, which Bello does not animate. The
answer still holds, for the 4 damage and the Verdict in hand. The rules
are in [bot.md](../bot.md#what-a-blocker-and-a-kill-are-worth-7140-s75).

Measured 2026-12-22 on develop `a6a5d431e` plus #7139's change and this
one, the precon tables, lockstep, both seatings:

| head to head against | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `heuristic-deathtokensfree` | 271400–271401 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `heuristic-clampdeathblind` | 271410–271411 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `heuristic-blocksweepblind` | 271420–271421 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |

The strength suite goes from 1,252 of 1,453 to 1,257 of 1,454, with no new
miss; the pin passes 530. The games cannot tell the switches from noise.
They are kept because each removes a clearly wrong declaration.
