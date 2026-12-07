package game

// TapUntapPairsPayableLocked reports whether source can pay the "{Q}, {T}"
// pairs an AbilityCost.TapUntapPairs cost prints after its {T} (S8-31,
// #6479, Snow Mercy). A cost without pairs is always payable here. With
// pairs, each {Q} must really untap the source (CR 107.6), so a source that
// can't become untapped, or whose untap a stun counter would replace
// (CR 122.1d), cannot pay the cost at all (CR 601.2h: unpayable costs can't
// be paid). ActivateCatalogAbility and the legal-move enumerator both ask
// it, beside the {T} gates.
func (g *Game) TapUntapPairsPayableLocked(source *Card, cost AbilityCost) bool {
	if cost.TapUntapPairs <= 0 {
		return true
	}
	if source == nil || g.CantBecomeUntappedLocked(source) {
		return false
	}
	return source.Counters[CounterStun] == 0
}
