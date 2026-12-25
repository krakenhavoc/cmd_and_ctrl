# Other permanents, by role

A permanent that is not a creature, a planeswalker, a land or a mana
source (an enchantment or artifact engine, an Equipment, a Vehicle, an
Altar) is worth:

```
max(Permanent 1.20, PermanentPerMana 0.50 × mana value) + rowUtility
```

`rowUtility` adds `RowTriggered` (0.60) for each triggered row in
`ability_rows`, `RowStatic` (0.50) for each static row and
`RowActivated` (0.40) for each activated row, counting at most `RowCap`
(3) rows. A creature gets the same `rowUtility` on top of its body,
before the tapped, summoning-sick and restriction multipliers.
Keywords and mana abilities are not rows, so a flier is not paid twice
and a mana elf is priced as a mana source.

Rhystic Study (mana value 3, one triggered row) is 1.50 + 0.60 − 1.20 =
+0.90. Viscera Seer (a 1/1 with one activated row) is
0.90 × (1.45 + 0.40) − 1.20 = +0.47.

The rows say that a card does something, not how much. A drawback row
(Sulfuric Vortex's damage to its own controller) counts as a plus. A
card the engine does not implement has no rows, and keeps the flat
`Permanent` and [ADR 0037](../decisions/0037-unimplemented-card-signal.md)'s
penalty.

This is the same `permanentValue` the board evaluation uses, so an
opponent's Rhystic Study is now worth removing, and a Blood Artist is
worth more than a vanilla 1/1 when the bot chooses what to sacrifice.
`CombatValue`, which the combat planner compares attackers and blockers
with, is still the body alone.
