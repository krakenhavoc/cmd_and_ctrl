# Leftover mana and a removal card (#6696, S75)

`judged-5b100a3a-218-s3` (#3615 round 9) passes: Lightning Bolt is kept
rather than fired at a lone 1/1 Carrion Feeder in the end step before the
bot's turn as leftover mana (bot.md
[Leftover mana does not spend a removal card](../bot.md#leftover-mana-does-not-spend-a-removal-card-6696-s75)).
`leftover_answers_test.go` pins the rule, with the Bolt cast under the
switch off and a Bolt at a 3/3 flying lifelinker still cast. No other
suite position changes.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-leftoveranswers` | 1000–1023 | 144 | 75 / 69, 52.1% (44.0–60.1), Elo +14 (−42 to +71) | 3 / 0, 69 split |
| against the pin | 1000–1023 | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 (+16 to +131) | 19 / 4, 49 split |
| strength suite | | 896 positions | 730 (develop 729), the pin 422 | |
| judged instant-speed positions (second tag `instant`, `response`, `pass_hold` or `pass-hold`) | | 169 | 148 (develop 147) | |

The head to head is noise. The change is kept for the window it fixes,
with no new miss in the suite.
