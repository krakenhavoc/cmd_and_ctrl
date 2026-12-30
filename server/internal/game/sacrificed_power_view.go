package game

// sacrificed_power_view.go — #10300: the power of the creature an
// activated ability's cost sacrificed, for its StackItemView.
//
// Greater Good's "Sacrifice a creature: Draw cards equal to the sacrificed
// creature's power" draws the creature's last-known power (CR 608.2h). The
// row declares draws_counted "sacrificed_power" (#6790), so the bot prices
// the activation it is about to make, but an activation already on the
// stack said nothing of what it had sacrificed. data184's seed 18410707 had
// golgari-reanimator, at a library of 32, sacrifice twenty-odd creatures to
// Greater Good in answer to Damnation, about 57 cards of draws, and lose to
// the empty library at 14 life.

// SacrificedPowerForView is the power, as it last existed on the
// battlefield, of the first creature item's cost sacrificed, at least 0.
// It is 0 for an item that sacrificed no creature, or whose creature's
// last-known record is gone. The sacrifice was public, so the value is
// too. Caller holds g.mu, as every view read does.
func (g *Game) SacrificedPowerForView(item *StackItem) int {
	if item == nil || item.Kind != StackItemActivated {
		return 0
	}
	for _, ref := range item.Paid.SacrificedObjects {
		info, ok := g.PermanentForEffect(ref)
		if !ok || !typeListHas(info.Characteristic.Types, "creature") {
			continue
		}
		return max(info.Power, 0)
	}
	return 0
}
