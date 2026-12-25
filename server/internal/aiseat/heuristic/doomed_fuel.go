package heuristic

// doomed_fuel.go is Config.FuelOrderSeesDoom (#8143, bot106): the
// enumerator offers a doomed creature's sacrifice first.
//
// An outlet's payments are the MaxExpansionPerSource cheapest by
// CostFuelPrice, which priced a permanent at its whole board value. So on
// a wide board the creature an opponent's removal was taking, the one the
// bot most wants to sacrifice, was the one past the cap. Swords to
// Plowshares exiled Bloodroot Apothecary while Chittering Witch was
// offered nine Rats, Pitiless Plunderer, Ogre Slumlord and itself (seed
// 10610001, turn 10). sacrificeCost would have priced the Apothecary at
// nothing (#6850).
//
// With the switch on, the order charges a permanent of the bot's the share
// of it the bot keeps, as sacrificeCost does: nothing when an exile takes
// it, 1 − dyingAnyway otherwise. The price of the payment is unchanged.

// doomedFuel is v, the fuel price of permanent id, scaled by the share of
// it the bot keeps when id is a permanent of the bot's that is leaving
// anyway.
func (p *Policy) doomedFuel(st *state, id string, v float64) float64 {
	if !p.cfg.FuelOrderSeesDoom || v <= 0 {
		return v
	}
	c := st.bf[id]
	if c == nil || c.Controller != st.me {
		return v
	}
	if p.exiledAnyway(st, c) {
		return 0
	}
	if p.cfg.SacrificeDyingAnyway {
		v *= 1 - p.dyingAnyway(st, c)
	}
	return v
}
