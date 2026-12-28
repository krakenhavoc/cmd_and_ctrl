# Retiring a switch (#7513)

Most `heuristic.Config` booleans are switches that guard one change while
it is measured. A switch is retired, its off-path deleted and its code made
unconditional, once it has been on in `DefaultConfig()` for one pinned
release: it was on at the commit `pinned.Commit` names, and it is still on
today (owner decision on #7513, 2026-12-23). `heuristic-pinned` is then the
comparison with the bot from before it.

- **Batches, not one at a time.** Each batch is checked by replaying the same
  lockstep arena seeds before and after: the move logs must be identical.
  Batches start once the bot roll-up queue is empty, so that a batch does not
  collide with the branches waiting in it.
- **What goes with it.** The struct line, its default, its baseline line, the
  `IsOnOnlyInDefaultConfig` test, any arena contestant that exists only to
  turn it off, and the switch-off halves of its tests.
- **Not yet: a switch that `BaselineConfig()` zeroes.** Retiring one changes
  `heuristic-baseline`, which ADR 0126 owner decision 5 keeps frozen until an
  ADR replaces it, and `TestBaselineConfigRanksTheSuiteAsBefore` holds it to
  its record. On 2026-12-27 every switch that met the rule was zeroed there, so
  the first batch waits for the owner to retire or re-freeze the baseline.
