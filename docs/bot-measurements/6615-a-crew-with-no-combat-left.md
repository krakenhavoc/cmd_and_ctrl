# A crew with no combat left (#6615, S75)

`boteval arena --seats heuristic,heuristic-noholdremoval,heuristic,heuristic-noholdremoval
--decks mono-blue-artifacts,izzet-spellslinger,orzhov-aristocrats,gruul-counters
--seed 1020 --games 4 --rotate --lockstep` stalled in game 4 (seed 1023) on
develop `43f689f79`. In an opponent's end step, the mono-blue-artifacts seat
crewed Thopter Fabricator 26 times, a fresh Thopter each time, until the CR 732
breaker named the Crew ability, and the table came to rest. `Config.PriceIdleCrew`
prices that crew below passing (see [docs/bot.md](../bot.md)). The same command on
the branch played 4 of 4 games with no stall.

Both runs were on the nightly's three curated tables, 32 deals each (seeds
1000–1031), two seatings, lockstep, 2026-12-15 UTC. Decks came from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-noidlecrew` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned` | 192 | 107 / 85 | 55.7% (48.7–62.6) | +40 (−9 to +89) | 33: 22 current, 11 pinned |

Against `heuristic-noidlecrew`, every deal was split. A crew offered where
no combat is left never changed who won, so the fix is kept for the wrong
decision and the stall it removes. Against the pin the Elo is +40, the same
as develop's +36 on 384 games. There were no stalls. The suite is unchanged:
275 of 309, with no new misses.
