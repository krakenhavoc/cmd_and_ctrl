# Picks by what the trigger does, and removal held through an Equip (#6719)

Three switches, all in `server/internal/aiseat/heuristic/pick_by_outcome.go`,
each off with `heuristic-without:<Switch>`:

- `PickByOutcome`: a trigger's pick that opens this turn's kill, damage equal
  to a power, and a -1/-1 counter on a creature the bot goaded.
- `PriceLandAuras`: an Aura on its controller's own land as a removal target.
- `HoldThroughEquip`: held removal stays held through an Equip that neither
  shields the pick nor pays for its death.

Four windows leave `known-misses/`: `judged-5ca70239-1332-s2` and
`judged-be2a9f7d-1415-s1` (`PickByOutcome`), `judged-d8a76f65-595-s1`
(`PriceLandAuras`) and `judged-2c442c5b-324-s0` (`HoldThroughEquip`). Each misses
again with its switch off. `judged-433816ea-1059-s2` stayed a miss
there, because its frozen view predated `damage_is_entered_power`. #7721 stamped
that one declaration on Pyrogoyf's row in the view, and it passes.
`TestEnteredPowerDamageOnPyrogoyfsWindow` checks it misses with the switch off.

"Changed" counts the deals whose two seatings did not mirror each other (same
winning chair, same turn). In the others nothing the change did altered how the
game ended, so those deals say nothing about it.

| measurement | seeds | games | result | deals changed |
|---|---|---:|---|---|
| curated tables against the pin | 1000–1003 | 24 | 18 / 24 (6 of 8 on each table) | |
| the same with the switches off, against the pin | 1000–1003 | 24 | 18 / 24, the same 24 results | |
| curated, against `heuristic-without:HoldThroughEquip` | 1000–1003 | 24 | 12 / 24 | 0 of 12 |
| wide, against `heuristic-without:HoldThroughEquip` | 1000–1005 | 24 | 12 / 24 | 2 of 12 |
| curated and wide, against `heuristic-without:PickByOutcome+PriceLandAuras` | 1000–1005 | 60 | 30 / 60 | 0 of 30 |
| precon, against `heuristic-without:HoldThroughEquip+PickByOutcome+PriceLandAuras` | 2000–2003 | 48 | 24 / 48 | 0 of 24 |

An earlier build, which read the effects from labels, was also played: 48 / 96 for
`HoldThroughEquip` on the precon tables (1 of 48 deals changed), 48 / 96 for the
other two there (0 of 48), and 11 / 24 for those two on two precon tables at seeds
1000–1005 (2 of 12 changed, one of them lost from both seatings).

The switches almost never change a game, so the games are not evidence either
way: they show no gain, and could not show a loss in the rare window where one
fires. The switches are kept for the judged windows.
