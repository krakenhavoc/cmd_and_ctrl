# Attacks at a planeswalker (#6633, S75)

`Config.AttackPlaneswalkers` prices an attack at an opponent's
planeswalker by the loyalty it removes ([bot.md](../bot.md#an-attack-at-a-planeswalker-6633-s75)).
It passes `judged-9dcccd09-726-s3` (a 2/2 kills Teferi on 1 loyalty
rather than hitting a player on 41), whose line left
`known-misses.txt`, and changes no other suite position. Planeswalkers
are rare in the curated decks, so the games barely move. Develop
`3b2996c94`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowalkerattacks` | 192 | 94 / 98 | 49.0% (42.0–56.0) | −7 (−56 to +42) | 0 / 2 / 94 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 23 / 9 / 64 |

Both differences are noise. The strength suite goes from 323 to 324 of
355 (the pin passes 222).
