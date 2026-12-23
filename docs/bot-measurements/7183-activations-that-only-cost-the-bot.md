# Activations that only cost the bot (#7183, S75)

`Config.RefuseEmptyActivations` ([bot.md](../bot.md#an-activation-that-only-costs-the-bot-7183-s75))
fixes the two judged20 activations of #7183: `judged-9d3d033c-616-s0`
(Hourglass of the Lost exiled at X = 0) and `judged-9dc5766f-1253-s0`
(Glass-Cast Heart's Vampire made into the bot's own Marauding Raptor).
Both leave `known-misses.txt`; `empty_activations_test.go` pins them, the
Hourglass with counters and the Heart without the Raptor. The 15 frozen
views that show Marauding Raptor's or Glass-Cast Heart's rows now carry
their new declarations (`entering_damage` 2; the Vampire's 1/1 lifelink
body), as a live view sends them (additive, no other field touched).
Runs: stacked on `feat/bot-r11-acts3-1` (#7184) over `judged20-1`,
`boteval strength`, lockstep, rotation, turn budget 60, the LCC and M3C
precon tables (every arena deck holding one of the three cards), the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-emptyactivations` | 172000–172015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; every deal pair split |
| `heuristic` vs `heuristic-pinned`, the change | 172100–172107 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66; pairs 3 / 0 / 13 |
| `heuristic-emptyactivations` vs `heuristic-pinned`, same deals | 172100–172107 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66; pairs 3 / 0 / 13 |

29 of the 32 pin games end the same way both runs. Strength suite: the
two positions pass, the pin is unchanged at 505, and no other position
changes its answer. The windows are rare in play; the change is kept for
the two decisions it fixes.
