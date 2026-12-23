# The bot's own upkeep cost (#6635, S75)

`Config.PriceOwnUpkeep` weighs a mana "unless you pay" that the bot's own
permanent asks in its own upkeep against the turn's casts
([bot.md](../bot.md#the-bots-own-upkeep-cost-6635-s75)). It passes
`judged-6a5b4daa-711-s1` (Mystic Remora on four age counters is let go
rather than tapping every land), whose line left `known-misses.txt`, and
changes no other suite position. `judged-ebe19919-1252-s0`, an opponent's
Remora tax in the bot's main phase, is a different prompt and stays a
known miss. Develop `3b2996c94`, the three curated tables, seeds
1000–1031, two seatings, lockstep, 2026-12-16 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-paysupkeep` | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 1 / 2 / 93 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |

Against the pin the 192 games are the same move for move; head to head
the upkeep came up (Mystic Remora is in izzet-spellslinger) and the
result is noise. The strength suite goes from 323 to 324 of 355.
