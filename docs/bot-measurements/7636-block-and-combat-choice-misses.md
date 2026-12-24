# Block and combat choices from the known misses (#7636, #7637, #7639, #7641, #7643)

Eleven switches, each named in [bot.md](../bot.md), on in `DefaultConfig` and
off in `BaselineConfig`:

- #7636: `BlockOwnDeathTokens`, `BlockCashesCards`
- #7637: `BlockDropsSpentEnters`, `BlockCountsEnterBurn`, `BlockKillReturns`
- #7639: `BlockSweepPaysDeaths`, `BlockReadsDeathDrains`
- #7641: `ProtectionReadsCombat`, `KillReadsAbilityThreat`
- #7643: `ExilePutsByBoard`, `PriceCastLockout`

`boteval strength`, today's heuristic against `heuristic-without:` all eleven
joined with `+`. Both sides carry the new card declarations; only the switches
differ. Curated tables, seeds 1000–1023, lockstep, before develop's `064990c032`
was merged in:

| measurement | games | result |
|---|---:|---|
| all three tables | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61) |
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 48 | 25 / 23 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 48 | 24 / 24 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 48 | 24 / 24 |

One deal of 72 was won by the new side in both seatings; the other 71 split.

Nine known misses pass: `judged-02de36a7-1645-s1`, `judged-ef9d7636-1151-s3`,
`judged-f7b54caf-1659-s1`, `judged-7c00e4d3-925-s1`, `judged-e073b258-1246-s1`,
`judged-ab6922d2-1137-s1`, `judged-15383311-1401-s3`,
`judged-7bd6bdf4-1205-s2` and `judged-42393ea4-1325-s2`. No position newly
misses.

The games say very little. In 69 of the 72 deals the same chair won on the same
turn in both seatings, so the switches changed the outcome of 3 deals at most
that these figures can show. That is too few to call them a gain, a loss or
neutral, and the interval above makes the result look firmer than it is. Also, the
switches were measured together, so the games can't say
what any one of them does. They are kept for the positions they fix.
`BlockDropsSpentEnters` has no frozen position behind it, only unit and
live-view tests. The suite is at 2195 of 2637 after develop was merged in (pin 787).
