# A wipe that would hit the bot's own board (#6636, S75)

`Config.DeadWipeKeepShare` keeps a wipe in hand at a quarter of its keep
value while it would cost the bot more than its opponents
([bot.md](../bot.md#a-wipe-that-would-hit-the-bots-own-board-6636-s75)). It
passes `judged-9dcccd09-1411-s1` (Teferi's loot discards Day of Judgment,
not Withering Torment), whose line left `known-misses.txt`, and changes
no other suite position. Develop `3b2996c94`, the three curated tables,
seeds 1000–1031, two seatings, lockstep, 2026-12-16 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-keepwipes` | 192 | 95 / 97 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 0 / 1 / 95 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |

Against the pin the 192 games are the same move for move: the discard
it changes did not come up there. Head to head it came up and moved one
deal. The strength suite goes from 323 to 324 of 355.
