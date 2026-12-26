# Removal is not priced for a spent trigger (#8444, S75)

`Config.RemovalDropsSpentRows` (`removal_spent_rows.go`), read in
`moves.go`'s `cardTargetValue`. Off:
`heuristic-without:RemovalDropsSpentRows`.

**What was wrong.** A removal pick at an opposing permanent is priced at its
board value, and `rowUtility` (ADR 0126 §3) adds `RowTriggered` for every
triggered row. That included a row that has already had its one chance: a
"when this enters" trigger, or one that fires as the card is cast or turned
face up (`AbilityRowView.Spent`, #7619; `Enters`, #7637). Taking the permanent
away takes no such trigger with it. Blocks (`BlockDropsSpentEnters`), clamps
(`ClampDropsSpentRows`), the sacrifice pick and the trinket
(`TrinketSkipsSpentRows`) already left those rows out. In bot165's audit (seed
165102, turn 4, seat 1) Beast Within went at a Rapacious Dragon whose two
Treasures were already made. That row was what lifted the 3/3 flyer over
`keep_answers.go`'s bar, and its controller got a 3/3 Beast for it.

**What it does now.** The removal price reads the permanent without the rows
`rowSpent` marks (`spentRowsDropped`, shared with `block_spent_enters.go`).
The rest of the price is unchanged: the controller's threat, a commander's
cap, and what the removal hands back.

**Not read.** A row that the catalog writes without the enters mark is still
priced. Knight of the White Orchid's intervening-if trigger is one, because
`classifyEnters` (#8019) reads only `Self` conditions. A permanent its
controller can flicker or bounce to use the trigger again is priced where it
stands, as the block does.
