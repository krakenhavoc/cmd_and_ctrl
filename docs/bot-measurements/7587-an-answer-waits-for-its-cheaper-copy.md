# An answer waits for its cheaper copy on the bot's own stack (#7587, S75)

`Config.AnswerWaitsForOwnCopy` (`answer_own_stack.go`; off =
`heuristic-without:AnswerWaitsForOwnCopy`). In judged50 (seed 7720107,
round 10, blc-animated-army) the bot's own Wickerbough Elder was on the
stack ("{G}, Remove a -1/-1 counter from this creature: Destroy target
artifact or enchantment"). The bot paid Steelbane Hydra's {2}{G} and a +1/+1
counter for the same destroy at Garruk's Uprising (+3.00).

A targeted activation now waits while every stack item is the bot's own and
one is a permanent spell with an activated row whose text after the cost is
the same. Priority comes back once the spell resolves (CR 117.3b) with the
first activation still on offer, so waiting costs nothing if the spell is
countered. The rule doesn't compare the costs; the next window prices both
rows. That price reads the counter each row takes but not its mana, so two
rows that differ only in mana tie and the one listed first is taken.

The window is in the suite as `judged-79629853-1774-s2`, copied unchanged
from `feat/bot-r11-judged50-1`. `TestAnswerWaits7587Position` and
`TestAnswerWaitsForItsCheaperCopyOnTheStack` fail with the switch off; the
second also checks that the Elder's row is the one used once it resolves.

Measured on develop `639a9ca08` (roll-up 57) with this change and #7585's,
lockstep, rotation, turn budget 60, Wilson 95% intervals.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:AnswerWaitsForOwnCopy`: blc-animated-army, dsc-death-toll, mkc-revenant-recon, m3c-graveyard-overdrive | 758700–758705 | 12 | 6 / 6 |
| the same: blc-animated-army, mkc-blame-game, dsc-miracle-worker, lcc-blood-rites | 758700–758705 | 12 | 6 / 6 |
| **both tables** | | 24 | **12 / 12, 50.0% (31.4–68.6); pairs 0 / 0 / 12 split** |

Strength suite: 2163 of 2637 with both changes and their two positions, no
new miss. No games against the pin were played. The case is rare, and the
games show no effect. The change is kept because it fixes the judged window
with no regression in the suite.
