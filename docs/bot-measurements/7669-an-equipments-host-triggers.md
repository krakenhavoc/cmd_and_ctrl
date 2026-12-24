# The host's own attack and damage triggers (#7669)

`Config.PriceHostTriggers` (`attach_host_triggers.go`; off =
`heuristic-without:PriceHostTriggers`) adds an Equipment's "whenever equipped
creature attacks" and "deals combat damage" rows to what `PriceAttachHosts`
ranks its hosts by. The row says which event it waits for
(`ability_rows[i].host_trigger`), read off what the row watches.

`TestTheFirstEquipReadsTheHostsTrigger` runs the real cards through the real
view and enumerator. With the switch off, Mage Slayer and Rogue's Gloves, which
have no static row, tie on every host; with it on, Mage Slayer goes on the
creature that can attack and the Gloves on the flier. Sword of the Animist and
Sword of Fire and Ice widen a gap the static grant already showed. The best host
keeps its old price in each.
`TestAnEquipmentWithNoHostTriggerIsPricedAsBefore` is the guard.

Develop `becc201f03` plus the change, full flattened card dump:

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --baseline heuristic-without:PriceHostTriggers`, curated | 1000–1007 | 48 | 24 / 48, 50.0% (36.4–63.6); pairs 0 / 0 / 24 split |

The suite is 2175 of 2637 with the switch on and off, 462 known misses, no new
miss. Its frozen views were taken before `host_trigger` existed and do not carry
it, so the suite cannot show the change either way.

Every deal pair ended on the same turn with the same winning chairs, so the
games show no effect. Only one curated deck holds an Equipment with such a
trigger (boros-voltron's Sword of Body and Mind). The switch is kept for the
choice it corrects, not for a measured gain.
