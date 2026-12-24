# A surviving blocker is charged a wither or infect attacker's counters (#7726, S75)

**Change.** `Config.BlockChargesWither` (`size_growth.go`). A blocker that
survives cost nothing in `blockLossValue`, though a wither or infect
attacker's damage stays on it as -1/-1 counters (CR 702.80a, 702.90b). At 12
life against 14 damage the bot blocked Village Pillagers (5/5 wither) with its
commander Valgavoth (8/6), leaving it a 3/1 for good, when Harsh Mentor could
chump the Pillagers and Valgavoth block Kellogg (`judged-6d3a0a0e-2449-s3`).
The damage the attacker has left after the kills goes on the survivor it costs
most, short of lethal, and that survivor is charged the share of its
`blockerLoss` that the counters take of its toughness (five sixths of
Valgavoth). Off: `heuristic-without:BlockChargesWither` and `BaselineConfig`.

**Window.** `judged-6d3a0a0e-2449-s3` now passes (Valgavoth blocks Kellogg,
+18.40, over Valgavoth on the Pillagers at +15.68) and is off the known
misses; with the switch off it fails (`TestBlocks7730And7726Windows`).
Guards: an 8/6 still blocks a 5/5 without wither for a free kill, still blocks
a lethal wither attacker at 5 life, and still blocks an infect 5/5, whose five
poison are worth more than the counters
(`TestWitherChargeKeepsFreeKillsAndBlocksToSurvive`,
`TestWitherCountersOnASurvivorAreCharged`).

Runs as in [7730-size-growth.md](7730-size-growth.md).

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon --seeds 4 --baseline heuristic-without:BlockChargesWither` (head to head, both seatings) | 7945000–7945003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0, 24 split |
| against the pin, develop and the branch | 7900000–7900003 | 48 | see [7730-size-growth.md](7730-size-growth.md) (one branch) |

**Strength suite:** 2265 → 2266 / 2692, no new miss.

**Kept** because it removes a clearly wrong block with no regression in games
or the suite. No game of the head to head changed winner: wither and infect
attackers are rare on these tables.
