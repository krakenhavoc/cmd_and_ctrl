# A flashback card cast from hand (#6639, S75)

`Config.PriceHandFlashback` ([bot.md](../bot.md#a-flashback-card-cast-from-hand-6639-s75))
reads the new `flashback_cost` on a hand card
([protocol.md](../protocol.md#a-hand-cards-flashback-cost-6639)). The judged
window `judged-7f1eb202-49-s2` (turn 1, Strike It Rich the only cast,
passed) stays a known miss: its frozen view predates the field. The new
gated position `hand-flashback-6a522776-86-s0` is the same window from a
live game (table A, seed 16000, captured with the switch off), where the
cast is now +1.48 and was +0.10. The leftover window of the second main
phase already cast the card in those games, so the change mostly moves
the cast earlier.

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nohandflashback`, tables A–E | 1000–1015 | 160 | 77 / 79, 4 draws | 49.4% (41.6–57.1) | −4 (−59 to +50) | 1 / 2 / 75, 2 with a draw |
| this change against the pin, curated | 1000–1023 | 144 | 87 / 57 | 60.4% (52.3–68.0) | +73 (+16 to +131) | 19 / 4 / 49 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The head to head is noise. The change is kept for the window it fixes,
with no regression: the suite is 749 of 915 against develop `633c0de8c`'s
748 of 914 (the new position), and no other position changes. The
whole-game graveyard-cast and escape tests (`AISEAT_GAME_TESTS=1`) pass.
