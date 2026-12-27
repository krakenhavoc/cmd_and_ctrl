package game

// source_power_damage_footprint.go — "it deals damage equal to its power
// to each opponent" (#8659): a FootprintDamageEachOpponent step with
// AmountFromSourcePower.
//
// The amount is the item's source's power through the layers as the item
// resolves (CR 608.2h reads it then). So the step reads the source and its
// characteristics: another item that pumps the source or puts a counter on
// it ties with it, and so does one that changes anything a power-setting
// static on the board could read (characteristicReadConflict). Two items
// that only damage players, or that touch other objects, do not. The
// precedent is FootprintSubjectDamagesTarget (subject_damage_footprint.go),
// which reads the entering creature's power the same way.

// footprintSourcePowerLocked is the amount of an AmountFromSourcePower
// step and the reads it makes, or false when the check cannot say: the
// source is not the same object on the battlefield it was as the item was
// put on the stack (its last-known power, CR 608.2h, is not described), a
// replacement on the board changes damage (so the amount dealt is not the
// power read here), or the power is not above zero (the step would deal
// no damage, which the step's emits do not say).
//
// Caller must hold g.mu.
func (g *Game) footprintSourcePowerLocked(a *triggerAccess, t *StackItem) (int, bool) {
	c := findBattlefieldCard(g, t.SourceCardID)
	if c == nil || t.SourceObject.ID != t.SourceCardID || c.ObjectEpoch != t.SourceObject.Epoch {
		return 0, false
	}
	if g.damageReplacedOnBoardLocked() {
		return 0, false
	}
	a.reads[t.SourceCardID] = true
	a.charReads = true
	// A static that sets creature types can make the source one a
	// "Toys get +1/+1" lord counts, as FootprintCondSourceSize reads it.
	a.boardReads = a.boardReads || g.boardChangesTypesLocked()
	n := c.CurrentPower()
	if n <= 0 {
		return 0, false
	}
	return n, true
}
