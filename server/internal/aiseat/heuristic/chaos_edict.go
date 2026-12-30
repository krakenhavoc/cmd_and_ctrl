package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// chaos_edict.go is Config.PriceChaosEdicts (#8337): a plane's chaos row
// that makes each player sacrifice a creature is priced with what it takes.
//
// PriceChaosRows (chaos_price.go) reads a declared sweep and Academy at
// Tolaria West's "discard your hand", and prices every other chaos row at
// 0. The Pit's chaos, "each player sacrifices a nonartifact creature", is
// a triggered row that declares only that it removes, with no target
// (isEdict), as Merciless Executioner's enters trigger does. bot139's 24
// Planechase games rolled the free die 4 times under it. So it is read
// off its label the way enter_edict.go reads an enters edict: each live
// opponent gives up its cheapest creature that qualifies, its own choice,
// priced as a body, and the bot gives up its own cheapest (and, with
// TeamLosses, each teammate its cheapest). A table where the bot's only
// creature is a commander and its opponents hold tokens makes the chaos
// a loss; a table of opponents' creatures and none of its own a gain.
//
// Only "each player" edicts are read here. The other sacrificing chaos
// rows in the catalog (Hotel of Fears, Kharasha Foothills, Tember City,
// The Wilds) pick, target or exempt a player, which a label read can't
// price faithfully, and stay at 0.

// chaosEdictValue is what one chaos of row r is worth to the bot when r is
// an edict on every player; 0 for any other row.
func (st *state) chaosEdictValue(cfg Config, r *protocol.AbilityRowView) float64 {
	if r == nil || r.Kind != "triggered" || r.Purpose == nil || !isEdict(r.Purpose) {
		return 0
	}
	e, ok := parseEnterEdict(r.Label)
	if !ok || !e.everyone {
		return 0
	}
	v := 0.0
	for _, o := range st.opps {
		if o.Life <= 0 {
			continue
		}
		if x, ok := st.cheapestEdictLoss(o.ID, e); ok {
			v += x
		}
	}
	if x, ok := st.cheapestEdictLoss(st.me, e); ok {
		v -= x
	}
	if cfg.TeamLosses {
		for id := range st.mates {
			if x, ok := st.cheapestEdictLoss(id, e); ok {
				v -= x
			}
		}
	}
	return v
}

// cheapestEdictLoss is the cheapest permanent player controls that e may
// take, as a body for a creature, and whether there is one.
func (st *state) cheapestEdictLoss(player string, e enterEdict) (float64, bool) {
	least, found := 0.0, false
	for _, b := range st.bfCards() {
		if b.Controller != player || !e.takes(b) {
			continue
		}
		x := st.permanentValue(b)
		if isCreature(b) {
			x = st.w.CombatValue(b)
		}
		if !found || x < least {
			least, found = x, true
		}
	}
	return least, found
}
