package heuristic

// sacrificed_source_counter.go is #7837: a "put a +1/+1 counter on this
// creature" row whose cost sacrifices "a creature" may name its own
// source as that creature. Carrion Feeder's "Sacrifice a creature: put a
// +1/+1 counter on this creature" was offered sacrificing Carrion Feeder,
// and sourceCounterValue (source_counter.go) priced the counter as if
// Feeder stayed: +1.45 against the 0.88 the sacrifice costs, so the bot
// threw away its only free outlet in its own main phase (bot63, seeds
// 796300100 turn 5 and 796300103 turn 3). sourceCounterValue already
// refuses a row that declares SacrificeSelf; this is the same rule for a
// row whose chosen sacrifice is its source.
//
// With Config.SourceCounterSkipsSacrificedSource the counter is worth
// nothing when the move sacrifices the source: the move keeps the
// purposed zero, so the flat ActivateBase is not added either, and it
// is still priced for its sacrifice cost and the death triggers that
// sacrifice sets off, as any sacrifice is.

// sacrificesSource reports whether ids, a move's sacrifice_ids, names
// the source the row's counter goes on.
func sacrificesSource(srcID string, ids []string) bool {
	for _, id := range ids {
		if id == srcID {
			return true
		}
	}
	return false
}
