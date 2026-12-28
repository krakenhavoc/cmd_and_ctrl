# Lifestream's Blessing declares its draws (#9300, S75)

A catalog purpose fix: Lifestream's Blessing now declares
`DrawsCounted: game.DrawCountGreatestPower`, the count `draw_value.go` already
reads for Rishkar's Expertise, Season of Gathering and Garruk, Primal Hunter's
−3. Before, it declared no draw, so `HoldDrawsForEndStep` (#6593) never held
it and the heuristic priced it flat. Measured by bot259 on develop `6c1a0b8d3`,
lockstep, the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. There's no `Config` switch, so the comparison is develop's build
against this branch's.

| run | games | result |
|---|---:|---|
| all-heuristic `mkc-deep-clue-sea, simic-ramp, dsc-jump-scare, mono-red-aggro`, seeds 2590100–107, `--rotate`, develop's build and this branch's | 8 + 8 | the same 8 winners on the same turns |
| this branch vs the pin `7f9090ce8b6f`, curated, seeds 1000–1003 | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58, the same as develop (no curated deck holds the card) |

Strength suite: 2769 of 2960, 0 new misses.

**What changed in the games.** The card was cast once in the 16 games, in seed
2590101 by the dsc-jump-scare seat:

- develop: turn 3, its own precombat main, "cast spell (+2.40)", tapping out;
- this branch: turn 4, the end step before its turn, "cast spell (declared
  purpose) (+6.00)", three cards for Zimone's power.

The test is `heuristic/counted_draw_hold_test.go`.
