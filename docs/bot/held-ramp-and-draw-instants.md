# Held ramp and draw instants

An instant-speed ramp or draw spell in the plan, such as Harrow, an
instant cantrip or an instant tutor, is held for the end step before
the bot's turn (§5 and the
[held-instants amendment](../decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)).
It is cast now instead only in two cases:

- a later spell in the plan needs its mana; or
- it draws, and there is mana left after it to cast what it finds.

A held spell keeps its mana set aside, and no other spell in the plan
may spend it. When every spell left in the plan is held, the bot passes.
ADR 0126 §5's end-step window then casts the held spell
([The two leftover windows](the-two-leftover-windows.md)). Removal, burn
and flash creatures are never held by the plan. Instant creature removal
has its own hold since #6596 ([Instant removal waits for an opponent's
turn](6596-instant-removal-waits-for-an-opponents-turn.md)): while it
applies, the removal is no plan member at all.

The policy remembers the cards a plan held until the turn ends. In a
later main-phase window, a lone instant that a plan held earlier this
turn is held again. Any other lone instant is cast as before. A Harrow
alone in the first main phase, with no plan made that turn, is cast.

Harrow is a plan member even though it sacrifices a land, because the
lands it puts onto the battlefield more than replace it. The plan
counts its lands net of the one it sacrifices.

In practice the end-step cast is rare. Most Harrows go into a
first-main-phase plan, because the spell after Harrow uses Harrow's
lands. The ADR's PR 5 measurements give the breakdown.
