package heuristic

// removal_spent_rows.go is #8444's Config.RemovalDropsSpentRows: removal is
// priced by what it takes away, and a spent trigger is not taken away.
//
// cardTargetValue prices removing an opposing permanent at its board value,
// which adds RowTriggered for each triggered row (rowUtility, ADR 0126 §3).
// A "when this enters" row, or one that fires as the card is cast or
// turned face up, has had its one chance once the permanent is on the
// battlefield (AbilityRowView.Spent, #7619; Enters, #7637). Blocks
// (block_spent_enters.go), clamps (clamp_loss.go), the sacrifice pick and
// the trinket (ramp_first_minor.go) already leave it out. In bot165's seed
// 165102 (turn 4, seat 1) Beast Within went at a Rapacious Dragon whose
// two Treasures were made: the spent row lifted the 3/3 flyer over
// keep_answers.go's bar, and its controller got a 3/3 Beast for it.
//
// With the switch on the removal price reads the permanent without the
// rows rowSpent marks (spentRowsDropped). Everything else about the pick
// (its controller's threat, a commander's cap, what the removal hands
// back) is unchanged. Off (BaselineConfig and
// `heuristic-without:RemovalDropsSpentRows`) every row counts.
