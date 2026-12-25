# A wipe in the plan (#6710, S75)

With `Config.PlanKeepsSweeps` (on, `plan_sweep.go`) the plan keeps a
declared sweep whole, in two ways:

- **Order.** A permanent that the plan's sweep would remove from the
  bot's own board, and that makes no mana, goes after the sweep, even
  when its entry draws. Before this, Mulldrifter counted as a draw and
  was cast first, and then the bot's own Damnation killed it (lost game
  A 5015, #3615 round 9).
- **No deferral.** The two-turn comparison
  ([below](a-rock-now-or-the-spell-now-two-turns.md)) leaves alone a line
  that casts a sweep. A wipe is priced by the board as it stands, and
  next turn's board will already have attacked. "Solemn Simulacrum now,
  Syr Konrad next turn" had outscored Damnation against six Goblins and
  Purphoros (lost game A 5020).

`BaselineConfig()` turns it off. `heuristic-nosweepplan` seats today's
heuristic without it. The measurement is in
[the measurement](../bot-measurements/6710-a-wipe-in-the-plan.md).

**A ramp body after the sweep (#6722).** The order above left a body
that adds mana in its place, since the sweep might need that mana. With
`Config.PlanSweepsPaidFirst` (on) that holds only when the mana on hand
cannot pay every sweep in the window by itself. Kynaios and Tiro of
Meletis reads as ramp (its end-step land), so the plan cast it before
Blasphemous Act and the Act then killed it (`judged-f855b256-1803-s3`,
from #3615's round-9 lost games). `heuristic-rampbeforesweep` seats today's
heuristic without the switch; the measurement is in
[the measurement](../bot-measurements/6722-the-wipe-that-saves-it.md).
