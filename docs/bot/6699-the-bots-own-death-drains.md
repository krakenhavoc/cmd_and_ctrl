# The bot's own death drains (#6699, S75)

- `Config.OwnSweepDrains` (`own_sweep_drains.go`): a sweep is also worth
  what the bot's own death drains make of the creatures it kills:
  `DamageToOpponent` a point, `LethalBonus` for a kill, and the life gained.
  Creatures an opponent saves for free do not count, and an opponent whose
  own drains gain it life is not called dead.
  With Syr Konrad out the bot casts Damnation before Gray Merchant, whose
  body the Damnation would kill next turn. When the mana pays for both,
  `PlanKeepsSweeps` already casts the sweep first.
- `Config.HeldSweepFeedsDrains` (same file): a death drain put down while
  the bot holds a sweep it wants and can pay for next turn is priced on
  that sweep's deaths, a saga's first chapter included (The Night of the
  Doctor).
- `Config.HeldSweepChargesBody` (`held_sweep_body.go`, #8078): in the bot's
  own main phase, a permanent cast is charged the share of its body that a
  sweep in hand removes whole, times its permanent value. That applies when
  the sweep is offered and payable now, the mana does not pay both, and the
  sweep's best cast on offer is priced at 4.0 or more. Kynaios and Tiro no
  longer goes down beside a Supreme Verdict priced +6.54 that kills him the
  next turn. A turn-3 Day of Judgment at +3.01 into four small creatures is
  still held, and the commander is cast. See
  [the measurement](../bot-measurements/8078-a-body-before-its-own-wipe.md).
- `Config.ShrinkTheFodder` (`shrink_picks.go`): with a sacrifice in reach,
  -1/-1 counters go on the creature the bot is about to sacrifice.
