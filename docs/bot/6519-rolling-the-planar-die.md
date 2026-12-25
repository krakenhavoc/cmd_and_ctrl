# Rolling the planar die (ADR 0216 §4, #6519)

On a Planechase table the enumerator offers the planar die special action
(`kind: "planar_die"`, CR 901.9) to the active seat in its main phase with
priority and an empty stack, when it can pay the die's `{N}`. The heuristic
(`valueOfPlanarDie`) reads the cost from the view's
`planechase.die_cost`, already through the CR 601.2f pass: at `{0}` (the
first roll of the turn) it takes the roll at the flat special-action price,
so the seat rolls once it has nothing better to do in that main phase; at
`{1}` or more it never rolls, because the evaluator cannot see what a chaos
face or a planeswalk is worth and would otherwise tap its lands into the
die every turn. `aiseat/planar_die_bot_test.go` holds both halves on a
two-seat Planechase table of blank planes.

The free roll is also taken before a hold (#8102, `RollDieBeforeHold`,
`planar_die_hold.go`). When the main-phase decision is one of the four
passes that keep mana up for an instant or a flash card (`hold up: …`,
`plan: held …`, `hold for an opponent's turn: …`, `hold for the end step
before my turn: …`), the `{0}` die is rolled first, as `FreeBeforeHold`
does for a free loyalty ability. The roll spends none of the held mana, and
the next window makes the hold again. Before it, 19 of the 20 turns in
data85's 24 Planechase games on which the bot did not roll ended on such a
pass. `boteval arena --planechase` plays an arena table with the Planechase
option on and the dump's planes as the communal planar deck, as the live
server does. Measured in
[the measurement](../bot-measurements/8102-the-free-planar-die-before-a-hold.md).
