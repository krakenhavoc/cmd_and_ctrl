# An opponent's Sanguine Bond loop is the game (#8011, S75)

Sanguine Bond declares `{fires: life_gain, lose_life_that_much}`. Exquisite
Blood and Bloodthirsty Conqueror now declare `{fires: opponent_loses_life,
gain_life_that_much}` ([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md),
amended 2026-12-24). On one seat the two halves are a loop. Any life an
opponent of that seat loses is gained, drained again and gained again until
the seat has no opponent left. With `Config.DrainLoopLethal` (on,
`drain_loop.go`), a seat holding both halves is a loop seat:

- A sweep whose deaths make any player other than a loop seat lose life,
  through the declared death drains
  ([above](6712-a-wipe-that-sets-off-the-opponents-death-drains.md)), is
  refused. The size of the loss does not matter.
- Removal at a half that the seat holds only one of is priced at least
  `LethalClockFloor`, as a commander whose next hit kills the bot is.
- A counter at a permanent spell that completes a loop, its other half
  being on the battlefield, is priced the same way.

In the bot76 audit's seed 7610607, on turn 12, esper-control at 12 life cast
Day of Judgment into Syr Konrad beside both halves. Konrad's 1 damage for
the bot's Y'shtola started the loop, and the bot went from 14 to 0. Go for
the Throat at Konrad was offered, and its death fires nothing. Not covered:
the bot's other moves that make an opponent of the loop seat lose life (an
attack at another seat, burn, a life payment). `BaselineConfig()` turns it
off, and `heuristic-without:DrainLoopLethal` seats today's heuristic without
it. The measurement is in
[the measurement](../bot-measurements/8011-a-drain-loop-is-the-game.md).
