# A one-land six mulliganed to five (#6702, S75)

`Config.MulliganOneLandTo` ([bot.md](../bot.md#the-mulligan-checks-for-something-to-cast-2693)). Round 11's
wide-table losses kept two one-land sixes after the free mulligan and a
second one: `judged-d9da91c1-6-s2` (Forest, Llanowar Elves and five
spells) and `judged-db20d5e1-6-s2` (a lone Swamp), both judged a
mulligan. The keep stopped at `MaxMulligans`, which counts the free
mulligan, and at the stop at six. The rule ships a hand with exactly one
land that makes mana only where those stops would keep it, while the
next hand holds five; at seven or eight cards the land floor already
ships it with its own reason, so the seeded arena pins
(`opening_roll_pin_test.go`) are unchanged.

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-keeponeland`, tables A–E | 1000–1015 | 160 | 79 / 77, 4 draws | 50.6% (42.9–58.4) | +4 (−50 to +59) | 3 / 2 / 73, 2 with a draw |
| against `heuristic-keeponeland`, precon tables | 1000–1007 | 96 | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 2 / 1 / 45 |
| this change against the pin, curated | 1000–1023 | 144 | 90 / 54 | 62.5% (54.4–70.0) | +89 (+30 to +147) | 21 / 3 / 48 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The head to head is noise: one-land sixes at the stop are rare. Against
the pin the change wins four games more than develop on the same deals,
also inside the noise. It is kept for the decision it fixes, with no
regression: the suite is 734 of 897 against develop `8044301db`'s 732,
the two windows pass, and no other position changes.
