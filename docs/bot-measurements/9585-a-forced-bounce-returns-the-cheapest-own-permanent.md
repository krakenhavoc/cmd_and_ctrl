# A forced bounce returns the bot's cheapest permanent (#9585, S75)

`Config.BounceTriggerSparesOwn` (`heuristic/bounce_trigger_own.go`, the switch in
`config_choices.go`; on in `DefaultConfig`, off in `BaselineConfig`; off =
`heuristic-without:BounceTriggerSparesOwn`).
[How it decides](../bot/9585-a-forced-bounce-returns-the-cheapest-own-permanent.md).

Base: develop `9ba6824bd`. The card dump is `work/s82-cards`.

| run | result |
|---|---|
| `boteval strength --no-games`, develop | 2776 / 2965 |
| the same, this branch | 2776 / 2965, the same misses, none new |
| `boteval strength --seeds 4 --no-suite` against the pin `7f9090ce8b6f`, develop | 14 / 24, 58.3% (95% CI 38.8%–75.5%), Elo +58 |
| the same, this branch | 14 / 24, 58.3% (38.8%–75.5%), Elo +58, the same per-table rows |
| paired, on against off, bounce variant tables (below), 16 deals × 2 seatings each | **31 / 64, 48.4% (Wilson 36.6%–60.4%)**; pairs: 0 won by the switch in both seatings, 1 by the baseline, 31 split |
| arena, on against off, 32 rotated games, seeds 9585000–031 (not paired) | 25 / 32 for the switch (61.2%–89.0%) |

**The variant tables.** No built-in deck runs Man-o'-War or Mist Raven, so a local
build, not committed, put both into three decks. In esper-control they replaced
Archivist of Oghma and Baleful Strix; in izzet-spellslinger, Kessig Flamebreather
and Firebrand Archer; in mono-blue-artifacts, Memnite and Ornithopter. The paired
tables were `esper-control,izzet-spellslinger,mono-blue-artifacts,azorius-counters`
(seed 9585100) and `mono-blue-artifacts,izzet-spellslinger,orzhov-aristocrats,gruul-counters`
(seed 9585100), run with `boteval strength --baseline heuristic-without:BounceTriggerSparesOwn`.
The arena run used the first table.

**Reading it.** The arena's 25 / 32 is no measurement of the switch. Its games
aren't paired: each seed is dealt once, and the decks rotate under the two
policies. The paired run, where every deal is played from both seatings, shows
nothing beyond noise: 31 of 32 deals were split. The switch is kept because it
removes a clearly wrong decision and nothing regressed. In arena seed 9585013,
turn 3, the switch-off seat's Man-o'-War returned its own commander, Veyran,
Voice of Duality, at +0.40, with only Veyran and the Man-o'-War itself to choose
from. Over the 32 arena games, decisions priced by the switch came up 34 times,
all on the switch-on seats, and no seat cast a bouncer more than twice in a turn.
The one double cast was the bait rule (`bait before Y'shtola`): Mist Raven, the
only creature on the board, had to return itself, and a switch-off seat does the
same.

Tests: `heuristic/bounce_trigger_own_test.go` and `botarena/bounce_trigger_own_test.go`.
Each fails with the switch off.
