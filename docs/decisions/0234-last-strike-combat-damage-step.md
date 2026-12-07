# ADR 0234 — A last-strike combat damage step

**Status:** Accepted · 2026-12-07 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), seam S8-17). Planned in `s82/GAP8PLAN.md` on `work/s82-cards`; no owner question.
**Numbering:** checked on 2026-12-07 after `git fetch` of every head, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1,975 remote branches. The highest number in use was 0232; `feat/s82-seam8-16-multi-winner` holds 0233 (More than one winner), so this is **0234**.
**Builds on:** [ADR 0053](0053-combat-damage-beats.md) (the combat damage steps' tags and beats), #717 (the first-strike step as a real step), #716 (participation decided as the first step begins) and #522 (snapshots additive within a version).

---

## Context

Three Un cards print combat keywords the Comprehensive Rules do not define: last strike (Extremely Slow Zombie, one Garbage Elemental) — "This creature deals combat damage after creatures without last strike." — and triple strike (Three-Headed Goblin) — "This creature deals first-strike, regular, and last-strike combat damage." The reminder text is the definition. CR 510.4 and 702.7b give a combat with first or double strike two combat damage steps; the engine models the first as `first_strike_damage`, a step a turn has only when it is needed (#717).

A fourth card, Throat Wolf, prints "firstest strike (This creature deals combat damage to creatures before creatures with first strike.)". Its reminder text does not say when, or whether, an unblocked Throat Wolf deals damage to a player, so it is not built.

## Decision

1. **A step, `last_strike_damage`,** after `combat_damage`, added to the turn plan ([ADR 0059](0059-turn-machinery.md)'s `TurnPlan`) only for a combat that needs it: as the first combat damage step begins with a non-empty last-strike record, the step is spliced in after that combat's regular step. It is not in the template (`turnSequence`), unlike `first_strike_damage`: putting it there grew every turn's plan by one entry, which changed what every restore point in the fixture corpus recaptures (and the event batches of a combat walked through it). Spliced in, a turn without last strike has exactly the plan it always had.
2. **Who deals damage in it is recorded once,** as the first combat damage step begins (the first-strike step when it exists, else the regular one), on `Game.lastStrikeStepParticipants`: the combatants with last strike or triple strike then. That is the #716 reading for the third step. The step's participants are the record plus any combatant with triple strike now (as the regular step's are "the rest plus any with double strike now"). A recorded creature deals no regular damage unless it has triple strike now. Triple strike also counts as first strike for the first-strike step and as double strike for the regular step.
3. **The step grants priority** like the other two, after its state checks and trigger drain.
4. **Wire.** The step name `last_strike_damage` and the combat damage tag `combat_step: "last_strike"` are additive; with the step, regular damage is tagged `"regular"`. The client's step bar, stops (the step shares the combat damage stop), icons, beats and sounds know it. `last strike` and `triple strike` are canonical keywords.

The record is plain data, cleared with the rest of combat and carried by Clone and the snapshot (`lastStrikeStepParticipants`, `omitempty`); the added plan entry rides `TurnPlan` like any added step. No route from `Game` to a func, no schema bump, no fixture changed.

## Consequences

- A creature with both first strike and last strike deals damage in the first-strike and last-strike steps and not in between.
- Firstest strike stays out until its timing is defined.
